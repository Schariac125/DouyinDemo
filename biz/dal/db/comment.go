package db

import (
	"douyin_demo/pkg/constants"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Comment struct {
	ID         string `gorm:"primaryKey;type:varchar(100)"`
	UserID     string
	VideoID    string
	ParentID   string
	LikeCount  int64
	ChildCount int64
	Content    string
	CreatedAt  time.Time
	UpdatedAt  time.Time
	DeletedAt  gorm.DeletedAt `gorm:"index"`
}

func (Comment) TableName() string {
	return constants.CommentTableName
}

// 评论操作，传入request参数，返回是否成功，即创建评论记录
// content: 评论内容
func CommentAction(userID, videoID, parentID, content string) (bool, error) {
	comment := &Comment{
		ID:       uuid.NewString(),
		UserID:   userID,
		VideoID:  videoID,
		ParentID: parentID,
		Content:  content,
	}

	if err := DB.Create(comment).Error; err != nil {
		return false, err
	}

	return true, nil
}

// 根据视频id查询评论列表
func QueryCommentsByVideoID(videoID string, page, pageSize int) ([]*Comment, error) {
	var comments []*Comment
	offset := (page - 1) * pageSize

	if err := DB.Where("video_id = ?", videoID).Order("created_at desc").Offset(offset).Limit(pageSize).Find(&comments).Error; err != nil {
		return nil, err
	}

	return comments, nil
}

// 根据parent_id查询子评论列表
func QueryCommentsByParentID(parentID string, page, pageSize int) ([]*Comment, error) {
	var comments []*Comment
	offset := (page - 1) * pageSize

	if err := DB.Where("parent_id = ?", parentID).Order("created_at desc").Offset(offset).Limit(pageSize).Find(&comments).Error; err != nil {
		return nil, err
	}

	return comments, nil
}

// 根据当前用户和评论id删除评论，videoID不为空时同时校验视频归属
func DeleteCommentByUserIDAndCommentID(userID, videoID, commentID string) (bool, error) {
	query := DB.Where("user_id = ? AND id = ?", userID, commentID)
	if videoID != "" {
		query = query.Where("video_id = ?", videoID)
	}
	result := query.Delete(&Comment{})
	if result.Error != nil {
		return false, result.Error
	}

	return result.RowsAffected > 0, nil
}

// 根据评论id查询评论
func QueryCommentByID(commentID string) (*Comment, error) {
	var comment Comment
	if err := DB.Where("id = ?", commentID).First(&comment).Error; err != nil {
		return nil, err
	}
	return &comment, nil
}
