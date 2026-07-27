package db

import (
	"context"
	"douyin_demo/biz/mw/redis"
	"douyin_demo/pkg/constants"
	"time"

	"gorm.io/gorm"
)

type Video struct {
	ID           string `gorm:"primaryKey;type:varchar(100)"`
	UserID       string
	VideoUrl     string
	CoverUrl     string
	Title        string
	Description  string
	VisitCount   int64
	LikeCount    int64
	CommentCount int64
	CreatedAt    time.Time
	UpdatedAt    time.Time
	DeletedAt    gorm.DeletedAt `gorm:"index"`
}

func (Video) TableName() string {
	return constants.VideoTableName
}

// 创建视频
func CreateVideo(video *Video) error {
	return DB.Create(video).Error
}

// 根据视频ID查询视频
func QueryVideoByID(videoID string) (*Video, error) {
	var video Video
	if err := DB.Where("id = ?", videoID).First(&video).Error; err != nil {
		return nil, err
	}
	return &video, nil
}

// 根据用户ID查询视频列表
func QueryVideosByUserID(userID string, page int, pageSize int) ([]*Video,int64,error) {
	var videos []*Video
	offset := (page - 1) * pageSize
	//执行查询，按照时间倒叙排列，最先发布的在前面,并返回总数
	var total int64
	if err := DB.Model(&Video{}).Where("user_id = ?", userID).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if err := DB.Where("user_id = ?", userID).Order("created_at desc").Offset(offset).Limit(pageSize).Find(&videos).Error; err != nil {
		return nil, 0, err
	}
	return videos, total, nil
}

// 根据关键字查询视频列表，视频的标题或描述中只要有关键字就可以被查询出来
func QueryVideosByKeyword(keyword string, page int, pageSize int) ([]*Video, int64, error) {
	var videos []*Video
	offset := (page - 1) * pageSize
	var total int64
	//执行查询，按照时间倒叙排列，最先发布的在前面
	if err := DB.Model(&Video{}).Where("title LIKE ? OR description LIKE ?", "%"+keyword+"%", "%"+keyword+"%").Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if err := DB.Where("title LIKE ? OR description LIKE ?", "%"+keyword+"%", "%"+keyword+"%").Order("created_at desc").Offset(offset).Limit(pageSize).Find(&videos).Error; err != nil {
		return nil, 0, err
	}
	return videos, total, nil
}

// 根据视频点击量查询视频列表，点击量大的在前面
// 这个应该要打一个redis缓存，存储点击量大的前100条视频，定时更新
func QueryVideosByVisitCount(page int, pageSize int) ([]*Video, error) {
	offset := (page - 1) * pageSize
	var videos []*Video
	ctx := context.Background()
	//如果落在redis缓存区间内
	if offset < constants.VideoCacheLimit {
		end := offset + pageSize
		if end > constants.VideoCacheLimit {
			end = constants.VideoCacheLimit
		}

		cachedIDs, err := redis.GetPopularVideoIDs(ctx, int64(offset), int64(end-1))
		if err == nil && len(cachedIDs) > 0 {
			if err := DB.Where("id IN ?", cachedIDs).Find(&videos).Error; err != nil {
				return nil, err
			}

			videoMap := make(map[string]*Video, len(videos))
			for _, video := range videos {
				videoMap[video.ID] = video
			}

			orderedVideos := make([]*Video, 0, len(cachedIDs))
			for _, id := range cachedIDs {
				if video, ok := videoMap[id]; ok {
					orderedVideos = append(orderedVideos, video)
				}
			}

			if len(orderedVideos) == pageSize || end == constants.VideoCacheLimit {
				return orderedVideos, nil
			}
		}
	}

	if err := DB.Order("visit_count desc").Offset(offset).Limit(pageSize).Find(&videos).Error; err != nil {
		return nil, err
	}
	return videos, nil
}

// 获取首页视频流，在某个时间后的全部拿出来，一次返回五十条
func QueryVideosByTime(lastTime time.Time) ([]*Video, error) {
	var videos []*Video
	//执行查询，按照时间倒叙排列，最先发布的在前面
	if err := DB.Where("created_at < ?", lastTime).Order("created_at desc").Limit(50).Find(&videos).Error; err != nil {
		return nil, err
	}
	return videos, nil
}

// 上传视频封面
func UpdateVideoCover(videoID string, coverUrl string) error {
	return DB.Model(&Video{}).Where("id = ?", videoID).Update("cover_url", coverUrl).Error
}

// 根据视频ID查询所属用户ID
func QueryUserIDByVideoID(videoID string) (string, error) {
	var video Video
	if err := DB.Select("user_id").Where("id = ?", videoID).First(&video).Error; err != nil {
		return "", err
	}
	return video.UserID, nil
}
