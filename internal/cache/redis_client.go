package cache

import (
	"context"
	"fmt"
	"github.com/redis/go-redis/v9"
	"os"

	"github.com/joho/godotenv"
)

type RedisClient struct {
	client *redis.Client
}

func NewRedisClient() (*RedisClient, error) {
	if err := godotenv.Load(); err != nil && !os.IsNotExist(err) {
		return nil, fmt.Errorf("error loading .env file: %v", err)
	}

	redisHost := os.Getenv("REDIS_HOST")
	redisPort := os.Getenv("REDIS_PORT")
	redisPassword := os.Getenv("REDIS_PASSWORD")
	redisDB := os.Getenv("REDIS_DB")
	if redisDB == "" {
		redisDB = "0"
	}

	client := redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%s", redisHost, redisPort),
		Password: redisPassword,
		DB:       parseDB(redisDB),
	})

	// Verify connection
	_, err := client.Ping(context.Background()).Result()
	if err != nil {
		return nil, fmt.Errorf("failed to connect to Redis: %v", err)
	}

	return &RedisClient{client: client}, nil
}

// Client returns the underlying redis.Client
func (r *RedisClient) Client() *redis.Client {
	return r.client
}

func parseDB(dbStr string) int {
	var db int
	fmt.Sscanf(dbStr, "%d", &db)
	return db
}

func (r *RedisClient) Close() error {
	return r.client.Close()
}
