-- 盘搜搜 v2 升级脚本（用户系统 + 文件清单 + 投稿反馈）
-- 适用于已按 schema.sql 初始化过的库；全新部署直接用新版 schema.sql 即可

USE pansoso;

-- 资源表扩展：资源大小 / 分享者 / 投稿用户（0=爬虫提交）
ALTER TABLE `resource`
  ADD COLUMN `file_size`       varchar(20)  DEFAULT ''  COMMENT '资源总大小（如 55.6MB）' AFTER `cover`,
  ADD COLUMN `share_user`      varchar(50)  DEFAULT ''  COMMENT '分享者昵称' AFTER `file_size`,
  ADD COLUMN `submit_user_id`  int unsigned DEFAULT 0   COMMENT '投稿用户ID，0为爬虫提交' AFTER `status`;

-- status 含义扩展：1正常 0下架/驳回 -1死链 2待审核（用户投稿默认）
-- （MySQL 无法修改列注释以外的东西，语义在代码层约定）

-- 前台用户表
CREATE TABLE IF NOT EXISTS `user` (
  `id`            int unsigned NOT NULL AUTO_INCREMENT,
  `username`      varchar(30)  NOT NULL,
  `password_hash` varchar(255) NOT NULL,
  `status`        tinyint      DEFAULT 1 COMMENT '1正常 0禁用',
  `created_at`    datetime     DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_username` (`username`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='前台用户';

-- 收藏
CREATE TABLE IF NOT EXISTS `favorite` (
  `user_id`     int unsigned NOT NULL,
  `resource_id` int unsigned NOT NULL,
  `created_at`  datetime DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`user_id`, `resource_id`),
  KEY `idx_resource` (`resource_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='用户收藏';

-- 问题反馈
CREATE TABLE IF NOT EXISTS `feedback` (
  `id`          int unsigned NOT NULL AUTO_INCREMENT,
  `user_id`     int unsigned NOT NULL,
  `resource_id` int unsigned NOT NULL,
  `type`        tinyint      NOT NULL COMMENT '1链接失效 2提取码错误 3其他',
  `note`        varchar(500) DEFAULT '',
  `status`      tinyint      DEFAULT 0 COMMENT '0待处理 1已处理',
  `created_at`  datetime DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `idx_status` (`status`, `id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='问题反馈';

-- 文件清单
CREATE TABLE IF NOT EXISTS `resource_file` (
  `id`          int unsigned NOT NULL AUTO_INCREMENT,
  `resource_id` int unsigned NOT NULL,
  `name`        varchar(255) NOT NULL COMMENT '文件/文件夹名',
  `is_dir`      tinyint      DEFAULT 0 COMMENT '1文件夹 0文件',
  `size`        varchar(20)  DEFAULT '' COMMENT '单项大小',
  `sort`        int          DEFAULT 0,
  PRIMARY KEY (`id`),
  KEY `idx_resource` (`resource_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='资源文件清单';

-- 演示数据补充（文件大小/分享者/文件清单，便于前端联调）
UPDATE `resource` SET `file_size` = '55.6MB', `share_user` = '橘子*' WHERE `share_id` = 'demo-1';
UPDATE `resource` SET `file_size` = '120MB',  `share_user` = '资料君' WHERE `share_id` = 'demo-3';
UPDATE `resource` SET `file_size` = '2.3GB',  `share_user` = '考研帮' WHERE `share_id` = 'demo-7';

INSERT INTO `resource_file` (`resource_id`, `name`, `is_dir`, `size`, `sort`)
SELECT r.id, f.name, f.is_dir, f.size, f.sort FROM `resource` r
JOIN (SELECT 'demo-1' sid, '易蓓-睡前默写-初中物理.pdf' name, 0 is_dir, '12.4MB' size, 0 sort
      UNION ALL SELECT 'demo-1', '（文件夹）情境题与中考新考法合集/', 1, '55.6MB', 1
      UNION ALL SELECT 'demo-3', '25春语文53全优卷1-6下册.pdf', 0, '120MB', 0
      UNION ALL SELECT 'demo-7', '2026考研核心单词视频/', 1, '2.3GB', 0) f ON f.sid = r.share_id;
