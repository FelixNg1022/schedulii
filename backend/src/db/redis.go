package db

import (
	"fmt"
	"log"

	"github.com/go-redis/redis"
)

func NewRedisConnection() (*redis.Client, error) {
	rdb := redis.NewClient(&redis.Options{
		Addr:     "localhost:6379",
		Password: "",
		DB:       0,
	})
	PingRedis(rdb);
	return rdb, nil
}

func PingRedis(client *redis.Client) {
	pong, err := client.Ping().Result()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(pong)
}
