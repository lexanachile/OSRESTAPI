package database

import (
	"context"
	"fmt"
	"log"

	"OSRESTAPI/internal/config"

	"github.com/redis/go-redis/v9"
)

var (
	TaskRedisClient *redis.Client
	Ctx             = context.Background()
)

func InitRedis() {
	host := config.GetEnv("REDIS_HOST", "localhost")
	addr := fmt.Sprintf("%s:6379", host)

	TaskRedisClient = redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: "1111",
		DB:       0,
	})

	_, err := TaskRedisClient.Ping(Ctx).Result()
	if err != nil {
		log.Fatalf("Could not connect to Redis: %v", err)
	}
	log.Println("Connected to Redis (TaskRedisClient)")
}
