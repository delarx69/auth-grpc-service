package kafka

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	kafka "github.com/segmentio/kafka-go"
)

type Producer struct {
	writer *kafka.Writer
}

func NewProducer(cfg Config) *Producer {
	return &Producer{
		writer: &kafka.Writer{
			Addr:         kafka.TCP(cfg.Brokers...),
			Balancer:     &kafka.Hash{},
			RequiredAcks: kafka.RequireOne,
			Async:        false,
		},
	}
}

func (p *Producer) Close() error {
	return p.writer.Close()
}

func (p *Producer) UserRegistered(ctx context.Context, userId int32, email, username string) error {
	event := UserRegisteredEvent{
		UserID:    userId,
		CreatedAt: time.Now(),
		Email:     email,
		Username:  username,
	}
	value, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("Marshal event is failed: %w", err)
	}

	msg := kafka.Message{
		Topic: TopicUserEvents,
		Key:   []byte(fmt.Sprintf("%d", userId)),
		Value: value,
		Time:  time.Now(),
	}

	if err := p.writer.WriteMessages(ctx, msg); err != nil {
		return fmt.Errorf("write message is faileds: %w", err)
	}

	return nil
}

type UserRegisteredEvent struct {
	UserID    int32     `json:"user_id"`
	Email     string    `json: email`
	Username  string    `json: username`
	CreatedAt time.Time `json:"created_at"`
}
