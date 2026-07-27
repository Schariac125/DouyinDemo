include "common.thrift"

namespace go like

//点赞操作,要写上下文带token
//1 点赞 2 取消点赞
struct LikeActionRequest{
    1: optional string video_id(api.form="video_id")
    2: optional string comment_id(api.form="comment_id")
    3: optional string action_type(api.form="action_type")
}

struct LikeActionResponse{
    1: common.BaseResponse base
}

//点赞列表
//目前只返回视频, 还是要带token
struct LikeListRequest{
    1: optional string user_id(api.query="user_id")
    2: optional i64 page_size(api.query="page_size")
    3: optional i64 page_num(api.query="page_num")
}

struct LikeListResponse{
    1: common.BaseResponse base
    2: common.VideoDataForListResponse data
}

//点赞相关接口
service LikeSer{
    LikeActionResponse LikeAction(1:LikeActionRequest req)(api.post="/like/action")
    LikeListResponse LikeList(1:LikeListRequest req)(api.get="/like/list")
}