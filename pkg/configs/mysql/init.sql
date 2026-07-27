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
    `id` varchar(100) COLLATE utf8mb4_general_ci NOT NULL COMMENT `视频ID(UUID)`
    `user_id` varchar(100) COLLATE utf8mb4_general_ci NOT NULL COMMENT `上传用户ID`
    `video_url` varchar(255) COLLATE utf8mb4_general_ci NOT NULL COMMENT `视频本体url`
    `cover_url` varchar(255) COLLATE utf8mb4_general_ci NOT NULL COMMENT `视频封面url`
    `title` varchar(100) COLLATE utf8mb4_general_ci NOT NULL COMMENT `视频标题`
    `description` varchar(100) COLLATE utf8mb4_general_ci NOT NULL COMMENT `视频描述`
    `visit_count` INT unsigned NOT NULL DEFAULT `0` COMMENT `视频浏览量`
    `like_count` INT unsigned NOT NULL DEFAULT `0` COMMENT `视频点赞数`
    `comment_count` INT unsigned NOT NULL DEFAULT `0` COMMENT `评论数`
    `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    `deleted_at` timestamp NULL DEFAULT NULL COMMENT '删除时间 (软删除)',
    PRIMARY KEY (`id`),
    KEY `idx_user_id` (`user_id`) USING BTREE COMMENT '作者ID索引'
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci COMMENT='视频表';
