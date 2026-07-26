package redis

import (
	"context"
	"log"
	"time"

	"douyin_demo/pkg/constants"

	gredis "github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type popularVideoRankItem struct {
	ID         string
	VisitCount int64
}

func GetPopularVideoIDs(ctx context.Context, start, stop int64) ([]string, error) {
	if videoRedisClient == nil {
		return nil, gredis.Nil
	}
	return videoRedisClient.ZRevRange(ctx, constants.PopularVideosKey, start, stop).Result()
}

func RefreshPopularVideos(ctx context.Context, db *gorm.DB) error {
	if videoRedisClient == nil || db == nil {
		return nil
	}

	var videos []*popularVideoRankItem
	if err := db.Table(constants.VideoTableName).
		Select("id, visit_count").
		Order("visit_count desc").
		Limit(constants.VideoCacheLimit).
		Find(&videos).Error; err != nil {
		return err
	}

	pipe := videoRedisClient.TxPipeline()
	pipe.Del(ctx, constants.PopularVideosKey)

	for _, video := range videos {
		pipe.ZAdd(ctx, constants.PopularVideosKey, gredis.Z{
			Score:  float64(video.VisitCount),
			Member: video.ID,
		})
	}

	pipe.Expire(ctx, constants.PopularVideosKey, constants.PopularVideoCacheTTL)
	_, err := pipe.Exec(ctx)
	return err
}

func StartPopularVideosRefresh(ctx context.Context, db *gorm.DB) {
	if videoRedisClient == nil || db == nil {
		return
	}

	if err := RefreshPopularVideos(ctx, db); err != nil {
		log.Printf("refresh popular videos cache failed: %v", err)
	}

	ticker := time.NewTicker(constants.PopularVideoRefreshPeriod)
	go func() {
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				if err := RefreshPopularVideos(ctx, db); err != nil {
					log.Printf("refresh popular videos cache failed: %v", err)
				}
			}
		}
	}()
}
