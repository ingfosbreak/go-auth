package database

import (
	"context"
    "fmt"
    "log"

    "github.com/redis/go-redis/v9"
    "github.com/ingfosbreak/go-auth/internal/config"
)

var Redis *redis.Client

func ConnectRedis(cfg *config.Config) {
	Redis = redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%s", cfg.RedisHost, cfg.RedisPort),
		Password: cfg.RedisPassword,
		DB:       0, // use default DB
	})

	_, err := Redis.Ping(context.Background()).Result()
	if err != nil {
		log.Fatal("❌ Redis connection failed:", err)
	}

	fmt.Println("✅ Connected to Redis")
}