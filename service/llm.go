package service

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"

	"pansoso/model"
)

// ---- 大模型调用（硅基流动 OpenAI 兼容 chat/completions）----

// errJSONModeUnsupported 模型不支持 response_format 时的内部哨兵错误（去参重试用）
var errJSONModeUnsupported = errors.New("response_format unsupported")

type llmMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type llmChatRequest struct {
	Model          string       `json:"model"`
	Messages       []llmMessage `json:"messages"`
	Temperature    float64      `json:"temperature"`
	MaxTokens      int          `json:"max_tokens"`
	ResponseFormat *struct {
		Type string `json:"type"`
	} `json:"response_format,omitempty"`
}

type llmChatResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error"`
}

// llmChat 调 chat/completions 返回首条回复文本；jsonMode=true 时带 response_format（模型不支持自动去参重试一次）
func llmChat(cfg *model.LLMConfig, sysPrompt, userPrompt string, maxTokens int, jsonMode bool) (string, error) {
	call := func(jsonMode bool) (string, error) {
		req := llmChatRequest{
			Model:       cfg.Model,
			Messages:    []llmMessage{{Role: "system", Content: sysPrompt}, {Role: "user", Content: userPrompt}},
			Temperature: cfg.Temperature,
			MaxTokens:   maxTokens,
		}
		if jsonMode {
			req.ResponseFormat = &struct {
				Type string `json:"type"`
			}{Type: "json_object"}
		}
		body, _ := json.Marshal(req)
		httpReq, err := http.NewRequest(http.MethodPost, strings.TrimRight(cfg.APIBase, "/")+"/chat/completions", bytes.NewReader(body))
		if err != nil {
			return "", err
		}
		httpReq.Header.Set("Content-Type", "application/json")
		httpReq.Header.Set("Authorization", "Bearer "+cfg.APIKey)
		client := &http.Client{Timeout: time.Duration(cfg.TimeoutSec) * time.Second}
		resp, err := client.Do(httpReq)
		if err != nil {
			return "", fmt.Errorf("请求大模型失败：%v", err)
		}
		defer resp.Body.Close()
		data, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
		if err != nil {
			return "", fmt.Errorf("读取响应失败：%v", err)
		}
		var out llmChatResponse
		_ = json.Unmarshal(data, &out)
		if out.Error != nil && out.Error.Message != "" {
			if jsonMode && strings.Contains(out.Error.Message, "response_format") {
				return "", errJSONModeUnsupported
			}
			return "", fmt.Errorf("接口返回错误：%s", out.Error.Message)
		}
		if resp.StatusCode != http.StatusOK {
			if jsonMode && strings.Contains(string(data), "response_format") {
				return "", errJSONModeUnsupported
			}
			return "", fmt.Errorf("接口返回 HTTP %d", resp.StatusCode)
		}
		if len(out.Choices) == 0 {
			return "", errors.New("接口未返回生成内容")
		}
		return out.Choices[0].Message.Content, nil
	}

	content, err := call(jsonMode)
	if errors.Is(err, errJSONModeUnsupported) {
		return call(false)
	}
	return content, err
}

// TestLLM 测试连接：用给定参数发一次最小请求验证可用性
func TestLLM(base, key, mdl string) error {
	cfg := &model.LLMConfig{APIBase: base, APIKey: key, Model: mdl, Temperature: 0.1, TimeoutSec: 30}
	_, err := llmChat(cfg, "你是连通性测试助手。", "请直接回复：OK", 32, false)
	return err
}

// ---- 资源 SEO 生成与分类建议 ----

// AISeoResult AI 生成结果（编辑页回填表单预览，人工确认后随表单保存）
type AISeoResult struct {
	SeoTitle       string   `json:"seo_title"`
	SeoDescription string   `json:"seo_description"`
	SeoKeywords    string   `json:"seo_keywords"`
	Summary        string   `json:"summary"`
	CategoryID     int      `json:"category_id"`
	Tags           []string `json:"tags"`
}

// GenerateAISEO 按资源当前编辑内容（标题/摘要/介绍/文件清单）生成 SEO 与分类建议
// llmReady 校验大模型配置可用并加载分类清单（单条生成与批量任务共用入口）
func llmReady() (*model.LLMConfig, []model.Category, error) {
	cfg, err := model.GetLLMConfig()
	if err != nil || cfg == nil {
		return nil, nil, errors.New("尚未配置大模型，请先在后台「大模型配置」中设置")
	}
	if cfg.Status != 1 {
		return nil, nil, errors.New("大模型已停用，请先在后台「大模型配置」中启用")
	}
	if cfg.APIKey == "" {
		return nil, nil, errors.New("API Key 未配置，请先在后台「大模型配置」中填写")
	}
	cats, err := model.AllCategories()
	if err != nil {
		return nil, nil, fmt.Errorf("加载分类失败：%v", err)
	}
	return cfg, cats, nil
}

// GenerateAISEO 按资源当前编辑内容（标题/摘要/介绍/文件清单）生成 SEO 与分类建议
func GenerateAISEO(title, summary, content string, fileNames []string) (*AISeoResult, error) {
	cfg, cats, err := llmReady()
	if err != nil {
		return nil, err
	}
	return generateAISEO(cfg, cats, title, summary, content, fileNames)
}

