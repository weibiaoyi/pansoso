-- 盘搜搜 v4 升级脚本（字典管理 + 用户管理配套 + 访问/转存记录）
-- 适用于已按 schema.sql（v3）初始化过的库；全新部署直接用新版 schema.sql 即可

USE pansoso;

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

-- 字典种子：网盘类型（详情页徽章按 extra 域名关键词匹配）
INSERT INTO `dict_type` (`name`, `type`, `remark`)
SELECT '网盘类型', 'pan_type', '资源所属网盘平台，扩展参数存链接域名关键词'
WHERE NOT EXISTS (SELECT 1 FROM `dict_type` WHERE `type` = 'pan_type');

INSERT INTO `dict_item` (`dict_type`, `label`, `value`, `sort`, `extra`)
SELECT * FROM (
  SELECT 'pan_type' dt, '夸克网盘' label, 'quark'  value, 1 sort, 'pan.quark.cn' extra
  UNION ALL SELECT 'pan_type', '百度网盘', 'baidu',  2, 'pan.baidu.com'
  UNION ALL SELECT 'pan_type', '迅雷网盘', 'xunlei', 3, 'pan.xunlei.com'
  UNION ALL SELECT 'pan_type', 'UC网盘',   'uc',     4, 'drive.uc.cn'
  UNION ALL SELECT 'pan_type', '移动网盘', 'mobile', 5, 'caiyun.139.com,yun.139.com'
  UNION ALL SELECT 'pan_type', '天翼网盘', 'tianyi', 6, 'cloud.189.cn'
  UNION ALL SELECT 'pan_type', '阿里网盘', 'ali',    7, 'aliyundrive.com,alipan.com'
  UNION ALL SELECT 'pan_type', '115网盘',  'pan115', 8, '115.com'
  UNION ALL SELECT 'pan_type', '123网盘',  'pan123', 9, '123pan.com,123684.com'
) seed
WHERE NOT EXISTS (
  SELECT 1 FROM `dict_item` WHERE `dict_type` = seed.dt AND `value` = seed.value
);
