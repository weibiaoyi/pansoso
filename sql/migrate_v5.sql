-- 盘搜搜 v5 升级脚本（大模型配置：硅基流动 OpenAI 兼容接口，用于资源 SEO 生成与分类建议）
-- 适用于已按 schema.sql 初始化过的库；全新部署直接用新版 schema.sql 即可

USE pansoso;

-- 大模型配置（单行表，固定 id=1；api_key 敏感，后台仅脱敏回显）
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
