package pack

import (
	"douyin_demo/biz/dal/db"
	"douyin_demo/biz/model/common"
)

func Videos(models []*db.Video) []*common.Video {
	videos := make([]*common.Video, 0, len(models))
	for _, m := range models {
		videos = append(videos, Video(m))
	}
	return videos
}

func Video(model *db.Video) *common.Video {
	var deleteAtStr string
	if model.DeletedAt.Valid {
		deleteAtStr = model.DeletedAt.Time.Format("2006-01-02 15:04:05")
	}

	CreateAt := model.CreatedAt.Format("2006-01-02 15:04:05")
	UpdateAt := model.UpdatedAt.Format("2006-01-02 15:04:05")

	return &common.Video{
		ID:           model.ID,
		UserID:       model.UserID,
		VideoURL:     model.VideoUrl,
		CoverURL:     model.CoverUrl,
		Title:        model.Title,
		Description:  model.Description,
		VisitCount:   model.VisitCount,
		LikeCount:    model.LikeCount,
		CommentCount: model.CommentCount,
		CreateAt:     CreateAt,
		UpdateAt:     UpdateAt,
		DeleteAt:     deleteAtStr,
	}
}
