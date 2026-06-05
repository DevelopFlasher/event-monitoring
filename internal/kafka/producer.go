package kafka

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/event-monitoring/internal/models"
	"github.com/segmentio/kafka-go"
)

type Producer struct {
	writer *kafka.Writer
	topic  string
}

func NewProducer(brokers, topic string) *Producer {
	return &Producer{
		topic: topic,
		writer: &kafka.Writer{
			Addr:         kafka.TCP(brokers),
			Topic:        topic,
			Balancer:     &kafka.LeastBytes{},
			RequiredAcks: kafka.RequireOne,
			Async:        false,
		},
	}
}

func (p *Producer) PublishEvent(ctx context.Context, msg models.KafkaEventMessage) error {
	data, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("marshal event: %w", err)
	}
	message := kafka.Message{
		Key:   []byte(fmt.Sprintf("%d", msg.EventID)),
		Value: data,
		Time:  time.Now(),
	}
	var lastErr error
	for attempt := 1; attempt <= 5; attempt++ {
		if err := p.writer.WriteMessages(ctx, message); err != nil {
			lastErr = err
			time.Sleep(time.Duration(attempt) * 300 * time.Millisecond)
			continue
		}
		return nil
	}
	return lastErr
}

func (p *Producer) Close() error {
	return p.writer.Close()
}
