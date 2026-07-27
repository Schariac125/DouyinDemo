SET NAMES utf8mb4;
SET FOREIGN_KEY_CHECKS = 0;

DROP TABLE IF EXISTS `users`;
CREATE TABLE `users` (
    `id` varchar(100) COLLATE utf8mb4_general_ci NOT NULL COMMENT '用户uid',
    `username` varchar(100) COLLATE utf8mb4_general_ci NOT NULL COMMENT '用户名',
    `password` varchar(100) COLLATE utf8mb4_general_ci NOT NULL COMMENT '密码',
    `avatar_url` varchar(255) COLLATE utf8mb4_general_ci DEFAULT NULL COMMENT '用户头像url',
    `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    `deleted_at` timestamp NULL DEFAULT NULL COMMENT '删除时间 (软删除)',
    `mfa_secret` varchar(255) COLLATE utf8mb4_general_ci DEFAULT NULL COMMENT 'MFA 密钥',
    PRIMARY KEY (`id`),
    UNIQUE KEY `uniq_username` (`username`) USING BTREE COMMENT '用户名唯一索引'
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci COMMENT='用户表';

DROP TABLE IF EXISTS `images`;
CREATE TABLE `images` (
  `id` varchar(100) COLLATE utf8mb4_general_ci NOT NULL COMMENT '图片ID (UUID)',
  `user_id` varchar(100) COLLATE utf8mb4_general_ci NOT NULL COMMENT '上传用户ID',
  `url` varchar(255) COLLATE utf8mb4_general_ci NOT NULL COMMENT '图片URL地址',
  `original_filename` varchar(255) COLLATE utf8mb4_general_ci NOT NULL COMMENT '原始文件名',
  `filepath` varchar(255) COLLATE utf8mb4_general_ci NOT NULL COMMENT '文件存储路径',
  `filesize` bigint NOT NULL COMMENT '文件大小 (字节)',
  `mime_type` varchar(100) COLLATE utf8mb4_general_ci NOT NULL COMMENT '文件MIME类型',
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  `deleted_at` timestamp NULL DEFAULT NULL COMMENT '删除时间 (软删除)',
  PRIMARY KEY (`id`),
  KEY `idx_user_id` (`user_id`) USING BTREE COMMENT '上传用户ID索引'
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci COMMENT='图片表';

DROP TABLE IF EXISTS `videos`;
CREATE TABLE `videos`(
  `id` varchar(100) COLLATE utf8mb4_general_ci NOT NULL COMMENT '视频ID(UUID)',
  `user_id` varchar(100) COLLATE utf8mb4_general_ci NOT NULL COMMENT '上传用户ID',
  `video_url` varchar(255) COLLATE utf8mb4_general_ci NOT NULL COMMENT '视频本体url',
  `cover_url` varchar(255) COLLATE utf8mb4_general_ci NOT NULL COMMENT '视频封面url',
  `title` varchar(100) COLLATE utf8mb4_general_ci NOT NULL COMMENT '视频标题',
  `description` varchar(255) COLLATE utf8mb4_general_ci NOT NULL COMMENT '视频描述',
  `visit_count` INT UNSIGNED NOT NULL DEFAULT 0 COMMENT '视频浏览量',
  `like_count` INT UNSIGNED NOT NULL DEFAULT 0 COMMENT '视频点赞数',
  `comment_count` INT UNSIGNED NOT NULL DEFAULT 0 COMMENT '评论数',
    `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    `deleted_at` timestamp NULL DEFAULT NULL COMMENT '删除时间 (软删除)',
    PRIMARY KEY (`id`),
    KEY `idx_user_id` (`user_id`) USING BTREE COMMENT '作者ID索引'
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci COMMENT='视频表';

DROP TABLE IF EXISTS `comments`;
CREATE TABLE `comments` (
  `id` varchar(100) COLLATE utf8mb4_general_ci NOT NULL COMMENT '评论ID',
  `user_id` varchar(100) COLLATE utf8mb4_general_ci NOT NULL COMMENT '评论用户ID',
  `video_id` varchar(100) COLLATE utf8mb4_general_ci NOT NULL COMMENT '所属视频ID',
  `parent_id` varchar(100) COLLATE utf8mb4_general_ci DEFAULT NULL COMMENT '父评论ID',
  `like_count` INT UNSIGNED NOT NULL DEFAULT 0 COMMENT '点赞数',
  `child_count` INT UNSIGNED NOT NULL DEFAULT 0 COMMENT '子评论数',
  `content` varchar(1000) COLLATE utf8mb4_general_ci NOT NULL COMMENT '评论内容',
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  `deleted_at` timestamp NULL DEFAULT NULL COMMENT '删除时间 (软删除)',
  PRIMARY KEY (`id`),
  KEY `idx_user_id` (`user_id`) USING BTREE COMMENT '评论用户ID索引',
  KEY `idx_video_id` (`video_id`) USING BTREE COMMENT '视频ID索引',
  KEY `idx_parent_id` (`parent_id`) USING BTREE COMMENT '父评论ID索引'
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci COMMENT='评论表';

DROP TABLE IF EXISTS `likes`;
CREATE TABLE `likes` (
  `id` varchar(100) COLLATE utf8mb4_general_ci NOT NULL COMMENT '点赞记录ID',
  `user_id` varchar(100) COLLATE utf8mb4_general_ci NOT NULL COMMENT '点赞用户ID',
  `likeable_id` varchar(100) COLLATE utf8mb4_general_ci NOT NULL COMMENT '被点赞对象ID',
  `likeable_type` varchar(50) COLLATE utf8mb4_general_ci NOT NULL COMMENT '被点赞对象类型: comment/video',
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  `deleted_at` timestamp NULL DEFAULT NULL COMMENT '删除时间 (软删除)',
  PRIMARY KEY (`id`),
  KEY `idx_user_id` (`user_id`) USING BTREE COMMENT '点赞用户ID索引',
  KEY `idx_likeable` (`likeable_id`, `likeable_type`) USING BTREE COMMENT '点赞对象联合索引'
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci COMMENT='点赞表';

DROP TABLE IF EXISTS `socials`;
CREATE TABLE `socials` (
  `id` varchar(100) COLLATE utf8mb4_general_ci NOT NULL COMMENT '关注关系ID',
  `follower_id` varchar(100) COLLATE utf8mb4_general_ci NOT NULL COMMENT '关注者用户ID',
  `followed_id` varchar(100) COLLATE utf8mb4_general_ci NOT NULL COMMENT '被关注者用户ID',
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  `deleted_at` timestamp NULL DEFAULT NULL COMMENT '删除时间 (软删除)',
  PRIMARY KEY (`id`),
  KEY `idx_follower_id` (`follower_id`) USING BTREE COMMENT '关注者ID索引',
  KEY `idx_followed_id` (`followed_id`) USING BTREE COMMENT '被关注者ID索引',
  UNIQUE KEY `uniq_follow_relation` (`follower_id`, `followed_id`) USING BTREE COMMENT '唯一关注关系'
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci COMMENT='关注关系表';

SET FOREIGN_KEY_CHECKS = 1;

