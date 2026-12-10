package cache

import (
	"context"
	"log"
	"os"

	"github.com/redis/go-redis/v9"
)

func NewRedisClient(ctx context.Context) (*redis.Client, error) {
	log.Println("Connecting to redis at: ", os.Getenv("RED_URL"))
	rdb := redis.NewClient(&redis.Options{
		Addr:     os.Getenv("RED_URL"),
		Password: os.Getenv("RED_PASS"),
		DB:       0,
		PoolSize: 5,
	})
	//	rdb.FlushDBAsync(ctx)

	res, err := rdb.Ping(ctx).Result()
	if err != nil {
		log.Println("Redis Connection result (err): ", err)
		return rdb, err
	} else {
		log.Println("Redis Connection result: ", res)
	}

	return rdb, nil
}
