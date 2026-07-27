package jwt

import (
	"douyin_demo/pkg/constants"
	"fmt"
	"os"
	"context"
	"github.com/cloudwego/hertz/pkg/app"
	hertzjwt "github.com/hertz-contrib/jwt"
	"douyin_demo/biz/dal/db"
)

//从环境变量中获取JWT密钥
func GetJWTkey() []byte{
	key := os.Getenv("JWT_SECRET_KEY")
	if key == "" {
		fmt.Fprintf(os.Stderr, "fatal: JWT_SECRET_KEY is not set. Generate one with: openssl rand -base64 32\n")
		os.Exit(1)
	}
	return []byte(key)
}
var AuthMiddleware *hertzjwt.HertzJWTMiddleware
var RefreshMiddleware *hertzjwt.HertzJWTMiddleware
var err error

func InitJWT(){
	AuthMiddleware,err = hertzjwt.New(&hertzjwt.HertzJWTMiddleware{
		Key: GetJWTkey(),
		Timeout: constants.AccessTokenTimeout,
		TokenLookup:   "header:Access-Token",//从header中获取token
		TokenHeadName: "Bearer",//token前缀, 中间件自动剥离
		IdentityKey: constants.JwtIdentityKey,

		//将id存入到token中去
		PayloadFunc: func(data interface{}) hertzjwt.MapClaims {
         if v, ok := data.(*db.User); ok {
            return hertzjwt.MapClaims{
               constants.JwtIdentityKey: v.ID,
            }
         }
         return hertzjwt.MapClaims{}
      	},

		IdentityHandler: func(ctx context.Context, c *app.RequestContext) interface{} {
			claims := hertzjwt.ExtractClaims(ctx, c)
			if id, ok := claims[constants.JwtIdentityKey]; ok {
				return id
			}
			return nil
		},
	})

	if err!=nil{
		fmt.Fprintf(os.Stderr, "fatal: failed to initialize JWT middleware: %v\n", err)
		os.Exit(1)
	}

	RefreshMiddleware,err = hertzjwt.New(&hertzjwt.HertzJWTMiddleware{
		Key: GetJWTkey(),
		Timeout: constants.RefreshTokenTimeout,
		TokenLookup:   "header:Refresh-Token",//从header中获取token
		TokenHeadName: "Bearer",//token前缀, 中间件自动剥离
		IdentityKey: constants.JwtIdentityKey,
		PayloadFunc: func(data interface{}) hertzjwt.MapClaims {
		 if v, ok := data.(*db.User); ok {
			return hertzjwt.MapClaims{
			   constants.JwtIdentityKey: v.ID,
			}
		 }
		 return hertzjwt.MapClaims{}
	  	},
		IdentityHandler: func(ctx context.Context, c *app.RequestContext) interface{} {
			claims := hertzjwt.ExtractClaims(ctx, c)
			if id, ok := claims[constants.JwtIdentityKey]; ok {
				return id
			}
			return nil
		},
	})
	if err!=nil{
		fmt.Fprintf(os.Stderr, "fatal: failed to initialize JWT middleware: %v\n", err)
		os.Exit(1)
	}
}
