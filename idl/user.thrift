include "common.thrift"

namespace go user

//注册
struct RegisterRequest{
    1: string username(api.form="username")
    2: string password(api.form="password")
}

struct RegisterResponse{
    1: common.BaseResponse base
}
//登录
struct LoginRequest{
    1: string username(api.form="username")
    2: string password(api.form="password")
    3: optional string code(api.form="code")
}

struct LoginResponse{
    1: common.BaseResponse base
    2: common.UserDataResponse data
}
//拿信息
struct GetInfoRequest{
    1: optional string user_id(api.query="user_id")
}

struct GetInfoResponse{
    1: common.BaseResponse base
    2: common.UserDataResponse data
}
//上传头像
struct PutAvatarRequest{
    // 1: optional file data(api.form="data")
}

struct PutAvatarResponse{
    1: common.BaseResponse base
    2: common.UserDataResponse data
}

//获取MFA qrcode
struct QrcodeMFAAuthRequest{
    // No parameters
    // 开启 MFA 时使用
}

struct QrcodeMFAAuthResponse{
    1: common.BaseResponse base
    2: common.QrcodeMFAAuthResponse data
}

//绑定MFA
struct BindMFARequest{
    1: optional string code(api.form="code")
    2: optional string secret(api.form="secret")
}

struct BindMFAResponse{
    1: common.BaseResponse base
}

//以图搜图
struct SearchImageRequest{
    // 1: optional file data(api.form="data")
}

struct SearchImageResponse{
    1: common.BaseResponse base
    2: string data
}

service UserSer{
    RegisterResponse RegisterUser(1:RegisterRequest req)(api.post="/user/register")
    LoginResponse LoginUser(1:LoginRequest req)(api.post="/user/login")
    GetInfoResponse GetInfo(1:GetInfoRequest req)(api.get="/user/info")
    PutAvatarResponse PutAvatar(1:PutAvatarRequest req)(api.put="/user/avatar/upload")
    QrcodeMFAAuthResponse QrcodeMFAAuth(1:QrcodeMFAAuthRequest req)(api.get="/auth/mfa/qrcode")
    BindMFAResponse BindMFA(1:BindMFARequest req)(api.post="/auth/mfa/bind")
    SearchImageResponse SearchImage(1:SearchImageRequest req)(api.post="/user/image/search")
}