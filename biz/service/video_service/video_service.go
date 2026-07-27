package videoservice

import (
	"context"
	"douyin_demo/biz/dal/db"
	"mime/multipart"
	"time"
	"douyin_demo/biz/model/video"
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
func (s *VideoService) PublishVideo(userID string, VideoFile *multipart.FileHeader,coverFilename string, coverSavePath string, coverSize int64, req *video.VideoPublishRequest) error {
	user,err:=db.QuertUserByUserId(userID)
	if err != nil {
		return err
	}
	if user == nil {
		return nil
	}
	
	VideoID := uuid.NewString()
	CoverID := uuid.NewString()
	//保存封面图片信息到数据库
	VideoURL := "/data/videos/" + user.Username + "_" + VideoID
	CoverURL := "/data/covers/" + user.Username + "_" + CoverID

	newCover := &db.Image{
		ID:               CoverID,
		UserID:           userID,
		URL:              CoverURL,
		OriginalFilename: coverFilename,
		Filepath:         coverSavePath,
		Filesize:         coverSize,
		MimeType:         "jpg",
	}

	if err = db.CreateImage(newCover); err != nil {
		return err
	}

	title := req.Title
	description := req.Description
	if title == "" {
		title = "Untitled"
	}
	if description == "" {
		description = "No description"
	}
	newVideo := &db.Video{
		ID:          VideoID,
		UserID:      userID,
		VideoUrl:    VideoURL,
		CoverUrl:    CoverURL,
		Title:       title,
		Description: description,
	}
	if err := db.CreateVideo(newVideo); err != nil {
		return err
	}
	return nil
}

//根据用户ID查询视频列表业务逻辑
func (s *VideoService) GetVideosByUserID(userID string, page int, pageSize int) ([]*db.Video,int64,error){
	if page <= 0 || pageSize <= 0 {
		return nil, 0, nil
	}
	if pageSize > 100 {
		pageSize = 100
	}
	if page < 1 {
		page = 1
	}
	videos, total,err := db.QueryVideosByUserID(userID, page, pageSize)
	if err != nil {
		return nil, 0, err
	}
	return videos, total, nil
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

//根据关键字查询视频列表业务逻辑
func (s *VideoService) SearchVideosByKeyword(keyword string, page int, pageSize int) ([]*db.Video, int64, error){
	if page <= 0 || pageSize <= 0 {
		return nil, 0, nil
	}
	if pageSize > 100 {
		pageSize = 100
	}
	if page < 1 {
		page = 1
	}
	videos, total, err := db.QueryVideosByKeyword(keyword, page, pageSize)
	if err != nil {
		return nil, 0, err
	}
	return videos, total, nil
}