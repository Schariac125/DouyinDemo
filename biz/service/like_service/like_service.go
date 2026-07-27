package likeservice

import (
	"context"
	"douyin_demo/biz/dal/db"
	redis "douyin_demo/biz/mw/redis"
	"douyin_demo/pkg/errno"

	gredis "github.com/redis/go-redis/v9"
)

type LikeService struct {
	ctx context.Context
}

func NewLikeService(ctx context.Context) *LikeService {
	return &LikeService{ctx: ctx}
}

// 点赞操作
// 传入video_id和comment_id，二者至少需要存在一个.
// action_type: 1表示点赞，2表示取消点赞
// 前端传入空字符串则代表没有相应id，需要在这里做逻辑判断，最后调用db包中的方法
func (s *LikeService) LikeAction(userID, videoID, commentID, actionType string) error {
	if actionType != "1" && actionType != "2" {
		return errno.ParamErr
	}
	if _, err := db.QuertUserByUserId(userID); err != nil {
		return err
	}
	if videoID == "" && commentID == "" {
		return errno.ParamErr
	}
	if videoID != "" && commentID == "" {
		// 点赞视频
		if _, err := db.QueryVideoByID(videoID); err != nil {
			return err
		}
		_, err := db.LikeAction(userID, videoID, "video", actionType)
		if err != nil {
			return err
		}
		syncErr := syncLikeCache(s.ctx, userID, videoID, "video", actionType)
		if syncErr != nil {
			return syncErr
		}
	}
	if (videoID == "" && commentID != "")||(videoID != "" && commentID != "") {
		// 点赞评论
		if _, err := db.QueryCommentByID(commentID); err != nil {
			return err
		}
		_, err := db.LikeAction(userID, commentID, "comment", actionType)
		if err != nil {
			return err
		}
		syncErr := syncLikeCache(s.ctx, userID, commentID, "comment", actionType)
		if syncErr != nil {
			return syncErr
		}
	}
	return nil
}

// 查询用户点赞的视频列表
func (s *LikeService) QueryLikedVideosByUserID(userID string, page int, pageSize int) ([]*db.Video, int64, error) {
	if _, err := db.QuertUserByUserId(userID); err != nil {
		return nil, 0, err
	}
	videos, total, err := db.QueryLikedVideosByUserID(userID, page, pageSize)
	if err != nil {
		return nil, 0, err
	}
	return videos, total, nil
}

func syncLikeCache(ctx context.Context, userID, likeableID, likeableType, actionType string) error {
	switch actionType {
	case "1":
		if err := redis.AddLike(ctx, userID, likeableID, likeableType); err != nil && err != gredis.Nil {
			return err
		}
	case "2":
		if err := redis.RemoveLike(ctx, userID, likeableID, likeableType); err != nil && err != gredis.Nil {
			return err
		}
	}
	return nil
}
