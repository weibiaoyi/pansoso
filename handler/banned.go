package handler

import (
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"pansoso/model"
	"pansoso/pkg/cache"
	"pansoso/pkg/captcha"
	"pansoso/pkg/seo"
	"pansoso/service"
)

// bannedRateLimit 同 IP 每小时最多提交次数（固定窗口计数，防脚本刷量）
const bannedRateLimit = 5

// ---- 前台提交 ----

// BannedPage 屏蔽词提交页（匿名可提交，人机验证走滑块拼图）
func (a *App) BannedPage(c *gin.Context) {
	a.r.Render(c, http.StatusOK, "banned", PageData{
		SiteName: a.cfg.SiteName,
		Seo:      seo.UserPage("屏蔽词", "/banned"),
		Nav:      nav(),
		User:     a.userName(c),
		Msg:      c.Query("ok"),
	})
}

// BannedPost 提交屏蔽词：IP 限频 → 滑块核验（一次性）→ 解析校验 → 入库待审核
func (a *App) BannedPost(c *gin.Context) {
	fail := func(msg string) {
		a.r.Render(c, http.StatusBadRequest, "banned", PageData{
			SiteName: a.cfg.SiteName, Seo: seo.UserPage("屏蔽词", "/banned"), Nav: nav(),
			User: a.userName(c), Err: msg,
		})
	}

	// IP 限频（计数读改写；并发小概率少计可接受，语义为限流不为记账）
	ipKey := "bwc:" + c.ClientIP()
	n := 0
	if v, ok := cache.Get(ipKey); ok {
		if vi, ok := v.(int); ok {
			n = vi
		}
	}
	if n >= bannedRateLimit {
		fail("提交过于频繁，请稍后再试")
		return
	}
	cache.Set(ipKey, n+1, time.Hour)

	// 验证码核验：无论对错均核销，必须刷新重拖
	if !captcha.Verify(c.PostForm("captcha_id"), captcha.ParseX(c.PostForm("slider_x"))) {
		fail("滑块验证未通过，请重试")
		return
	}

	words, msg := parseBannedWords(c.PostForm("words"))
	if msg != "" {
		fail(msg)
		return
	}
	if _, err := service.CreateBannedWords(words, 0); err != nil {
		fail("提交失败，请稍后再试")
		return
	}
	c.Redirect(http.StatusFound, "/banned?ok=1")
}

// parseBannedWords 解析输入：每行一个，也支持逗号/分号（含中文）分隔；
// 逐词校验 2~80 字，批内按规范化去重，上限 20 个。返回错误提示（空串=通过）。
func parseBannedWords(raw string) ([]string, string) {
	fields := strings.FieldsFunc(raw, func(r rune) bool {
		return r == '\n' || r == '\r' || r == ',' || r == '，' || r == ';' || r == '；'
	})
	if len(fields) == 0 {
		return nil, "请输入要屏蔽的关键词"
	}
	if len(fields) > 20 {
		return nil, "每次最多提交 20 个词"
	}
	seen := make(map[string]struct{}, len(fields))
	words := make([]string, 0, len(fields))
	for _, f := range fields {
		w := strings.TrimSpace(f)
		if n := len([]rune(w)); n < 2 || n > 80 {
			return nil, "每个词须为 2~80 个字符"
		}
		nk := model.NormalizeWord(w)
		if nk == "" {
			continue
		}
		if _, dup := seen[nk]; dup {
			continue
		}
		seen[nk] = struct{}{}
		words = append(words, w)
	}
	if len(words) == 0 {
		return nil, "请输入要屏蔽的关键词"
	}
	return words, ""
}

// ---- 后台审核 ----

// bannedBack 审核操作后回列表（Referer 带页码上下文，缺省回第一页）
func bannedBack(c *gin.Context) string {
	if ref := c.Request.Referer(); ref != "" {
		return ref
	}
	return "/admin/banned"
}

// AdminBanned 屏蔽词管理（待审核在前，分页）
func (a *App) AdminBanned(c *gin.Context) {
	page := adminPage(c)
	banned, total := service.ListBannedWordsPage(page, adminPageSize)
	data := AdminBannedData{
		AdminBase:  a.adminBase("banned"),
		Banned:     banned,
		Total:      total,
		Page:       page,
		TotalPages: (total + adminPageSize - 1) / adminPageSize,
		PageURL:    "/admin/banned",
	}
	switch c.Query("ok") {
	case "1":
		data.Msg = "新增成功，已直接生效"
	case "2":
		data.Msg = "保存成功"
	}
	if m := c.Query("err"); m != "" {
		data.Err = m
	}
	a.r.RenderAdmin(c, http.StatusOK, "admin_banned", data)
}

// AdminBannedApprove 审核通过（立即生效并主动失效内存词表）
func (a *App) AdminBannedApprove(c *gin.Context) {
	if id, err := strconv.Atoi(c.Param("id")); err == nil {
		service.ApproveBannedWord(id)
	}
	c.Redirect(http.StatusFound, bannedBack(c))
}

// AdminBannedDelete 驳回/撤下（物理删除，允许该词重新提交）
func (a *App) AdminBannedDelete(c *gin.Context) {
	if id, err := strconv.Atoi(c.Param("id")); err == nil {
		service.DeleteBannedWord(id)
	}
	c.Redirect(http.StatusFound, bannedBack(c))
}

// ---- 后台新增/编辑（弹窗表单） ----

// parseBannedWord 单词校验：去首尾空白，2~80 字，规范化后非空；返回（词, 错误提示）
func parseBannedWord(raw string) (string, string) {
	w := strings.TrimSpace(raw)
	if w == "" {
		return "", "请输入关键词"
	}
	if n := len([]rune(w)); n < 2 || n > 80 {
		return "", "关键词须为 2~80 个字符"
	}
	if model.NormalizeWord(w) == "" {
		return "", "关键词不能全为空白字符"
	}
	return w, ""
}

// bannedBackWith 在返回地址（Referer 带页码）上带一次性提示；清掉旧 ok/err 避免叠加
func bannedBackWith(c *gin.Context, key, val string) string {
	back := bannedBack(c)
	if u, err := url.Parse(back); err == nil {
		q := u.Query()
		q.Del("ok")
		q.Del("err")
		q.Set(key, val)
		u.RawQuery = q.Encode()
		return u.String()
	}
	return back
}

// AdminBannedCreate 后台新增：免审核直接生效并刷新内存词表
func (a *App) AdminBannedCreate(c *gin.Context) {
	word, msg := parseBannedWord(c.PostForm("word"))
	if msg == "" {
		if err := service.AdminCreateBannedWord(word); err != nil {
			msg = err.Error()
		}
	}
	if msg != "" {
		c.Redirect(http.StatusFound, bannedBackWith(c, "err", msg))
		return
	}
	c.Redirect(http.StatusFound, bannedBackWith(c, "ok", "1"))
}

// AdminBannedUpdate 编辑改词（保留原状态与来源），改完刷新内存词表
func (a *App) AdminBannedUpdate(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.Redirect(http.StatusFound, bannedBackWith(c, "err", "记录不存在"))
		return
	}
	word, msg := parseBannedWord(c.PostForm("word"))
	if msg == "" {
		if err := service.AdminUpdateBannedWord(id, word); err != nil {
			msg = err.Error()
		}
	}
	if msg != "" {
		c.Redirect(http.StatusFound, bannedBackWith(c, "err", msg))
		return
	}
	c.Redirect(http.StatusFound, bannedBackWith(c, "ok", "2"))
}
