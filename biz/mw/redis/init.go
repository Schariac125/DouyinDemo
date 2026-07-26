package redis

import (
	"douyin_demo/pkg/constants"
	"github.com/redis/go-redis/v9"
)

var (
	videoRedisClient *redis.Client
)

func Init() {
	videoRedisClient = redis.NewClient(&redis.Options{
		Addr:     constants.GetRedisAddr(),
		Password: "", // no password set
		DB:       0,  // use default DB
	})
}

