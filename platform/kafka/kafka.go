package kafka

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	kafkago "github.com/segmentio/kafka-go"
)

type Config struct {
	Brokers []string `yaml:"brokers" env:"KAFKA_BROKERS" env-separator:"," env-default:"kafka:9092"`
}

type Handler func(ctx context.Context, value []byte) error

type Consumer struct {
	log    *slog.Logger
	reader *kafkago.Reader
	handle Handler
}

func NewConsumer(log *slog.Logger, cfg Config, groupID, topic string, handle Handler) *Consumer {
	reader := kafkago.NewReader(kafkago.ReaderConfig{
		Brokers: cfg.Brokers,
		GroupID: groupID,
		Topic:   topic,
		MaxWait: time.Second,
	})
	return &Consumer{log: log.With("topic", topic), reader: reader, handle: handle}
}

func (c *Consumer) Run(ctx context.Context) error {
	defer func() {
		if err := c.reader.Close(); err != nil {
			c.log.Error("close kafka reader", "error", err)
		}
	}()
	for {
		msg, err := c.reader.FetchMessage(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			c.log.Error("fetch kafka message", "error", err)
			continue
		}
		if err := c.handle(ctx, msg.Value); err != nil {
			if errors.Is(err, context.Canceled) {
				return nil
			}
			c.log.Error("handle kafka message", "offset", msg.Offset, "error", err)
		}
		if err := c.reader.CommitMessages(ctx, msg); err != nil && ctx.Err() == nil {
			c.log.Error("commit kafka message", "offset", msg.Offset, "error", err)
		}
	}
}

type Producer struct {
	writer *kafkago.Writer
}

func NewProducer(cfg Config, topic string) *Producer {
	return &Producer{writer: &kafkago.Writer{
		Addr:                   kafkago.TCP(cfg.Brokers...),
		Topic:                  topic,
		Balancer:               &kafkago.RoundRobin{},
		RequiredAcks:           kafkago.RequireAll,
		AllowAutoTopicCreation: true,
	}}
}

func (p *Producer) Publish(ctx context.Context, value []byte) error {
	if err := p.writer.WriteMessages(ctx, kafkago.Message{Value: value}); err != nil {
		return fmt.Errorf("publish to %s: %w", p.writer.Topic, err)
	}
	return nil
}

func (p *Producer) Close() error {
	return p.writer.Close()
}
