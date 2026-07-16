package kafka

import (
	"context"
	"fmt"

	kafkaGo "github.com/segmentio/kafka-go"
)

type Admin struct {
	brokers []string
}

func NewAdmin(cfg Config) *Admin {
	return &Admin{
		brokers: cfg.Brokers}
}

func (a *Admin) EnsureTopics(ctx context.Context, topics []Topic) error {
	conn, err := kafkaGo.DialContext(ctx, "tcp", a.brokers[0])
	if err != nil {
		return fmt.Errorf("Connection to Apache kafka is failed: %w ", err)
	}
	defer conn.Close()

	controller, err := conn.Controller()
	if err != nil {
		return fmt.Errorf("Get controller: %w", err)
	}

	controllerCon, err := kafkaGo.DialContext(ctx, "tcp", fmt.Sprintf("%s:%d", controller.Host, controller.Port))

	if err != nil {
		return fmt.Errorf("Connection to controller is failed: %w", err)
	}
	defer controllerCon.Close()

	configs := make([]kafkaGo.TopicConfig, 0, len(topics))

	for _, t := range topics {
		configs = append(configs, kafkaGo.TopicConfig{
			Topic:             t.Name,
			NumPartitions:     t.Partition,
			ReplicationFactor: t.Replicas,
		})

	}

	if err := controllerCon.CreateTopics(configs...); err != nil {
		return fmt.Errorf("create topics failed: %w", err)
	}
	return nil
}
