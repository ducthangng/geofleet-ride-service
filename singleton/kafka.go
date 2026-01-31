package singleton

import (
	"context"
	"sync"
	"time"

	kafka "github.com/segmentio/kafka-go"
)

type KafkaManager struct {
	readers map[string]*kafka.Reader
	mu      sync.Mutex
}

type KAFKA_TOPIC string

var (
	kafkaManager            *KafkaManager
	KAFKA_TOPIC_RIDE_UDPATE KAFKA_TOPIC = "KAFKA_TOPIC_USER_UDPATE"
)

func NewKafkaManager() *KafkaManager {
	return &KafkaManager{
		readers: map[string]*kafka.Reader{},
	}
}

func GetKafkaManager() *KafkaManager {
	return kafkaManager
}

func (k KAFKA_TOPIC) String() string {
	switch k {
	case KAFKA_TOPIC_RIDE_UDPATE:
		return "KAFKA_TOPIC_USER_UDPATE"

	default:
		return ""
	}
}

func (m *KafkaManager) GetReader(ctx context.Context, topic KAFKA_TOPIC) *kafka.Reader {
	m.mu.Lock()
	defer m.mu.Unlock()

	kafkaReader, ok := m.readers[topic.String()]
	if !ok {
		// register
		newKafka := m.registerKafkaReader(topic.String())
		m.readers[topic.String()] = newKafka

		return newKafka
	}

	return kafkaReader
}

func (m *KafkaManager) registerKafkaReader(topic string) *kafka.Reader {
	brokers := GetConfig().Server.KafkaBrokers

	kafkaReader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:  brokers,
		GroupID:  "ride-service-v1", // fix for Kafka cache
		MinBytes: 10e3,              // 10KB
		MaxBytes: 10e6,              // 10MB
		// Reader should be able to auto commit
		Topic:          topic,
		CommitInterval: time.Second,
	})

	return kafkaReader
}

// var (
// 	kafkaReader *kafka.Reader
// 	kafkaOnce   sync.Once
// )

// func GetKafkaReader() *kafka.Reader {
// 	kafkaOnce.Do(func() {
// 		brokers := GetConfig().Server.KafkaBrokers

// 		kafkaReader = kafka.NewReader(kafka.ReaderConfig{
// 			Brokers:  brokers,
// 			GroupID:  "ride-service-v1", // fix for Kafka cache
// 			MinBytes: 10e3,              // 10KB
// 			MaxBytes: 10e6,              // 10MB
// 			// Reader should be able to auto commit
// 			CommitInterval: time.Second,
// 		})
// 	})

// 	return kafkaReader
// }

// func CloseKafkaReader() {
// 	if kafkaReader != nil {
// 		kafkaReader.Close()
// 	}
// }
