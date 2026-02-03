package usecase

import (
	"context"
	"errors"
	"log"

	"github.com/ducthangng/geofleet/ride-service/internal/domain/repository"
	geofleet_kafka "github.com/ducthangng/geofleet/ride-service/internal/interface/kafka"
	"github.com/ducthangng/geofleet/ride-service/internal/usecase/usecase_dto"
)

type EventManager struct {
	KafkaPublisher  repository.KafkaQuerier
	RedisSubscriber repository.RedisQuerier
}

func NewEventManager(redis repository.RedisQuerier, kafka repository.KafkaQuerier) *EventManager {
	return &EventManager{
		KafkaPublisher:  kafka,
		RedisSubscriber: redis,
	}
}

/*
@Logic: This function receive the status from redis publish, it then:
1. Decode the message from redis
2. Send to the kafka --> return back to service request (Gateway), so that gateway can efficiently stream the ride back to users
*/
func (em *EventManager) SubcribeRideUpdates(ctx context.Context, data usecase_dto.SubscribeUpdateRideParams) error {
	var (
		err error
	)

	if len(data.PassengerID.String()) == 0 || len(data.RideID.String()) == 0 {
		return errors.New("invalid params")
	}

	defaultChannel := em.RedisSubscriber.GetUpdateRideChannel(ctx, data.PassengerID)

	messageChan, err := em.RedisSubscriber.Subcribe(ctx, defaultChannel)
	if err != nil {
		return err
	}

	/*
		Background process:
		- Run even when this go-routine is stopped.
	*/
	go func() {
		for msg := range messageChan {
			err = em.KafkaPublisher.Write(ctx, geofleet_kafka.KafkaWriterParam{
				Payload: msg,
				Key:     data.RideID.String(),
			})

			if err != nil {
				log.Println("Kafka Publish Error: ", err)
			}
		}
	}()

	return nil
}
