package constants

import (
	"fmt"
	"os"
	"time"
)

func GetMySQLDSN() string {
	dsn := os.Getenv("DB_DSN")
	if dsn == "" {
		fmt.Fprintf(os.Stderr, "fatal: DB_DSN is not set\n")
		os.Exit(1)
	}
	return dsn
}

func GetRedisAddr() string {
	redis := os.Getenv("RedisAddr")
	if redis == "" {
		fmt.Fprintf(os.Stderr, "fatal: RedisAddr is not set\n")
		os.Exit(1)
	}
	return redis
}

func GetMFASecretKey() []byte {
	key := os.Getenv("MFASecretKey")
	if key == "" {
		fmt.Fprintf(os.Stderr, "fatal: MFASecretKey is not set\n")
		os.Exit(1)
	}
	return []byte(key)
}

const (
	UserTableName  = "users"
	VideoTableName = "videos"
	LikeTableName  = "likes"
	CommentTableName = "comments"
	SocialTableName = "socials"
)

const (
	AccessTokenTimeout    = 2 * time.Hour
	RefreshTokenTimeout   = 7 * 24 * time.Hour
	JwtIdentityKey        = "user_id"
	ContextCurrentUserKey = "user_id"
)

const (
	Host             = "http://127.0.0.1:8080"
	DefaultURL       = Host + "/static/"
	DefaultAvatarURL = Host + "/static/avatars/default_avatar.jpg"
)

// redis
const (
	PopularVideosKey          = ":popular_videos"
	VideoCacheLimit           = 100
	PopularVideoCacheTTL      = 10 * time.Minute
	PopularVideoRefreshPeriod = 5 * time.Minute
)

