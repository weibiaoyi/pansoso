-- 盘搜搜 v6 升级脚本（SEO 字段扩容：AI 生成的描述/关键词加长，避免超长被数据库截断）
-- 适用于已按 schema.sql / migrate_v5.sql 升级过的库；全新部署直接用新版 schema.sql 即可

USE pansoso;

ALTER TABLE `resource`
  MODIFY COLUMN `seo_description` varchar(500) DEFAULT '' COMMENT '为空则自动截取',
  MODIFY COLUMN `seo_keywords`    varchar(300) DEFAULT '' COMMENT '为空则自动提取';
