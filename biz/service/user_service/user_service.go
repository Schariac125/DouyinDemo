package userservice

import (
	"context"
	"mime/multipart"

	"douyin_demo/biz/dal/db"
	"douyin_demo/biz/model/user"
	"douyin_demo/biz/mw/jwt"
	"douyin_demo/pkg/constants"
	"douyin_demo/pkg/errno"
	"douyin_demo/pkg/util"
	"github.com/google/uuid"
	"github.com/pquerna/otp/totp"
)

type UserService struct {
	ctx context.Context
}

func NewUserService(ctx context.Context) *UserService {
	return &UserService{ctx: ctx}
}

func (s *UserService) RegisterUser(req *user.RegisterRequest) error {
	username := req.Username
	foundUser, err := db.QuertUserByUsername(username)
	if err != nil {
		if err.Error() != "record not found" {
			return err
		}
	}
	if foundUser != nil {
		return errno.UserAlreadyExistErr
	}

	hashpassword, err := util.HashPassword(req.Password)
	if err != nil {
		return err
	}

	newUser := &db.User{
		ID:        uuid.NewString(),
		Username:  req.Username,
		Password:  hashpassword,
		AvatarUrl: constants.DefaultAvatarURL,
	}

	if err := db.CreateUser(newUser); err != nil {
		return err
	}

	return nil
}

func (s *UserService) LoginUser(req *user.LoginRequest) (*db.User, string, string, error) {
	username := req.Username
	foundUser, err := db.QuertUserByUsername(username)
	if err != nil {
		return nil, "", "", err
	}
	if foundUser == nil {
		return nil, "", "", errno.UserNotExistErr
	}

	if !util.CheckPasswordHash(req.Password, foundUser.Password) {
		return nil, "", "", errno.PasswordIsNotVerified
	}

	mfasecret, err := db.GetMFASecret(foundUser.ID)
	if err != nil {
		return nil, "", "", err
	}
	if mfasecret != "" {
		masterKey := []byte(constants.GetMFASecretKey())
		mfasecret, err = util.AESDecrypt(mfasecret, masterKey)
		if err != nil {
			return nil, "", "", err
		}
		if req.Code == nil {
			return nil, "", "", errno.MFACodeEmptyErr
		}
		isValid := totp.Validate(*req.Code, mfasecret)
		if !isValid {
			return nil, "", "", errno.MFAInvalidCodeErr
		}
	}
	accessToken, _, err := jwt.AuthMiddleware.TokenGenerator(foundUser)
	if err != nil {
		return nil, "", "", err
	}
	refreshToken, _, err := jwt.RefreshMiddleware.TokenGenerator(foundUser)
	if err != nil {
		return nil, "", "", err
	}
	return foundUser, accessToken, refreshToken, nil
}

func (s *UserService) GetInfo(userId string, req *user.GetInfoRequest) (*db.User, error) {
	foundUser, err := db.QuertUserByUserId(userId)
	if err != nil {
		return nil, err
	}
	if foundUser == nil {
		return nil, errno.UnableToRetrieveUserInfoErr
	}
	return foundUser, nil
}

func (s *UserService) PutAvatar(userId string, fileHeader *multipart.FileHeader, savePath string, req *user.PutAvatarRequest) (*db.User, error) {
	newImageId := uuid.NewString()
	avatarURL := constants.DefaultURL + "avatars/" + newImageId
	newImage := &db.Image{
		ID:               newImageId,
		UserID:           userId,
		URL:              avatarURL,
		OriginalFilename: fileHeader.Filename,
		Filepath:         savePath,
		Filesize:         fileHeader.Size,
		MimeType:         fileHeader.Header.Get("Content-Type"),
	}
	if err := db.CreateImage(newImage); err != nil {
		return nil, err
	}
	if err := db.UploadAvatar(userId, avatarURL); err != nil {
		return nil, err
	}
	foundUser, err := db.QuertUserByUserId(userId)
	if err != nil {
		return nil, err
	}
	return foundUser, nil
}

func (s *UserService) QrcodeMFAAuth(userId string, req *user.QrcodeMFAAuthRequest) (string, []byte, error) {
	user, err := db.QuertUserByUserId(userId)
	if err != nil {
		return "", nil, err
	}
	if user == nil {
		return "", nil, errno.UnableToRetrieveUserInfoErr
	}
	key, qrCode, err := util.GenerateMFASecret(user.Username)
	if err != nil {
		return "", nil, err
	}
	masterKey := []byte(constants.GetMFASecretKey())
	secretKey, err := util.AESGCMEncrypt(key, masterKey)
	if err != nil {
		return "", nil, err
	}
	if err := db.UpdateMFASecret(userId, secretKey); err != nil {
		return "", nil, err
	}
	return key, qrCode, nil
}

func (s *UserService) BindMFA(userId string, req *user.BindMFARequest) error {
	var err error
	if req.Code == nil && req.Secret == nil {
		return errno.MFACodeEmptyErr
	}

	user, err := db.QuertUserByUserId(userId)
	if err != nil {
		return err
	}
	if user == nil {
		return errno.UnableToRetrieveUserInfoErr
	}

	mfaSecret, err := db.GetMFASecret(userId)
	if err != nil {
		return err
	}
	if mfaSecret == "" {
		return errno.MFAInvalidSecretErr
	}
	masterKey := []byte(constants.GetMFASecretKey())
	mfaSecret, err = util.AESDecrypt(mfaSecret, masterKey)
	if err != nil {
		return err
	}
	if req.Code != nil {
		isValid := totp.Validate(*req.Code, mfaSecret)
		if !isValid {
			return errno.MFAInvalidCodeErr
		}
	} else {
		if *req.Secret != mfaSecret {
			return errno.MFAInvalidSecretErr
		}
	}
	return nil
}

func (s *UserService) SearchImage(filename string, req *user.SearchImageRequest) (string, error) {
	var err error
	imageURL, err := db.QueryImageByFilename(filename)
	if err != nil {
		return "", err
	}
	return imageURL, nil
}
