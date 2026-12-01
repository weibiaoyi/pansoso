-- 盘搜搜 v3 升级脚本（屏蔽词：匿名提交 + 滑块验证码 + 后台审核）
-- 适用于已按 schema.sql（v2）初始化过的库；全新部署直接用新版 schema.sql 即可

USE pansoso;

-- 屏蔽词：用户匿名众包提交 + 后台人工审核；生效后命中该词的搜索关键词直接无结果
-- 驳回 = 物理删除（唯一键 uk_normalized 决定：软删除会让被驳回的词永久无法重新提交）
CREATE TABLE IF NOT EXISTS `banned_word` (
  `id`             int unsigned NOT NULL AUTO_INCREMENT,
  `word`           varchar(80)  NOT NULL COMMENT '用户原始提交',
  `normalized`     varchar(80)  NOT NULL COMMENT '规范化（去空白转小写），匹配用',
  `status`         tinyint      DEFAULT 0 COMMENT '0待审核 1生效',
  `submit_user_id` int unsigned DEFAULT 0 COMMENT '提交用户ID，0=未登录',
  `created_at`     datetime     DEFAULT CURRENT_TIMESTAMP,
  `reviewed_at`    datetime     DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_normalized` (`normalized`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='屏蔽词';
