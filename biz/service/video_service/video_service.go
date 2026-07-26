package videoservice

import (
	"context"
	"douyin_demo/biz/dal/db"
	"time"
	"github.com/google/uuid"
)

type VideoService struct {
	ctx context.Context
}

func NewVideoService(ctx context.Context) *VideoService {
	return &VideoService{ctx: ctx}
}

//视频流业务逻辑
func (s *VideoService) GetVideoFeed(latest_time string) ([]*db.Video, string, error) {
	if latest_time == "" {
		return nil, "", nil
	}
	//将latest_time转换为time.Time类型
	timestamp, err := time.Parse(time.RFC3339, latest_time)
	if err != nil {
		return nil, "", err
	}
	//查询视频列表
	videos, err := db.QueryVideosByTime(timestamp)
	if err != nil {
		return nil, "", err
	}
	return videos, latest_time, nil
}

//投稿业务逻辑
func (s *VideoService) PublishVideo(userID string, videoUrl string, coverUrl string, title string, description string) error {
	newVideo := &db.Video{
		ID:          uuid.NewString(),
		UserID:      userID,
		VideoUrl:    videoUrl,
		CoverUrl:    coverUrl,
		Title:       title,
		Description: description,
	}
	if err := db.CreateVideo(newVideo); err != nil {
		return err
	}
	return nil
}

//根据用户ID查询视频列表业务逻辑
func (s *VideoService) GetVideosByUserID(userID string, page int, pageSize int) ([]*db.Video, error){
	if page <= 0 || pageSize <= 0 {
		return nil, nil
	}
	if pageSize > 100 {
		pageSize = 100
	}
	if page < 1 {
		page = 1
	}
	videos, err := db.QueryVideosByUserID(userID, page, pageSize)
	if err != nil {
		return nil, err
	}
	return videos, nil
}

//热门排行榜，按照视频的访问量进行排序，返回前N个视频
func (s *VideoService) GetHotVideos(page int, pageSize int) ([]*db.Video, error){
	if page <= 0 || pageSize <= 0 {
		return nil, nil
	}
	if pageSize > 100 {
		pageSize = 100
	}
	if page < 1 {
		page = 1
	}
	videos, err := db.QueryVideosByVisitCount(page, pageSize)
	if err != nil {
		return nil, err
	}
	return videos, nil
}