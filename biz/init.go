package biz

import(
	"context"
	"douyin_demo/biz/dal/db"
	"douyin_demo/biz/mw/redis"
	"douyin_demo/biz/mw/jwt"
)

func Init() {
	db.Init()
	redis.Init()
	jwt.InitJWT()
	redis.StartPopularVideosRefresh(context.Background(), db.DB)
}