package kafka

import (
	"context"

	"github.com/ducthangng/geofleet/ride-service/internal/handler"
	"github.com/ducthangng/geofleet/ride-service/singleton"
)

type KafkaConsumer struct {
	RideHandler handler.RideHandler
}

func (consumer *KafkaConsumer) Listen(ctx context.Context) error {
	kafka := singleton.GetKafkaReader()

	for {
		message, err := kafka.ReadMessage(ctx)
		if err != nil {
			return err
		}

		var eventType string
		for _, v := range message.Headers {
			if v.Key == "event_type" {
				eventType = string(v.Value)
				break
			}
		}

		switch eventType {
		case "REQUEST_RIDE":
			go consumer.RideHandler.RequestRide(ctx)
		case "ACCEPT_RIDE":
			go consumer.RideHandler.AcceptRide(ctx)
		case "CANCEL_RIDE":
			go consumer.RideHandler.CancelRide(ctx)
		case "GET_RIDE_STATUS":
			go consumer.RideHandler.GetRideStatus(ctx)
		case "COMPLETE_RIDE":
			go consumer.RideHandler.CompleteRide(ctx)

		default:
			continue
		}
	}
}
