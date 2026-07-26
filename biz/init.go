package biz

import(
	"context"
	"douyin_demo/biz/dal/db"
	"douyin_demo/biz/mw/redis"
)

func Init() {
	db.Init()
	redis.Init()
	redis.StartPopularVideosRefresh(context.Background(), db.DB)
}