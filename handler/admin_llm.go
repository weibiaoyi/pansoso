package handler

import (
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"pansoso/model"
	"pansoso/service"
)

// maskKey API Key 脱敏展示：保留前 6 后 4，过短则全遮
func maskKey(k string) string {
	if k == "" {
		return ""
	}
	r := []rune(k)
	if len(r) <= 12 {
		return strings.Repeat("*", len(r))
	}
	return string(r[:6]) + "****" + string(r[len(r)-4:])
}

// AdminLLMData 大模型配置页数据
type AdminLLMData struct {
	AdminBase
	Cfg       *model.LLMConfig // 已保存配置（nil=未配置）
	KeyMasked string           // 脱敏后的 API Key
}

// AdminLLM 大模型配置页
func (a *App) AdminLLM(c *gin.Context) {
	cfg, err := model.GetLLMConfig()
	if err != nil {
		c.String(http.StatusInternalServerError, "加载配置失败")
		return
	}
	data := AdminLLMData{AdminBase: a.adminBase("llm"), Cfg: cfg}
	if cfg != nil {
		data.KeyMasked = maskKey(cfg.APIKey)
	}
	if c.Query("ok") == "1" {
		data.Msg = "保存成功"
	}
	if m := c.Query("err"); m != "" {
		data.Err = m
	}
	a.r.RenderAdmin(c, http.StatusOK, "admin_llm", data)
}

// AdminLLMSave 保存配置；API Key 留空 = 保留已保存值
func (a *App) AdminLLMSave(c *gin.Context) {
	back := func(msg string) {
		c.Redirect(http.StatusFound, "/admin/llm?err="+url.QueryEscape(msg))
	}
	base := strings.TrimSpace(c.PostForm("api_base"))
	if base == "" {
		base = "https://api.siliconflow.cn/v1"
	}
	if !strings.HasPrefix(base, "http://") && !strings.HasPrefix(base, "https://") {
		back("API 地址必须以 http:// 或 https:// 开头")
		return
	}
	apiKey := strings.TrimSpace(c.PostForm("api_key"))
	modelName := strings.TrimSpace(c.PostForm("model"))
	if modelName == "" {
		back("模型名不能为空")
		return
	}
	temperature, _ := strconv.ParseFloat(c.PostForm("temperature"), 64)
	if temperature < 0 || temperature > 2 {
		temperature = 0.3
	}
	timeout, _ := strconv.Atoi(c.PostForm("timeout_sec"))
	if timeout < 5 || timeout > 300 {
		timeout = 60
	}
	maxTokens, _ := strconv.Atoi(c.PostForm("max_tokens"))
	if maxTokens < 128 || maxTokens > 8192 {
		maxTokens = 1024
	}
	status := 0
	if c.PostForm("status") == "1" {
		status = 1
	}
	if apiKey == "" {
		if old, _ := model.GetLLMConfig(); old != nil {
			apiKey = old.APIKey // 留空保留原值
		} else if status == 1 {
			back("启用前必须填写 API Key")
			return
		}
	}
	cfg := &model.LLMConfig{ID: 1, APIBase: base, APIKey: apiKey, Model: modelName,
		Temperature: temperature, TimeoutSec: timeout, MaxTokens: maxTokens, Status: status}
	if err := model.SaveLLMConfig(cfg); err != nil {
		back("保存失败，请稍后再试")
		return
	}
	c.Redirect(http.StatusFound, "/admin/llm?ok=1")
}

