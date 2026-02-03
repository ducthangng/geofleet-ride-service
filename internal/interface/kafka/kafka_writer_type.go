package kafka

import "github.com/ducthangng/geofleet/ride-service/singleton"

type KafkaWriterParam struct {
	Payload string
	Key     string
	Topic   singleton.KAFKA_TOPIC
}
