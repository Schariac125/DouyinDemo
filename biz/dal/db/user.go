package db

import (
	"douyin_demo/pkg/constants"
	"time"

	"gorm.io/gorm"
)

type User struct {
	ID        string `gorm:"primaryKey;type:varchar(100)"`
	Username  string `gorm:"unique"`
	Password  string
	AvatarUrl  string
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt `gorm:"index"`
	MfaSecret string `gorm:"type:varchar(100)"`
}

type Image struct {
	ID               string `gorm:"primaryKey;type:varchar(100)"`
	UserID           string
	URL              string
	OriginalFilename string
	Filepath         string
	Filesize         int64
	MimeType         string
	CreatedAt        time.Time
	UpdatedAt        time.Time
	DeletedAt        gorm.DeletedAt `gorm:"index"`
}

func (User) TableName() string{
	return constants.UserTableName
}

func CreateUser(user *User) error{
	return DB.Create(user).Error
}

func CreateImage(image *Image) error{
	return DB.Create(image).Error
}

func QuertUserByUsername(username string)(*User,error){
	var user User
	if err:=DB.Where("username=?",username).First(&user).Error;err!=nil{
		return nil,err
	}
	return &user,nil
}

func QuertUserByUserId(user_id string) (*User,error){
	var user User
	if err:=DB.Where("id=?",user_id).First(&user).Error;err!=nil{
		return nil,err
	}
	return &user,nil
}

func UploadAvatar(user_id,avatar_url string) error{
	return DB.Model(&User{}).Where("id=?",user_id).Update("avatar_url",avatar_url).Error
}

func UpdateMFASecret(user_id, mfa_secret string) error {
	return DB.Model(&User{}).Where("id = ?", user_id).Update("mfa_secret", mfa_secret).Error
}

func GetMFASecret(user_id string) (string, error) {
	var user User
	if err := DB.Model(&User{}).Where("id = ?", user_id).Select("mfa_secret").Take(&user).Error; err != nil {
		return "", err
	}
	return user.MfaSecret, nil
}

func QueryImageByFilename(filename string) (string, error) {
	var image Image
	if err := DB.Where("original_filename = ?", filename).First(&image).Error; err != nil {
		return "", err
	}
	return image.URL, nil
}