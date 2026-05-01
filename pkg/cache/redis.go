package cache

import (
	"context"
	"fmt"
	"log"

	"go-starter/internal/config"

	"github.com/redis/go-redis/v9"
)

func NewRedis(cfg *config.Config) *redis.Client {
	rdb := redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%s", cfg.RedisHost, cfg.RedisPort),
		Password: cfg.RedisPassword,
		DB:       cfg.RedisDB,
	})

	// verify connection
	if err := rdb.Ping(context.Background()).Err(); err != nil {
		log.Fatal("failed to connect Redis:", err)
	}

	log.Println("✅ Redis connected")
	return rdb
}