// AdminLLMTest 测试连接（AJAX）：用表单当前值发起真实调用；API Key 留空时用已保存值
func (a *App) AdminLLMTest(c *gin.Context) {
	base := strings.TrimSpace(c.PostForm("api_base"))
	key := strings.TrimSpace(c.PostForm("api_key"))
	modelName := strings.TrimSpace(c.PostForm("model"))
	if key == "" {
		if cfg, _ := model.GetLLMConfig(); cfg != nil {
			key = cfg.APIKey
		}
	}
	if base == "" || key == "" || modelName == "" {
		c.JSON(http.StatusBadRequest, gin.H{"ok": false, "msg": "请先填写 API 地址、API Key 与模型名"})
		return
	}
	if err := service.TestLLM(base, key, modelName); err != nil {
		c.JSON(http.StatusOK, gin.H{"ok": false, "msg": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true, "msg": "连接成功，模型 " + modelName + " 可用"})
}

// AdminResourceAISEO 资源编辑页「AI 生成」（AJAX）：用表单当前内容生成 SEO 与分类建议，
// 结果回填表单预览，人工确认后随表单一起保存，不直接落库
func (a *App) AdminResourceAISEO(c *gin.Context) {
	title := strings.TrimSpace(c.PostForm("title"))
	if title == "" {
		c.JSON(http.StatusBadRequest, gin.H{"ok": false, "msg": "请先填写资源标题"})
		return
	}
	// 编辑已有资源时附文件清单辅助分类判断（取前 30 条）
	var fileNames []string
	if id, err := strconv.Atoi(c.PostForm("id")); err == nil && id > 0 {
		if files, err := model.FilesByResource(id); err == nil {
			for i, f := range files {
				if i >= 30 {
					break
				}
				fileNames = append(fileNames, f.Name)
			}
		}
	}
	res, err := service.GenerateAISEO(title, strings.TrimSpace(c.PostForm("summary")),
		strings.TrimSpace(c.PostForm("content")), fileNames)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"ok": false, "msg": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true, "data": res})
}

// ---- 第二期：批量生成（异步任务 + 进度轮询）----

// AdminLLMBatchData 批量生成页数据
type AdminLLMBatchData struct {
	AdminBase
	MaxLimit int
}

// AdminLLMBatch 批量生成页
func (a *App) AdminLLMBatch(c *gin.Context) {
	a.r.RenderAdmin(c, http.StatusOK, "admin_llm_batch", AdminLLMBatchData{
		AdminBase: a.adminBase("llm"),
		MaxLimit:  500,
	})
}

// AdminLLMBatchStart 启动批量生成任务（AJAX，立即返回，后台执行）
func (a *App) AdminLLMBatchStart(c *gin.Context) {
	scope := c.PostForm("scope")
	if scope != "all" {
		scope = "missing"
	}
	limit, _ := strconv.Atoi(c.PostForm("limit"))
	if limit < 1 {
		limit = 50
	}
	if limit > 500 {
		limit = 500
	}
	catMode := 0
	switch c.PostForm("cat_mode") {
	case "1":
		catMode = 1
	case "2":
		catMode = 2
	}
	if err := service.StartBatchAISEO(scope, limit, catMode); err != nil {
		c.JSON(http.StatusOK, gin.H{"ok": false, "msg": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true, "msg": "任务已启动"})
}

// AdminLLMBatchStatus 任务进度（AJAX 轮询）
func (a *App) AdminLLMBatchStatus(c *gin.Context) {
	c.JSON(http.StatusOK, service.BatchStatus())
}

// AdminResourceAISEOInline 列表页行内「AI」按钮（AJAX）：为单条资源生成 SEO 并直接落库，
// 不修改分类（分类由行内下拉单独维护）；返回生成结果供前端提示
func (a *App) AdminResourceAISEOInline(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"ok": false, "msg": "无效的资源 ID"})
		return
	}
	res, err := service.GenerateAndApplyAISEO(id)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"ok": false, "msg": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true, "data": res})
}

// AdminBatchAISEOByIDs 列表页复选框批量生成（AJAX）：按勾选的 ID 列表启动批量任务，
// 进度复用 /admin/llm/batch/status 轮询
func (a *App) AdminBatchAISEOByIDs(c *gin.Context) {
	forms := c.PostFormArray("ids")
	ids := make([]int, 0, len(forms))
	for _, s := range forms {
		if n, err := strconv.Atoi(s); err == nil && n > 0 {
			ids = append(ids, n)
		}
	}
	if err := service.StartBatchAISEOWithIDs(ids); err != nil {
		c.JSON(http.StatusOK, gin.H{"ok": false, "msg": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true, "msg": "任务已启动"})
}
