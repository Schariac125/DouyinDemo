include "common.thrift"

namespace go social

//关注操作
struct FollowActionRequest{
    1: string to_user_id(api.form="to_user_id")
    2: i64 action_type(api.form="action_type")
}

struct FollowActionResponse{
    1: common.BaseResponse base
}

//关注列表
struct FollowListRequest{
    1: string user_id(api.query="user_id")
    2: optional i64 page_num(api.query="page_num")
    3: optional i64 page_size(api.query="page_size")   
}

struct FollowListResponse{
    1: common.BaseResponse base
    2: common.SocialDataForListResponse data
}

//粉丝列表
struct FansListRequest{
    1: string user_id(api.query="user_id")
    2: optional i64 page_num(api.query="page_num")
    3: optional i64 page_size(api.query="page_size")
}

struct FansListResponse{
    1: common.BaseResponse base
    2: common.SocialDataForListResponse data
}

//好友列表,要登录
struct FriendListRequest{
    1: optional i64 page_num
    2: optional i64 page_size
}

struct FriendListResponse{
    1: common.BaseResponse base
    2: common.SocialDataForListResponse data
}

service SocialSer{
    FollowActionResponse FollowAction(1:FollowActionRequest req)(api.post="/relation/action")
    FollowListResponse FollowList(1:FollowListRequest req)(api.get="/following/list")
    FansListResponse FansList(1:FansListRequest req)(api.get="/follower/list")
    FriendListResponse FriendList(1:FriendListRequest req)(api.get="/friends/list")
}