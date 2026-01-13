package singleton

import (
	"sync"
	"time"

	kafka "github.com/segmentio/kafka-go"
)

var (
	kafkaReader *kafka.Reader
	kafkaOnce   sync.Once
)

func GetKafkaReader() *kafka.Reader {
	kafkaOnce.Do(func() {
		brokers := GetConfig().Server.KafkaBrokers

		kafkaReader = kafka.NewReader(kafka.ReaderConfig{
			Brokers:  brokers,
			GroupID:  "ride-service-v1", // fix for Kafka cache
			MinBytes: 10e3,              // 10KB
			MaxBytes: 10e6,              // 10MB
			// Reader should be able to auto commit
			CommitInterval: time.Second,
		})
	})

	return kafkaReader
}

func CloseKafkaReader() {
	if kafkaReader != nil {
		kafkaReader.Close()
	}
}
