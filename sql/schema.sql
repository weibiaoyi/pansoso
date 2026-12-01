-- 盘搜搜建表脚本（MySQL 8.0，InnoDB，utf8mb4）
-- 全文索引说明：ngram_token_size 默认即 2，无需配置；
-- ft_min_word_len 为 MyISAM 参数对 InnoDB 无效，InnoDB 用 innodb_ft_min_token_size（默认 3）。

CREATE DATABASE IF NOT EXISTS pansoso DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
USE pansoso;

-- 资源主表：share_id/title_hash 双唯一键实现幂等去重；status（1正常/0下架/-1死链/2待审核）
CREATE TABLE IF NOT EXISTS `resource` (
  `id`          int unsigned NOT NULL AUTO_INCREMENT,
  `title`       varchar(200) NOT NULL COMMENT '资源标题',
  `share_id`    varchar(64)  DEFAULT NULL COMMENT '网盘分享唯一标识（去重主键）',
  `link_url`    varchar(255) DEFAULT '' COMMENT '网盘分享链接',
  `link_code`   varchar(32)  DEFAULT '' COMMENT '提取码',
  `source`      varchar(50)  DEFAULT '' COMMENT '来源渠道标识',
  `category_id` int unsigned NOT NULL DEFAULT 0,
  `cover`       varchar(255) DEFAULT '' COMMENT '封面图URL（可空）',
  `file_size`   varchar(20)  DEFAULT '' COMMENT '资源总大小（如 55.6MB）',
  `share_user`  varchar(50)  DEFAULT '' COMMENT '分享者昵称',
  `summary`     varchar(500) DEFAULT '' COMMENT '摘要',
  `content`     text         COMMENT '详细介绍',
  `publish_date` date        DEFAULT NULL,
  `view_count`  int unsigned DEFAULT 0,
  `status`      tinyint      DEFAULT 1 COMMENT '1正常 0下架 -1死链 2待审核',
  `submit_user_id` int unsigned DEFAULT 0 COMMENT '投稿用户ID，0为爬虫提交',
  `title_hash`  char(32)     DEFAULT NULL COMMENT '规范化标题MD5（去重备用键）',
  `seo_title`        varchar(120) DEFAULT '' COMMENT '为空则自动生成',
  `seo_description`  varchar(500) DEFAULT '' COMMENT '为空则自动截取',
  `seo_keywords`     varchar(300) DEFAULT '' COMMENT '为空则自动提取',
  `created_at`  datetime DEFAULT CURRENT_TIMESTAMP,
  `updated_at`  datetime DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_share` (`share_id`),
  UNIQUE KEY `uk_title` (`title_hash`),
  KEY `idx_cat_status_date` (`category_id`, `status`, `publish_date`),
  KEY `idx_status_date` (`status`, `publish_date`),
  FULLTEXT KEY `ft_search` (`title`, `summary`) WITH PARSER ngram
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='资源主表';

-- 分类表（一级够用）
CREATE TABLE IF NOT EXISTS `category` (
  `id`   int unsigned NOT NULL AUTO_INCREMENT,
  `name` varchar(50) NOT NULL,
  `slug` varchar(50) NOT NULL COMMENT 'URL别名（英文/拼音）',
  `sort` int DEFAULT 0,
  `seo_title`       varchar(120) DEFAULT '',
  `seo_description` varchar(250) DEFAULT '',
  `seo_keywords`    varchar(150) DEFAULT '',
  `is_home`         tinyint NOT NULL DEFAULT 1 COMMENT '1=首页推荐（展示在首页），0=仅导航与分类页',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_slug` (`slug`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='分类表';

-- 标签体系（长尾流量入口）
CREATE TABLE IF NOT EXISTS `tag` (
  `id`   int unsigned NOT NULL AUTO_INCREMENT,
  `name` varchar(50) NOT NULL COMMENT '标签名，如：万唯、53全优卷',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_name` (`name`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='标签表';

CREATE TABLE IF NOT EXISTS `resource_tag` (
  `resource_id` int unsigned NOT NULL,
  `tag_id`      int unsigned NOT NULL,
  PRIMARY KEY (`resource_id`, `tag_id`),
  KEY `idx_tag` (`tag_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='资源-标签关联';

-- 管理员（单管理员；首次启动由程序写入 bcrypt）
CREATE TABLE IF NOT EXISTS `admin_user` (
  `id`            int unsigned NOT NULL AUTO_INCREMENT,
  `username`      varchar(50) NOT NULL,
  `password_hash` varchar(255) NOT NULL,
  `created_at`    datetime DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_username` (`username`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='后台管理员';

-- 前台用户（注册/登录；收藏、反馈、投稿）
CREATE TABLE IF NOT EXISTS `user` (
  `id`            int unsigned NOT NULL AUTO_INCREMENT,
  `username`      varchar(30)  NOT NULL,
  `password_hash` varchar(255) NOT NULL,
  `status`        tinyint      DEFAULT 1 COMMENT '1正常 0禁用',
  `created_at`    datetime DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_username` (`username`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='前台用户';

-- 用户收藏
CREATE TABLE IF NOT EXISTS `favorite` (
  `user_id`     int unsigned NOT NULL,
  `resource_id` int unsigned NOT NULL,
  `created_at`  datetime DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`user_id`, `resource_id`),
  KEY `idx_resource` (`resource_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='用户收藏';

-- 问题反馈（链接失效/提取码错误等）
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

-- 屏蔽词（用户匿名众包提交 + 后台人工审核；生效后命中该词的搜索关键词直接无结果）
CREATE TABLE IF NOT EXISTS `banned_word` (
  `id`             int unsigned NOT NULL AUTO_INCREMENT,
  `word`           varchar(80)  NOT NULL COMMENT '用户原始提交',
  `normalized`     varchar(80)  NOT NULL COMMENT '规范化（去空白转小写），匹配用',
  `status`         tinyint      DEFAULT 0 COMMENT '0待审核 1生效',
  `source`         tinyint      DEFAULT 0 COMMENT '0用户提交 1后台添加',
  `submit_user_id` int unsigned DEFAULT 0 COMMENT '提交用户ID，0=未登录',
  `created_at`     datetime     DEFAULT CURRENT_TIMESTAMP,
  `reviewed_at`    datetime     DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_normalized` (`normalized`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='屏蔽词';

-- 文件清单（爬虫提交的资源内文件列表）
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

-- 提交接口调用日志
CREATE TABLE IF NOT EXISTS `ingest_log` (
  `id`         int unsigned NOT NULL AUTO_INCREMENT,
  `created_at` datetime DEFAULT CURRENT_TIMESTAMP,
  `total`      int unsigned DEFAULT 0,
  `created`    int unsigned DEFAULT 0,
  `updated`    int unsigned DEFAULT 0,
  `duplicated` int unsigned DEFAULT 0,
  `errors`     smallint unsigned DEFAULT 0,
  `error_detail` text,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='提交接口日志';

-- 字典类型（若依风格：先建字典类型，再维护字典项）
CREATE TABLE IF NOT EXISTS `dict_type` (
  `id`         int unsigned NOT NULL AUTO_INCREMENT,
  `name`       varchar(50)  NOT NULL COMMENT '字典名称，如：网盘类型',
  `type`       varchar(50)  NOT NULL COMMENT '字典类型键，如：pan_type',
  `status`     tinyint      DEFAULT 1 COMMENT '1正常 0停用',
  `remark`     varchar(200) DEFAULT '',
  `created_at` datetime DEFAULT CURRENT_TIMESTAMP,
  `updated_at` datetime DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_type` (`type`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='字典类型';

-- 字典项（网盘类型的 extra 存域名关键词，多个逗号分隔，用于详情页识别网盘徽章）
CREATE TABLE IF NOT EXISTS `dict_item` (
  `id`         int unsigned NOT NULL AUTO_INCREMENT,
  `dict_type`  varchar(50)  NOT NULL COMMENT '所属字典类型键',
  `label`      varchar(50)  NOT NULL COMMENT '显示名，如：夸克网盘',
  `value`      varchar(50)  NOT NULL COMMENT '存储值，如：quark',
  `sort`       int          DEFAULT 0,
  `status`     tinyint      DEFAULT 1 COMMENT '1正常 0停用',
  `extra`      varchar(255) DEFAULT '' COMMENT '扩展参数（网盘类型=域名关键词，逗号分隔）',
  `remark`     varchar(200) DEFAULT '',
  `created_at` datetime DEFAULT CURRENT_TIMESTAMP,
  `updated_at` datetime DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_type_value` (`dict_type`, `value`),
  KEY `idx_dict_type` (`dict_type`, `sort`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='字典项';

-- 资源访问/转存记录（type 1访问 2转存；user_id 0=匿名）
CREATE TABLE IF NOT EXISTS `resource_record` (
  `id`          bigint unsigned NOT NULL AUTO_INCREMENT,
  `resource_id` int unsigned NOT NULL,
  `user_id`     int unsigned DEFAULT 0 COMMENT '0=未登录',
  `type`        tinyint NOT NULL COMMENT '1访问 2转存',
  `ip`          varchar(45) DEFAULT '',
  `created_at`  datetime DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `idx_resource` (`resource_id`, `id`),
  KEY `idx_type_id` (`type`, `id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='资源访问/转存记录';

-- 大模型配置（单行表固定 id=1；硅基流动 OpenAI 兼容接口，用于 SEO 生成与分类建议）
CREATE TABLE IF NOT EXISTS `llm_config` (
  `id`           int unsigned NOT NULL DEFAULT 1,
  `api_base`     varchar(255) NOT NULL DEFAULT 'https://api.siliconflow.cn/v1' COMMENT 'OpenAI 兼容 API 地址',
  `api_key`      varchar(255) NOT NULL DEFAULT '' COMMENT 'API Key',
  `model`        varchar(100) NOT NULL DEFAULT 'Qwen/Qwen2.5-7B-Instruct' COMMENT '模型名，如 Qwen/Qwen2.5-72B-Instruct',
  `temperature`  float        NOT NULL DEFAULT 0.3 COMMENT '采样温度 0-2',
  `timeout_sec`  int          NOT NULL DEFAULT 60 COMMENT '单次请求超时（秒）',
  `max_tokens`   int          NOT NULL DEFAULT 1024 COMMENT '单次生成最大 token',
  `status`       tinyint      NOT NULL DEFAULT 0 COMMENT '1启用 0停用（停用后编辑页 AI 生成不可用）',
  `updated_at`   datetime DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='大模型配置（硅基流动）';

-- ---- 种子数据（演示用，爬虫接入后可清理）----

INSERT INTO `category` (`name`, `slug`, `sort`) VALUES
  ('小学', 'xiaoxue', 1),
  ('初中', 'chuzhong', 2),
  ('高中', 'gaozhong', 3),
  ('英语', 'yingyu', 4),
  ('数学', 'shuxue', 5),
  ('考研', 'kaoyan', 6);

INSERT INTO `tag` (`name`) VALUES ('万唯'), ('中考'), ('53全优卷'), ('人教版'), ('真题'), ('高考');

INSERT INTO `resource` (`title`, `share_id`, `link_url`, `link_code`, `source`, `category_id`, `file_size`, `share_user`, `summary`, `content`, `publish_date`, `view_count`, `status`) VALUES
  ('2027版初中万唯情境题与中考新考法汇总', 'demo-1', 'https://pan.quark.cn/s/demo0001', '6h2q', 'seed', 2, '55.6MB', '橘子*', '2027版初中万唯情境题与中考新考法，7-9年级全科目，高清PDF可打印。', '万唯情境题与中考新考法全套资源，包含 7-9 年级全科目，高清 PDF 可直接打印。', CURDATE(), 128, 1),
  ('2027版初中《卷霸同步测试卷》9年级全册（道法）', 'demo-2', 'https://pan.quark.cn/s/demo0002', '', 'seed', 2, '', '', '2027版初中卷霸同步测试卷，道法9年级全册，含答案解析。', '卷霸同步测试卷道法全册，同步练习加单元测试，附答案详解。', CURDATE(), 96, 1),
  ('25春1-6下册语文《53全优卷》清晰版', 'demo-3', 'https://pan.quark.cn/s/demo0003', '3f8k', 'seed', 1, '120MB', '资料君', '25春1-6年级下册语文53全优卷，清晰扫描版。', '53全优卷语文1-6年级下册，高清扫描，含答案。', CURDATE(), 210, 1),
  ('26秋《亮点激活提优天天练》3-6年级英语（同步听力）', 'demo-4', 'https://pan.quark.cn/s/demo0004', '', 'seed', 1, '', '', '26秋亮点激活提优天天练英语3-6年级，冀教版同步听力。', '亮点激活提优天天练英语，含同步听力音频与答案。', CURDATE(), 75, 1),
  ('2026版高中《教材划重点》必修上册（语文人教版）', 'demo-5', 'https://pan.quark.cn/s/demo0005', 'ax31', 'seed', 3, '', '', '2026版高中教材划重点必修上册语文人教版，含课时精讲。', '教材划重点语文必修上册，考点精讲与例题精析。', CURDATE(), 88, 1),
  ('高考专题复习全科资料库', 'demo-6', 'https://pan.quark.cn/s/demo0006', '', 'seed', 3, '', '', '高考专题复习全科资料库，二轮三轮全覆盖。', '高考二轮专题复习资料，全科汇总，持续更新。', CURDATE(), 156, 1),
  ('英语全套单词视频 - 2026考研核心', 'demo-7', 'https://pan.quark.cn/s/demo0007', '9pm2', 'seed', 6, '2.3GB', '考研帮', '2026考研核心单词视频全集，配套讲义。', '考研核心词汇精讲视频，按高频词分类，附讲义。', CURDATE(), 132, 1),
  ('2026考研专业课全程班（线性代数）', 'demo-8', 'https://pan.quark.cn/s/demo0008', '', 'seed', 6, '', '', '考研数学线性代数全程班，基础到强化。', '线性代数基础班加强化班全程视频与讲义。', CURDATE(), 64, 1),
  ('小学数学每日一练（口算竖式）', 'demo-9', 'https://pan.quark.cn/s/demo0009', '', 'seed', 5, '', '', '小学数学每日一练，口算竖式计算题合集。', '1-6年级口算每日一练，可打印，含答案。', CURDATE(), 47, 1),
  ('2027高质量资料合集（英语听说读写）', 'demo-10', 'https://pan.quark.cn/s/demo0010', '4x7n', 'seed', 4, '', '', '2027高质量英语资料合集，听说读写全覆盖。', '英语听说读写训练资料合集，含音频与解析。', CURDATE(), 58, 1);

INSERT INTO `resource_file` (`resource_id`, `name`, `is_dir`, `size`, `sort`)
SELECT r.id, f.name, f.is_dir, f.size, f.sort FROM `resource` r
JOIN (SELECT 'demo-1' sid, '易蓓-睡前默写-初中物理.pdf' name, 0 is_dir, '12.4MB' size, 0 sort
      UNION ALL SELECT 'demo-1', '（文件夹）情境题与中考新考法合集/', 1, '55.6MB', 1
      UNION ALL SELECT 'demo-3', '25春语文53全优卷1-6下册.pdf', 0, '120MB', 0
      UNION ALL SELECT 'demo-7', '2026考研核心单词视频/', 1, '2.3GB', 0) f ON f.sid = r.share_id;

INSERT INTO `resource_tag` (`resource_id`, `tag_id`)
SELECT r.id, t.id FROM `resource` r JOIN `tag` t
WHERE (r.share_id = 'demo-1' AND t.name IN ('万唯', '中考'))
   OR (r.share_id = 'demo-2' AND t.name IN ('中考'))
   OR (r.share_id = 'demo-3' AND t.name IN ('53全优卷', '人教版'))
   OR (r.share_id = 'demo-5' AND t.name IN ('人教版', '高考'))
   OR (r.share_id = 'demo-6' AND t.name IN ('高考', '真题'))
   OR (r.share_id = 'demo-9' AND t.name IN ('人教版'));

-- 字典种子：网盘类型（详情页徽章按 extra 域名关键词匹配）
INSERT INTO `dict_type` (`name`, `type`, `remark`) VALUES ('网盘类型', 'pan_type', '资源所属网盘平台，扩展参数存链接域名关键词');

INSERT INTO `dict_item` (`dict_type`, `label`, `value`, `sort`, `extra`) VALUES
  ('pan_type', '夸克网盘', 'quark',   1, 'pan.quark.cn'),
  ('pan_type', '百度网盘', 'baidu',   2, 'pan.baidu.com'),
  ('pan_type', '迅雷网盘', 'xunlei',  3, 'pan.xunlei.com'),
  ('pan_type', 'UC网盘',   'uc',      4, 'drive.uc.cn'),
  ('pan_type', '移动网盘', 'mobile',  5, 'caiyun.139.com,yun.139.com'),
  ('pan_type', '天翼网盘', 'tianyi',  6, 'cloud.189.cn'),
  ('pan_type', '阿里网盘', 'ali',     7, 'aliyundrive.com,alipan.com'),
  ('pan_type', '115网盘',  'pan115',  8, '115.com'),
  ('pan_type', '123网盘',  'pan123',  9, '123pan.com,123684.com');
