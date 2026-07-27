package pack

import (
	"douyin_demo/biz/dal/db"
	"douyin_demo/biz/model/common"
)

func Comments(models []*db.Comment) []*common.Comment {
	comments := make([]*common.Comment, 0, len(models))
	for _, m := range models {
		comments = append(comments, Comment(m))
	}
	return comments
}

func Comment(model *db.Comment) *common.Comment {
	var deleteAtStr string
	if model.DeletedAt.Valid {
		deleteAtStr = model.DeletedAt.Time.Format("2006-01-02 15:04:05")
	}

	createAt := model.CreatedAt.Format("2006-01-02 15:04:05")
	updateAt := model.UpdatedAt.Format("2006-01-02 15:04:05")

	return &common.Comment{
		ID:         model.ID,
		UserID:     model.UserID,
		VideoID:    model.VideoID,
		ParentID:   model.ParentID,
		LikeCount:  model.LikeCount,
		ChildCount: model.ChildCount,
		Content:    model.Content,
		CreateAt:   createAt,
		UpdateAt:   updateAt,
		DeleteAt:   deleteAtStr,
	}
}
