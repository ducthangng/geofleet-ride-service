package kafka

import (
	"github.com/ducthangng/geofleet/ride-service/internal/handler"
)

type KafkaConsumer struct {
	RideHandler handler.RideHandler
}

// func (consumer *KafkaConsumer) SubscribeRideUpdates(ctx context.Context) error {
// 	kafka := singleton.GetKafkaManager().GetReader(ctx, singleton.KAFKA_TOPIC_RIDE_UDPATE)

// 	for {
// 		message, err := kafka.ReadMessage(ctx)
// 		if err != nil {
// 			return err
// 		}

// 		rideUpdates, err := sonic.UnmarshalString()

// 		switch eventType {

// 		default:
// 			continue
// 		}
// 	}
// }
