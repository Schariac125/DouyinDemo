package util

import (
	"github.com/pquerna/otp/totp"
	"bytes"
	"image/png"
)
//生成密钥二维码
func GenerateMFASecret(username string) (string, []byte, error){
	key,err:= totp.Generate(totp.GenerateOpts{
		Issuer: "douyin_demo",
		AccountName: username,
	})

	if err!=nil{
		return "", nil, err
	}

	qrImage,err:=key.Image(200,200)
	if err!=nil{
		return "", nil, err
	}

	var buf bytes.Buffer
    err = png.Encode(&buf, qrImage)
    if err != nil {
        return "", nil, err
    }
	return key.Secret(), buf.Bytes(), nil
} 