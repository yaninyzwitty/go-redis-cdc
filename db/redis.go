package db

import (
	"context"
	"log/slog"
	"os"

	"github.com/joho/godotenv"
	"github.com/redis/go-redis/v9"
	"github.com/yaninyzwitty/go-cdc-postgres/config"
)

func NewRedis(cfg config.Config, log *slog.Logger) *redis.Client {

	// start godotenv to prevent errors
	if err := godotenv.Load(); err != nil {
		log.Warn("failed to load .env", "error", err)
	}

	Rdb := redis.NewClient(&redis.Options{
		Addr:     cfg.RedisConfig.RedisHost,   // "redis-xxxxx.cloud.redislabs.com:12345"
		Password: os.Getenv("REDIS_PASSWORD"), // required on Redis Cloud
		DB:       0,
	})
	log.Info("redis connection success")
	// Test the connection
	if err := Rdb.Ping(context.Background()).Err(); err != nil {
		log.Error("failed to ping")
		os.Exit(1)
	}
	log.Debug("ping request success")

	return Rdb
}
