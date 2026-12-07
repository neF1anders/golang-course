package requester

import (
	"context"
	"encoding/json"
	"fmt"

	"repo-stat/contracts/events"
)

type MessageProducer interface {
	Publish(ctx context.Context, value []byte) error
}

type Requester struct {
	producer MessageProducer
}

func New(producer MessageProducer) *Requester {
	return &Requester{producer: producer}
}

func (r *Requester) RequestCollection(ctx context.Context) error {
	value, err := json.Marshal(events.CollectCommand{Command: events.CommandCollectAll})
	if err != nil {
		return fmt.Errorf("encode command: %w", err)
	}
	return r.producer.Publish(ctx, value)
}