// generateAISEO 生成内核（批量任务复用，避免逐条重复读配置与分类）
func generateAISEO(cfg *model.LLMConfig, cats []model.Category, title, summary, content string, fileNames []string) (*AISeoResult, error) {
	var sb strings.Builder
	sb.WriteString("请为以下网盘分享资源生成 SEO 元数据。\n\n")
	sb.WriteString("资源标题：" + title + "\n")
	if summary != "" {
		sb.WriteString("资源摘要：" + summary + "\n")
	}
	if content != "" {
		c := content
		if r := []rune(c); len(r) > 2000 {
			c = string(r[:2000])
		}
		sb.WriteString("资源介绍：" + c + "\n")
	}
	if len(fileNames) > 0 {
		sb.WriteString("文件清单：\n")
		for _, f := range fileNames {
			sb.WriteString("- " + f + "\n")
		}
	}
	if len(cats) > 0 {
		pairs := make([]string, 0, len(cats))
		for _, c := range cats {
			pairs = append(pairs, fmt.Sprintf("%d=%s", c.ID, c.Name))
		}
		sb.WriteString("\n可选分类（category_id 只能从以下列表选择，无法判断时填 0）：" + strings.Join(pairs, ", ") + "\n")
	}
	sb.WriteString(`
严格按以下 JSON 格式输出，不要输出 JSON 以外的任何内容：
{"seo_title": "", "seo_description": "", "seo_keywords": "", "summary": "", "category_id": 0, "tags": []}

要求：
- seo_title：40 字以内，资源核心关键词尽量前置，可补充年份/版本/集数/格式等限定词，不含站点名
- seo_description：150-200 字的完整自然段落，依次覆盖：资源内容与规模、核心亮点、适用人群、获取方式；核心关键词出现 2-3 次，结尾加一句行动引导（如「立即查看并保存到自己的网盘」），严禁空话套话
- seo_keywords：8-12 个关键词，核心词与长尾词搭配（如资源名+格式、资源名+人群），英文逗号分隔
- summary：150 字以内的资源简介，概括内容构成与价值
- tags：4-8 个内容标签，每个不超过 10 字`)

	sysPrompt := "你是网盘资源搜索引擎的 SEO 专家，擅长为网盘分享资源生成搜索优化的元数据。只输出 JSON，不输出任何其他文字。"
	// 生成内容加长后需保证 token 上限充足：低于 2048 时按 2048 调用，避免 JSON 被截断
	maxTok := cfg.MaxTokens
	if maxTok < 2048 {
		maxTok = 2048
	}
	raw, err := llmChat(cfg, sysPrompt, sb.String(), maxTok, true)
	if err != nil {
		return nil, err
	}

	m, err := parseAIJSON(raw)
	if err != nil {
		return nil, err
	}
	res := &AISeoResult{
		SeoTitle:       cutRunes(getStr(m, "seo_title"), 120),
		SeoDescription: cutRunes(getStr(m, "seo_description"), 500),
		SeoKeywords:    cutRunes(getStr(m, "seo_keywords"), 300),
		Summary:        cutRunes(getStr(m, "summary"), 800),
	}
	if id := getInt(m, "category_id"); id > 0 {
		for _, c := range cats {
			if c.ID == id {
				res.CategoryID = id
				break
			}
		}
	}
	if tags, ok := m["tags"].([]any); ok {
		for i, t := range tags {
			if i >= 10 {
				break
			}
			if s, ok := t.(string); ok {
				s = strings.TrimSpace(s)
				if s != "" {
					res.Tags = append(res.Tags, cutRunes(s, 50))
				}
			}
		}
	}
	return res, nil
}

// parseAIJSON 模型输出容错解析：剥 markdown 围栏、截取首尾大括号后反序列化
var jsonFenceRe = regexp.MustCompile("(?s)```(?:json)?\\s*(.*?)```")

func parseAIJSON(s string) (map[string]any, error) {
	s = strings.TrimSpace(s)
	if m := jsonFenceRe.FindStringSubmatch(s); m != nil {
		s = strings.TrimSpace(m[1])
	}
	if i := strings.IndexByte(s, '{'); i >= 0 {
		if j := strings.LastIndexByte(s, '}'); j > i {
			s = s[i : j+1]
		}
	}
	var out map[string]any
	if err := json.Unmarshal([]byte(s), &out); err != nil {
		return nil, errors.New("模型输出不是合法 JSON，请重试或更换支持 JSON 输出的模型")
	}
	return out, nil
}

func getStr(m map[string]any, key string) string {
	if v, ok := m[key].(string); ok {
		return strings.TrimSpace(v)
	}
	return ""
}

func getInt(m map[string]any, key string) int {
	switch v := m[key].(type) {
	case float64:
		return int(v)
	case string:
		var n int
		_, _ = fmt.Sscanf(v, "%d", &n)
		return n
	}
	return 0
}

func cutRunes(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n])
}
