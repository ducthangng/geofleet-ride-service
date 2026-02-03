package repository

import (
	"context"

	"github.com/ducthangng/geofleet/ride-service/internal/interface/kafka"
)

type KafkaQuerier interface {
	Write(ctx context.Context, message kafka.KafkaWriterParam) error
}
