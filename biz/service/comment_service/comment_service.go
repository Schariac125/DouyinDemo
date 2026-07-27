package commentservice

import (
	"context"
	"douyin_demo/biz/dal/db"
	"douyin_demo/pkg/errno"
)

type CommentService struct {
	ctx context.Context
}

func NewCommentService(ctx context.Context) *CommentService {
	return &CommentService{ctx: ctx}
}

// 评论操作，传入video_id, comment_id, content，返回是否成功，即创建评论记录
// content: 评论内容 一旦这个为空，直接返回错误
// 大体逻辑和点赞操作类似，先判断用户是否存在，再判断video_id和comment_id是否存在，最后调用db包中的方法
func (s *CommentService) CommentAction(userID, videoID, commentID, content string) error {
	if _, err := db.QuertUserByUserId(userID); err != nil {
		return err
	}

	if content == "" {
		return errno.ParamErr
	}

	if videoID == "" && commentID == "" {
		return errno.ParamErr
	}

	if videoID != "" {
		if _, err := db.QueryVideoByID(videoID); err != nil {
			return err
		}
	}

	if commentID != "" {
		if _, err := db.QueryCommentByID(commentID); err != nil {
			return err
		}
	}

	_, err := db.CommentAction(userID, videoID, commentID, content)
	if err != nil {
		return err
	}

	return nil
}

// 评论列表，传入video_id，comment_id，页码和每页数量，返回评论列表
// 大体逻辑和点赞操作类似，先判断用户是否存在，再判断video_id和comment_id是否存在，最后调用db包中的方法
func (s *CommentService) QueryComments(userID, videoID, commentID string, page, pageSize int) ([]*db.Comment, error) {
	if _, err := db.QuertUserByUserId(userID); err != nil {
		return nil, err
	}

	if videoID == "" && commentID == "" {
		return nil, errno.ParamErr
	}

	if videoID != "" {
		if _, err := db.QueryVideoByID(videoID); err != nil {
			return nil, err
		}
		comments, err := db.QueryCommentsByVideoID(videoID, page, pageSize)
		if err != nil {
			return nil, err
		}
		return comments, nil
	}

	if _, err := db.QueryCommentByID(commentID); err != nil {
		return nil, err
	}
	comments, err := db.QueryCommentsByParentID(commentID, page, pageSize)
	if err != nil {
		return nil, err
	}
	return comments, nil
}

// 删除评论，传入参数为user_id, video_id, comment_id，返回是否成功，即删除评论记录
func (s *CommentService) DeleteComment(userID, videoID, commentID string) error {
	if _, err := db.QuertUserByUserId(userID); err != nil {
		return err
	}
	if commentID == "" {
		return errno.ParamErr
	}

	if videoID != "" {
		if _, err := db.QueryVideoByID(videoID); err != nil {
			return err
		}
	}

	comment, err := db.QueryCommentByID(commentID)
	if err != nil {
		return err
	}

	if comment.UserID != userID {
		return errno.ParamErr
	}
	if videoID != "" && comment.VideoID != videoID {
		return errno.ParamErr
	}

	deleted, err := db.DeleteCommentByUserIDAndCommentID(userID, videoID, commentID)
	if err != nil {
		return err
	}
	if !deleted {
		return errno.ParamErr
	}

	return nil
}
