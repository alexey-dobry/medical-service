package kafka

import "time"

type ProducerConfig struct {
	Brokers  []string `yaml:"brokers" env:"KAFKA_BROKERS" env-separator:"," validate:"required,min=1"` // куда отправляем
	ClientID string   `yaml:"client_id" validate:"required"`                                           // кто отправляет
}

type ConsumerConfig struct {
	Brokers     []string      `yaml:"brokers" env:"KAFKA_BROKERS" env-separator:"," validate:"required,min=1"` // куда отправляем
	ClientID    string        `yaml:"client_id" validate:"required"`
	Group       string        `yaml:"group" validate:"required"`                     // к какой группе относится консьюмер
	MaxAttempts int           `yaml:"max_attempts" env-default:"5" validate:"gte=1"` // максимальное кол-во попыток перечитать сообщение
	DelayTime   time.Duration `yaml:"delay_time" env-default:"200ms"`                // задержка между попытками перечитки
}
