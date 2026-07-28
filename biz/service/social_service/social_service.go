package socialservice

import (
	"context"

	"douyin_demo/biz/dal/db"
	"douyin_demo/pkg/errno"
)

type SocialService struct {
	ctx context.Context
}

func NewSocialService(ctx context.Context) *SocialService {
	return &SocialService{ctx: ctx}
}

func (s *SocialService) FollowAction(followerID, followedID string, action int64) error {
	if action != 1 && action != 2 {
		return errno.ParamErr
	}

	if followerID == "" || followedID == "" {
		return errno.ParamErr
	}
	if followerID == followedID {
		return errno.ParamErr
	}

	if _, err := db.QuertUserByUserId(followerID); err != nil {
		return err
	}

	if _, err := db.QuertUserByUserId(followedID); err != nil {
		return err
	}

	_, err := db.FollowAction(followerID, followedID, action)
	if err != nil {
		return err
	}

	return nil
}

func (s *SocialService) QueryFollowListByUserID(userID string, page, pageSize int) ([]*db.Social, error) {
	if _, err := db.QuertUserByUserId(userID); err != nil {
		return nil, err
	}

	if page <= 0 || pageSize <= 0 {
		return nil, errno.ParamErr
	}

	return db.QueryFollowListByUserID(userID, page, pageSize)
}

func (s *SocialService) QueryFansListByUserID(userID string, page, pageSize int) ([]*db.Social, error) {
	if _, err := db.QuertUserByUserId(userID); err != nil {
		return nil, err
	}

	if page <= 0 || pageSize <= 0 {
		return nil, errno.ParamErr
	}

	return db.QueryFansListByUserID(userID, page, pageSize)
}

func (s *SocialService) QueryFriendListByUserID(userID string, page, pageSize int) ([]*db.Social, error) {
	if _, err := db.QuertUserByUserId(userID); err != nil {
		return nil, err
	}

	if page <= 0 || pageSize <= 0 {
		return nil, errno.ParamErr
	}

	return db.QueryFriendListByUserID(userID, page, pageSize)
}
