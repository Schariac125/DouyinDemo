include "common.thrift"

namespace go video
//视频流
struct VideoFeedRequest{
    1: optional string latest_time(api.query="latest_time")
}

struct VideoFeedResponse{
    1: common.BaseResponse base
    2: common.VideoDataForListResponse data
}
//视频投稿
struct VideoPublishRequest{
    // 1: optional file data(api.form="data")
    2: string title(api.form="title")
    3: string description(api.form="description")
}

struct VideoPublishResponse{
    1: common.BaseResponse base
}
//发布列表
struct VideoListRequest{
    1: string user_id(api.form="user_id")
    2: i64 page_num(api.form="page_num")
    3: i64 page_size(api.form="page_size")
}

struct VideoListResponse{
    1: common.BaseResponse base
    2: common.VideoDataForListResponse data
}
//热门排行榜
struct VideoPopularRequest{
    1: optional i64 page_size(api.query="page_size")
    2: optional i64 page_num(api.query="page_num")
}

struct VideoPopularResponse{
    1: common.BaseResponse base
    2: common.VideoDataForPopularResponse data
}
//搜索视频
struct VideoSearchRequest{
    1: string keywords(api.form="keywords")
    2: i64 page_size(api.form="page_size")
    3: i64 page_num(api.form="page_num")
    4: optional i64 from_date(api.form="from_date")
    5: optional i64 to_date(api.form="to_date")
    6: optional string username(api.form="username")
}

struct VideoSearchResponse{
    1: common.BaseResponse base
    2: common.VideoDataForListResponse data
}

//服务接口定义
service VideoSer{
    VideoFeedResponse VideoFeed(1:VideoFeedRequest req)(api.get="/video/feed")
    VideoPublishResponse VideoPublish(1:VideoPublishRequest req)(api.post="video/publish")
    VideoListResponse VideoList(1:VideoListRequest req)(api.get="/video/list")
    VideoPopularResponse VideoPopular(1:VideoPopularRequest req)(api.get="/video/popular")
    VideoSearchResponse VideoSearch(1:VideoSearchRequest req)(api.post="/video/search")
}
