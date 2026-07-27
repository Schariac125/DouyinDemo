package db

import (
	"douyin_demo/pkg/constants"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Like struct {
	ID           string `gorm:"primaryKey;type:varchar(100)"`
	UserID       string
	LikeableID   string
	LikeableType string
	CreatedAt    time.Time
	UpdatedAt    time.Time
	DeletedAt    gorm.DeletedAt `gorm:"index"`
}

func (Like) TableName() string {
	return constants.LikeTableName
}

// 按照用户ID查询用户点赞的视频，并以视频列表的形式返回
func QueryLikedVideosByUserID(userID string, page int, pageSize int) ([]*Video, int64, error) {
	var videos []*Video
	var total int64
	offset := (page - 1) * pageSize

	likeQuery := DB.Model(&Like{}).Where("user_id = ? AND likeable_type = ?", userID, "video")

	if err := likeQuery.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := DB.Model(&Video{}).
		Select("videos.*").
		Joins("JOIN likes ON likes.likeable_id = videos.id").
		Where("likes.user_id = ? AND likes.likeable_type = ?", userID, "video").
		Order("likes.created_at desc").
		Offset(offset).
		Limit(pageSize).
		Find(&videos).Error; err != nil {
		return nil, 0, err
	}

	return videos, total, nil
}

// 点赞操作，传入request参数，返回是否成功，即创建/删除点赞记录
// action_type: 1表示点赞，2表示取消点赞
func LikeAction(userID, likeableID, likeableType, actionType string) (bool, error) {
	switch actionType {
	case "1":
		var count int64
		if err := DB.Model(&Like{}).
			Where("user_id = ? AND likeable_id = ? AND likeable_type = ?", userID, likeableID, likeableType).
			Count(&count).Error; err != nil {
			return false, err
		}

		if count > 0 {
			return true, nil
		}

		like := &Like{
			ID:           uuid.NewString(),
			UserID:       userID,
			LikeableID:   likeableID,
			LikeableType: likeableType,
		}

		if err := DB.Create(like).Error; err != nil {
			return false, err
		}

		return true, nil
	case "2":
		result := DB.Where("user_id = ? AND likeable_id = ? AND likeable_type = ?", userID, likeableID, likeableType).Delete(&Like{})
		if result.Error != nil {
			return false, result.Error
		}
		return result.RowsAffected > 0, nil
	default:
		return false, nil
	}
}

