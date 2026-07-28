package pack

import (
	"douyin_demo/biz/dal/db"
	"douyin_demo/biz/model/common"
)

func Socials(models []*db.Social) []*common.SocialDTO {
	socials := make([]*common.SocialDTO, 0, len(models))
	for _, m := range models {
		socials = append(socials, Social(m))
	}
	return socials
}

func Social(model *db.Social) *common.SocialDTO {
	user, err := db.QuertUserByUserId(model.FollowedID)
	if err != nil || user == nil {
		return &common.SocialDTO{
			ID: model.FollowedID,
		}
	}

	return &common.SocialDTO{
		ID:        user.ID,
		Username:  user.Username,
		AvatarURL: user.AvatarUrl,
	}
}
