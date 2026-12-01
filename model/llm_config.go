package model

import (
	"database/sql"
	"time"
)

// LLMConfig 大模型配置（单行表固定 id=1；硅基流动 OpenAI 兼容接口）
type LLMConfig struct {
	ID          int
	APIBase     string
	APIKey      string
	Model       string
	Temperature float64
	TimeoutSec  int
	MaxTokens   int
	Status      int // 1启用 0停用
	UpdatedAt   time.Time
}

// GetLLMConfig 取大模型配置；尚未配置时返回 nil, nil
func GetLLMConfig() (*LLMConfig, error) {
	var c LLMConfig
	err := DB.QueryRow(`SELECT id, api_base, api_key, model, temperature, timeout_sec, max_tokens, status, updated_at
		FROM llm_config WHERE id = 1`).
		Scan(&c.ID, &c.APIBase, &c.APIKey, &c.Model, &c.Temperature, &c.TimeoutSec, &c.MaxTokens, &c.Status, &c.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &c, nil
}

// SaveLLMConfig 保存大模型配置（单行 upsert）
func SaveLLMConfig(c *LLMConfig) error {
	_, err := DB.Exec(`INSERT INTO llm_config (id, api_base, api_key, model, temperature, timeout_sec, max_tokens, status)
		VALUES (1, ?, ?, ?, ?, ?, ?, ?)
		ON DUPLICATE KEY UPDATE api_base=VALUES(api_base), api_key=VALUES(api_key), model=VALUES(model),
		temperature=VALUES(temperature), timeout_sec=VALUES(timeout_sec), max_tokens=VALUES(max_tokens), status=VALUES(status)`,
		c.APIBase, c.APIKey, c.Model, c.Temperature, c.TimeoutSec, c.MaxTokens, c.Status)
	return err
}
