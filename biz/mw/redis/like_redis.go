package redis

import (
	"context"
	"fmt"

	gredis "github.com/redis/go-redis/v9"
)

func getLikeUserSetKey(likeableType, likeableID string) string {
	return fmt.Sprintf("like:%s:%s:users", likeableType, likeableID)
}

func getUserLikedSetKey(userID, likeableType string) string {
	return fmt.Sprintf("user:%s:liked:%s", userID, likeableType)
}

func AddLike(ctx context.Context, userID, likeableID, likeableType string) error {
	if likeRedisClient == nil {
		return gredis.Nil
	}

	pipe := likeRedisClient.TxPipeline()
	pipe.SAdd(ctx, getLikeUserSetKey(likeableType, likeableID), userID)
	pipe.SAdd(ctx, getUserLikedSetKey(userID, likeableType), likeableID)
	_, err := pipe.Exec(ctx)
	return err
}

func RemoveLike(ctx context.Context, userID, likeableID, likeableType string) error {
	if likeRedisClient == nil {
		return gredis.Nil
	}

	pipe := likeRedisClient.TxPipeline()
	pipe.SRem(ctx, getLikeUserSetKey(likeableType, likeableID), userID)
	pipe.SRem(ctx, getUserLikedSetKey(userID, likeableType), likeableID)
	_, err := pipe.Exec(ctx)
	return err
}

func IsLiked(ctx context.Context, userID, likeableID, likeableType string) (bool, error) {
	if likeRedisClient == nil {
		return false, gredis.Nil
	}

	return likeRedisClient.SIsMember(ctx, getLikeUserSetKey(likeableType, likeableID), userID).Result()
}

func GetLikeCount(ctx context.Context, likeableID, likeableType string) (int64, error) {
	if likeRedisClient == nil {
		return 0, gredis.Nil
	}

	return likeRedisClient.SCard(ctx, getLikeUserSetKey(likeableType, likeableID)).Result()
}

func GetLikedIDsByUser(ctx context.Context, userID, likeableType string) ([]string, error) {
	if likeRedisClient == nil {
		return nil, gredis.Nil
	}

	return likeRedisClient.SMembers(ctx, getUserLikedSetKey(userID, likeableType)).Result()
}
