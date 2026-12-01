-- 盘搜搜 v7 升级脚本（屏蔽词后台管理：新增来源标记，后台新增的词免审核直接生效）
-- 适用于已按 schema.sql / migrate_v6.sql 升级过的库；全新部署直接用新版 schema.sql 即可

USE pansoso;

ALTER TABLE `banned_word`
  ADD COLUMN `source` tinyint DEFAULT 0 COMMENT '0用户提交 1后台添加' AFTER `status`;
