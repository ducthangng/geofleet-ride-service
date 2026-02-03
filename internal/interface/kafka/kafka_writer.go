package kafka

import (
	"context"

	"github.com/ducthangng/geofleet/ride-service/singleton"
	"github.com/segmentio/kafka-go"
)

type KafkaManager struct {
	KakfaManager *singleton.KafkaManager
}

func NewEventManager() *KafkaManager {
	return &KafkaManager{
		KakfaManager: singleton.GetKafkaManager(),
	}
}

/*
@Logic: This function receive the status from redis publish, it then:
1. Decode the message from redis
2. Send to the kafka --> return back to Gateway, so that gateway can efficiently stream the ride back to users
*/
func (k *KafkaManager) Write(ctx context.Context, message KafkaWriterParam) error {
	var (
		err error
	)

	// msg.Payload is string, which is quite expensive, so we need benchmark it
	if len(message.Payload) == 0 {
		return nil
	}

	// push ride immediate to kafka
	if err = k.KakfaManager.GetWriter(ctx, message.Topic).WriteMessages(ctx, kafka.Message{
		Key:   []byte(message.Key),
		Value: []byte(message.Payload),
	}); err != nil {
		return err
	}

	return nil
}
