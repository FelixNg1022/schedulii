package db

import (
	"github.com/go-redis/redis"
)

func NewRedisConnection() (*redis.Client, error) {
	connectionString := retrieveEnvUrl("REDIS_URL")
	rdb := redis.NewClient(&redis.Options{
		Addr: connectionString,
	})
	return rdb, VerifyConnection(rdb)
}

func VerifyConnection(client *redis.Client) error {
	_, err := client.Ping().Result()
	if err != nil {
		return err
	}
	return nil
}
