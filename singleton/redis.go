package singleton

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	redis "github.com/go-redis/redis/v8"
)

var (
	redisClient *redis.Client
	redisOnce   sync.Once
)

const (
// REDIS_UPDATES_RIDE string
)

// GetRedisClient returns a singleton instance of the Redis Client
func GetRedisClient() *redis.Client {
	redisOnce.Do(func() {
		// 1. Initialize the client
		cfg := GetConfig()
		client := redis.NewClient(&redis.Options{
			Addr:     fmt.Sprintf("%s:%s", cfg.Server.RedisHost, cfg.Server.RedisPort),
			Username: cfg.Server.RedisUser,
			Password: cfg.Server.RedisPass,
			DB:       cfg.Server.RedisDB,
		})

		// 2. Test the connection with a timeout context
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		if _, pingErr := client.Ping(ctx).Result(); pingErr != nil {
			err := fmt.Errorf("failed to connect to redis: %v", pingErr)
			log.Print("encounter error: ", err)
			return
		}

		redisClient = client
	})

	return redisClient
}
