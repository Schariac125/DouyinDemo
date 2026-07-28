# Douyin Demo

基于 CloudWeGo Hertz 的抖音风格后端服务示例，包含用户、视频、评论、点赞、关注关系、MFA、图片/视频上传等模块。项目采用常见三层结构：handler 负责 HTTP 入参和响应，service 负责业务规则，dal/db 负责数据库访问。

## 技术栈

- Go 1.25.1
- CloudWeGo Hertz
- GORM + MySQL
- go-redis + Redis
- hertz-contrib/jwt
- TOTP MFA
- Docker Compose
- ffmpeg，用于生成视频封面

## 功能模块

- 用户注册、登录、用户信息查询
- JWT access token / refresh token
- MFA 二次验证绑定和登录校验
- 头像上传、图片检索
- 视频发布、视频流、视频列表、热门视频、视频搜索
- 评论发布、评论列表、评论删除
- 点赞/取消点赞、点赞列表
- 关注、关注列表、粉丝列表、好友列表

## 目录结构

```text
D:.
|   .dockerignore
|   .env.example
|   .gitignore
|   .hz
|   docker-compose.yml
|   Dockerfile
|   go.mod
|   go.sum
|   LICENSE
|   main.go
|   README.md
|   router.go
|   router_gen.go
|
+---biz
|   |   init.go
|   |
|   +---dal
|   |   \---db
|   |           comment.go
|   |           init.go
|   |           like.go
|   |           social.go
|   |           user.go
|   |           video.go
|   |
|   +---handler
|   |   |   ping.go
|   |   |
|   |   +---comment
|   |   |       comment_ser.go
|   |   |
|   |   +---like
|   |   |       like_ser.go
|   |   |
|   |   +---social
|   |   |       social_ser.go
|   |   |
|   |   +---user
|   |   |       user_ser.go
|   |   |
|   |   \---video
|   |           video_ser.go
|   |
|   +---model
|   |   +---comment
|   |   |       comment.go
|   |   |
|   |   +---common
|   |   |       common.go
|   |   |
|   |   +---like
|   |   |       like.go
|   |   |
|   |   +---social
|   |   |       social.go
|   |   |
|   |   +---user
|   |   |       user.go
|   |   |
|   |   \---video
|   |           video.go
|   |
|   +---mw
|   |   +---jwt
|   |   |       jwt.go
|   |   |
|   |   \---redis
|   |           init.go
|   |           like_redis.go
|   |           video_redis.go
|   |
|   +---pack
|   |       comment.go
|   |       social.go
|   |       video.go
|   |
|   +---router
|   |   |   register.go
|   |   |
|   |   +---comment
|   |   |       comment.go
|   |   |       middleware.go
|   |   |
|   |   +---like
|   |   |       like.go
|   |   |       middleware.go
|   |   |
|   |   +---social
|   |   |       middleware.go
|   |   |       social.go
|   |   |
|   |   +---user
|   |   |       middleware.go
|   |   |       user.go
|   |   |
|   |   \---video
|   |           middleware.go
|   |           video.go
|   |
|   \---service
|       +---comment_service
|       |       comment_service.go
|       |
|       +---like_service
|       |       like_service.go
|       |
|       +---social_service
|       |       social_service.go
|       |
|       +---user_service
|       |       user_service.go
|       |
|       \---video_service
|               video_service.go
|
+---idl
|       comment.thrift
|       common.thrift
|       like.thrift
|       social.thrift
|       user.thrift
|       video.thrift
|
\---pkg
    +---configs
    |   +---mysql
    |   |       init.sql
    |   |
    |   \---redis
    |           redis.conf
    |
    +---constants
    |       constant.go
    |
    +---data
    |   +---avatars
    |   +---covers
    |   \---videos
    |
    +---errno
    |       errno.go
    |
    \---util
            bcrypt.go
            mfa.go
            upload.go
```

## 环境变量

服务启动时会读取以下环境变量，缺失时会直接退出：

| 变量 | 说明 | 示例 |
| --- | --- | --- |
| `DB_DSN` | MySQL DSN | `douyin:development_password@tcp(mysql:3306)/douyin_demo?charset=utf8mb4&parseTime=True&loc=Local` |
| `RedisAddr` | Redis 地址 | `redis:6379` |
| `JWT_SECRET_KEY` | JWT 签名密钥 | 使用 `openssl rand -base64 32` 生成 |
| `MFASecretKey` | MFA secret 的 AES 密钥，长度必须为 16/24/32 字节 | `0123456789abcdef0123456789abcdef` |

可以参考 [.env.example](.env.example)。

## 本地运行

需要本机已启动 MySQL 和 Redis，并设置好环境变量。

```bash
go mod download
go run .
```

服务默认监听 Hertz 的默认端口 `8888`。

健康检查：

```bash
curl http://127.0.0.1:8888/ping
```

## Docker Compose 部署

项目根目录已经提供 Docker 部署文件：

- `Dockerfile`：构建应用镜像，并安装 `ffmpeg`
- `docker-compose.yml`：启动 app、mysql、redis
- `.env.example`：环境变量模板
- `.dockerignore`：控制 Docker 构建上下文

启动：

```bash
copy .env.example .env
# 按需修改 .env 中的密钥和端口
docker compose up --build
```

后台运行：

```bash
docker compose up -d --build
```

停止：

```bash
docker compose down
```

如果需要删除数据库和 Redis 数据卷重新初始化：

```bash
docker compose down -v
```

注意：`pkg/configs/mysql/init.sql` 只会在 MySQL 数据卷首次创建时自动执行。

## 数据库初始化

MySQL 初始化脚本位于：

```text
pkg/configs/mysql/init.sql
```

包含以下表：

- `users`
- `images`
- `videos`
- `comments`
- `likes`
- `socials`

## 常用接口概览

| 模块 | 方法 | 路径 | 说明 |
| --- | --- | --- | --- |
| 健康检查 | GET | `/ping` | 服务存活检查 |
| 用户 | POST | `/user/register` | 注册 |
| 用户 | POST | `/user/login` | 登录 |
| 用户 | GET | `/user/info` | 用户信息 |
| 用户 | PUT | `/user/avatar/upload` | 上传头像，需要 token |
| MFA | GET | `/auth/mfa/qrcode` | 获取 MFA 二维码，需要 token |
| MFA | POST | `/auth/mfa/bind` | 绑定 MFA，需要 token |
| 视频 | GET | `/video/feed` | 视频流 |
| 视频 | POST | `/video/publish` | 发布视频，需要 token |
| 视频 | GET | `/video/list` | 用户视频列表 |
| 视频 | GET | `/video/popular` | 热门视频 |
| 视频 | POST | `/video/search` | 搜索视频 |
| 评论 | POST | `/comment/publish` | 发布评论，需要 token |
| 评论 | GET | `/comment/list` | 评论列表 |
| 评论 | DELETE | `/comment/delete` | 删除评论，需要 token |
| 点赞 | POST | `/like/action` | 点赞/取消点赞，需要 token |
| 点赞 | GET | `/like/list` | 点赞列表，需要 token |
| 关系 | POST | `/relation/action` | 关注/取消关注，需要 token |
| 关系 | GET | `/following/list` | 关注列表 |
| 关系 | GET | `/follower/list` | 粉丝列表 |
| 关系 | GET | `/friends/list` | 好友列表，需要 token |

## 开发检查

```bash
go test ./...
```

如果在 Windows 上遇到 Go build cache 权限问题，可以清理或调整本机 Go 缓存目录权限后重试。
