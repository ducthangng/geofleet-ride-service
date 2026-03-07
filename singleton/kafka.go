package singleton

import (
	"context"
	"log"
	"sync"
	"time"

	kafka "github.com/segmentio/kafka-go"
)

type KafkaManager struct {
	readers map[string]*kafka.Reader
	writers map[string]*kafka.Writer
	mu      sync.Mutex
}

type KAFKA_TOPIC string

var (
	kafkaManager            *KafkaManager
	KAFKA_TOPIC_RIDE_UDPATE KAFKA_TOPIC = "ride_tracking.ride_updates"
)

func NewKafkaManager() *KafkaManager {
	return &KafkaManager{
		readers: map[string]*kafka.Reader{},
		writers: map[string]*kafka.Writer{},
	}
}

func GetKafkaManager() *KafkaManager {
	return kafkaManager
}

func (k KAFKA_TOPIC) String() string {
	switch k {
	case KAFKA_TOPIC_RIDE_UDPATE:
		return "ride_tracking.ride_updates"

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

func (m *KafkaManager) GetWriter(ctx context.Context, topic KAFKA_TOPIC) *kafka.Writer {
	m.mu.Lock()
	defer m.mu.Unlock()

	kafkaWriter, ok := m.writers[topic.String()]
	if !ok {
		// register
		newKafka := m.registerKafkaWriter(topic.String())
		m.writers[topic.String()] = newKafka

		return kafkaWriter
	}

	return kafkaWriter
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

func (m *KafkaManager) registerKafkaWriter(topic string) *kafka.Writer {
	brokers := GetConfig().Server.KafkaBrokers

	kafkaWriter := kafka.NewWriter(kafka.WriterConfig{
		Brokers:      brokers,
		Topic:        topic,
		Balancer:     &kafka.LeastBytes{}, // Efficiently distributes messages
		BatchTimeout: 10 * time.Millisecond,
		// Does this action require callback success notification?
		// If yes --> false
		// If no ---> true
		// TODO: learn more about kafka message behavior before mass deployment
		Async:        false, // Currently, ride-service does not need to know if the user has receive message that driver accept - deny
		MaxAttempts:  3,
		Logger:       kafka.LoggerFunc(log.Printf),
		ErrorLogger:  kafka.LoggerFunc(log.Printf),
		WriteTimeout: time.Duration(5 * time.Second),
	})

	return kafkaWriter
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
