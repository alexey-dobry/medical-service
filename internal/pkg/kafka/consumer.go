package kafka

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/alexey-dobry/medical-service/internal/pkg/events"
	"github.com/alexey-dobry/medical-service/internal/pkg/logger"
	"github.com/twmb/franz-go/pkg/kgo"
)

// Handler обрабатывает одно событие. Вернул nil — сообщение считается
// обработанным и его offset будет закоммичен. Сообщение может прийти
// повторно, поэтому обработчик должен быть идемпотентным (см. pkg/inbox).
type Handler func(ctx context.Context, env events.Envelope) error

// ErrPermanent помечает ошибку, которую бессмысленно повторять
// (например, в событии невалидные данные). Такое сообщение сразу уходит в DLQ.
var ErrPermanent = errors.New("permanent error")

func Permanent(err error) error { return fmt.Errorf("%w: %w", ErrPermanent, err) }

type Consumer struct {
	client  *kgo.Client
	handler Handler
	cfg     ConsumerConfig
	logger  logger.Logger
}

func NewConsumer(cfg Config, ccfg ConsumerConfig, topics []string, handler Handler, log logger.Logger) (*Consumer, error) {
	if ccfg.MaxAttempts < 1 {
		ccfg.MaxAttempts = 1
	}
	if ccfg.DelayTime <= 0 {
		ccfg.DelayTime = 200 * time.Millisecond
	}

	client, err := kgo.NewClient(
		kgo.SeedBrokers(cfg.Brokers...),
		kgo.ClientID(cfg.ClientID),
		kgo.ConsumerGroup(ccfg.Group),
		kgo.ConsumeTopics(topics...),
		// Новая группа читает топик с начала, а не только новые сообщения.
		kgo.ConsumeResetOffset(kgo.NewOffset().AtStart()),
		// Коммитим сами и только после успешной обработки: at-least-once.
		kgo.DisableAutoCommit(),
		// Пока обрабатываем пачку, партиции у нас не отберут.
		kgo.BlockRebalanceOnPoll(),
	)
	if err != nil {
		return nil, fmt.Errorf("kafka - NewConsumer(): %w", err)
	}

	return &Consumer{
		client:  client,
		handler: handler,
		cfg:     ccfg,
		logger:  log.WithFields("layer", "kafka consumer", "group", ccfg.Group),
	}, nil
}

// Run читает сообщения, пока не отменят ctx.
func (c *Consumer) Run(ctx context.Context) error {
	for {
		fetches := c.client.PollFetches(ctx)
		if fetches.IsClientClosed() || ctx.Err() != nil {
			c.client.AllowRebalance()
			return nil
		}

		fetches.EachError(func(topic string, partition int32, err error) {
			c.logger.Errorf("fetch %s[%d]: %s", topic, partition, err)
		})

		records := fetches.Records()
		done := make([]*kgo.Record, 0, len(records))
		for _, rec := range records {
			if err := c.process(ctx, rec); err != nil {
				break // ctx отменён, необработанное прочитаем после рестарта
			}
			done = append(done, rec)
		}

		c.commit(ctx, done)
		c.client.AllowRebalance()
	}
}

// process возвращает ошибку только если отменили ctx.
// Всё остальное либо обработано, либо отправлено в DLQ.
func (c *Consumer) process(ctx context.Context, rec *kgo.Record) error {
	env, err := events.Parse(rec.Value)
	if err != nil {
		return c.toDLQ(ctx, rec, err)
	}

	delay := c.cfg.DelayTime
	for attempt := 1; ; attempt++ {
		err = c.handler(ctx, env)
		if err == nil {
			return nil
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if errors.Is(err, ErrPermanent) || attempt >= c.cfg.MaxAttempts {
			return c.toDLQ(ctx, rec, err)
		}

		c.logger.Warnf("handle %s %s (attempt %d/%d): %s", env.Type, env.ID, attempt, c.cfg.MaxAttempts, err)
		if err := sleep(ctx, delay); err != nil {
			return err
		}
		delay *= 2
	}
}

// toDLQ повторяет отправку, пока не получится: если пропустить сообщение,
// не положив его в DLQ, оно потеряется.
func (c *Consumer) toDLQ(ctx context.Context, rec *kgo.Record, cause error) error {
	c.logger.Errorf("moving message %s[%d]@%d to DLQ: %s", rec.Topic, rec.Partition, rec.Offset, cause)

	dlq := &kgo.Record{
		Topic: events.DLQTopic(rec.Topic),
		Key:   rec.Key,
		Value: rec.Value,
		Headers: []kgo.RecordHeader{
			{Key: "error", Value: []byte(cause.Error())},
			{Key: "consumer_group", Value: []byte(c.cfg.Group)},
		},
	}

	delay := c.cfg.DelayTime
	for {
		err := c.client.ProduceSync(ctx, dlq).FirstErr()
		if err == nil {
			return nil
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		c.logger.Errorf("send to DLQ %s: %s", dlq.Topic, err)
		if err := sleep(ctx, delay); err != nil {
			return err
		}
		delay = min(delay*2, 10*time.Second)
	}
}

func (c *Consumer) commit(ctx context.Context, records []*kgo.Record) {
	if len(records) == 0 {
		return
	}
	// Коммитим даже при остановке, иначе обработанное прочитается заново.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	if err := c.client.CommitRecords(ctx, records...); err != nil {
		c.logger.Errorf("commit offsets: %s", err)
	}
}

func (c *Consumer) Ping(ctx context.Context) error { return c.client.Ping(ctx) }

// Close выходит из группы. Вызывать после того, как Run вернул управление.
func (c *Consumer) Close() { c.client.CloseAllowingRebalance() }

func sleep(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}
