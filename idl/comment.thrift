include "common.thrift"

namespace go comment

//评论
struct CommentPublishRequest{
    1: optional string video_id(api.form="video_id")
    2: optional string comment_id(api.form="comment_id")
    3: string content(api.form="content")
}

struct CommentPublishResponse{
    1: common.BaseResponse base
}

//获取评论列表
struct CommentListRequest{
    1: optional string video_id(api.query="video_id")
    2: optional string comment_id(api.query="comment_id")
    3: optional i64 page_size(api.query="page_size")
    4: optional i64 page_num(api.query="page_num")
}

struct CommentListResponse{
    1: common.BaseResponse base
    2: common.CommentDataForListResponse data
}

//删除评论
struct CommentDeleteRequest{
    1: optional string video_id(api.form="video_id")
    2: optional string comment_id(api.form="comment_id")
}

struct CommentDeleteResponse{
    1: common.BaseResponse base
}

//服务接口定义

service CommentSer{
    CommentPublishResponse CommentPublish(1:CommentPublishRequest req)(api.post="/comment/publish")
    CommentListResponse CommentList(1:CommentListRequest req)(api.get="/comment/list")
    CommentDeleteResponse CommentDelete(1:CommentDeleteRequest req)(api.delete="/comment/delete")
}