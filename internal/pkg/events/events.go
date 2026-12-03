package events

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
)

type Envelope struct {
	ID          uuid.UUID       `json:"id"`
	Type        string          `json:"type"`
	Source      string          `json:"source"`
	AggregateID string          `json:"aggregate_id"`
	OccurredAt  time.Time       `json:"occurred_at"`
	Payload     json.RawMessage `json:"payload"`
}

func New(eventType, source, aggregateId string, payload any) (Envelope, error) {
	if eventType == "" || source == "" || aggregateId == "" {
		return Envelope{}, errors.New("events: type, source and aggregate id are required")
	}

	raw, err := json.Marshal(payload)
	if err != nil {
		return Envelope{}, fmt.Errorf("events: marshal %s payload: %w", eventType, err)
	}

	return Envelope{
		ID:          uuid.New(),
		Type:        eventType,
		Source:      source,
		AggregateID: aggregateId,
		OccurredAt:  time.Now().UTC(),
		Payload:     raw,
	}, nil
}

func (e Envelope) Decode(dst any) error {
	if err := json.Unmarshal(e.Payload, dst); err != nil {
		return fmt.Errorf("events: decode %s payload %w", e.Type, err)
	}

	return nil
}

func Parse(data []byte) (Envelope, error) {
	var e Envelope
	if err := json.Unmarshal(data, &e); err != nil {
		return Envelope{}, fmt.Errorf("events: parse envelope: %w", err)
	}
	if e.ID == uuid.Nil || e.Type == "" {
		return Envelope{}, errors.New("events: envelope without id or type")
	}

	return e, nil
}
