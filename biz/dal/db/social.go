package db

import (
	"douyin_demo/pkg/constants"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Social struct {
	ID         string `gorm:"primaryKey;type:varchar(100)"`
	FollowerID string
	FollowedID string
	CreatedAt  time.Time
	UpdatedAt  time.Time
	DeletedAt  gorm.DeletedAt `gorm:"index"`
}

func (Social) TableName() string {
	return constants.SocialTableName
}

// 关注操作，传入followerID和followedID，还有action参数，action=1表示关注，action=2表示取消关注
func FollowAction(followerID, followedID string, action int64) (bool, error) {
	switch action {
	case 1:
		social := &Social{
			ID:         uuid.NewString(),
			FollowerID: followerID,
			FollowedID: followedID,
		}

		if err := DB.Create(social).Error; err != nil {
			return false, err
		}

		return true, nil
	case 2:
		result := DB.Where("follower_id = ? AND followed_id = ?", followerID, followedID).Delete(&Social{})
		if result.Error != nil {
			return false, result.Error
		}

		return result.RowsAffected > 0, nil
	default:
		return false, nil
	}
}

func QueryFollowListByUserID(userID string, page, pageSize int) ([]*Social, error) {
	var socials []*Social
	offset := (page - 1) * pageSize

	if err := DB.Where("follower_id = ?", userID).Order("created_at desc").Offset(offset).Limit(pageSize).Find(&socials).Error; err != nil {
		return nil, err
	}

	return socials, nil
}

func QueryFansListByUserID(userID string, page, pageSize int) ([]*Social, error) {
	var socials []*Social
	offset := (page - 1) * pageSize

	if err := DB.Where("followed_id = ?", userID).Order("created_at desc").Offset(offset).Limit(pageSize).Find(&socials).Error; err != nil {
		return nil, err
	}

	return socials, nil
}

func QueryFriendListByUserID(userID string, page, pageSize int) ([]*Social, error) {
	var socials []*Social
	offset := (page - 1) * pageSize

	if err := DB.Where("follower_id = ?", userID).
		Where("followed_id IN (?)", DB.Model(&Social{}).Select("follower_id").Where("followed_id = ?", userID)).
		Order("created_at desc").
		Offset(offset).
		Limit(pageSize).
		Find(&socials).Error; err != nil {
		return nil, err
	}

	return socials, nil
}