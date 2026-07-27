package redis

import (
	"douyin_demo/pkg/constants"
	"github.com/redis/go-redis/v9"
)

var (
	videoRedisClient *redis.Client
	likeRedisClient  *redis.Client
)

func Init() {
	videoRedisClient = redis.NewClient(&redis.Options{
		Addr:     constants.GetRedisAddr(),
		Password: "", // no password set
		DB:       0,  // use default DB
	})
	likeRedisClient = redis.NewClient(&redis.Options{
		Addr:     constants.GetRedisAddr(),
		Password: "", // no password set
		DB:       1,  // use default DB
	})
}

