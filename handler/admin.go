package handler

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"pansoso/model"
	"pansoso/pkg/seo"
	"pansoso/service"
)

const adminPageSize = 20

// AdminData 登录页数据（未登录，走前台 base 布局）
type AdminData struct {
	SiteName string
	Seo      seo.SeoData
	Nav      []model.Category
	User     string // 前台登录态，header 模板需要
	Error    string
}

// AdminBase 后台页公共数据（admin_base 布局的菜单高亮与提示槽）
type AdminBase struct {
	SiteName   string
	Seo        seo.SeoData
	ActiveMenu string // resources / categories / tags / logs / feedback / banned
	Msg        string // 一次性成功提示
	Err        string // 错误提示
}

// ---- 各页面数据 ----

type AdminResourcesData struct {
	AdminBase
	Q          string
	StatusQ    string
	CatQ       string
	CatID      int // CatQ 的整数形式，模板下拉选中判断用
	Rows       []model.AdminRow
	Cats       []model.Category
	Total      int
	Page       int
	TotalPages int
	PageURL    string
	PageQuery  string // 分页链接拼接的筛选参数（已含末尾 &，可为空）
	ListQS     string // 编辑链接跳转用：携带当前分页与筛选参数的完整列表地址
}

type AdminResourceEditData struct {
	AdminBase
	Res     *model.Resource
	IsNew   bool   // true=新增（表单标题/提交地址不同）
	TagsStr string // 当前标签，逗号分隔
	Cats    []model.Category
	Back    string // 保存后返回的列表地址（含原分页与筛选参数）
}

type AdminCategoriesData struct {
	AdminBase
	Cats       []model.AdminCategoryRow
	Total      int
	Page       int
	TotalPages int
	PageURL    string
	PageQuery  string
}

type AdminTagsData struct {
	AdminBase
	Tags        []model.AdminTagRow
	Q           string
	Orphan      bool // 只看无关联标签
	OrphanCount int  // 孤儿标签总数（一键清理按钮提示用）
	Total       int
	Page        int
	TotalPages  int
	PageURL     string
	PageQuery   string
}

type AdminLogsData struct {
	AdminBase
	Logs       []model.IngestLog
	Total      int
	Page       int
	TotalPages int
	PageURL    string
	PageQuery  string
}

type AdminFeedbackData struct {
	AdminBase
	Feedbacks  []model.FeedbackRow
	StatusQ    string
	Total      int
	Page       int
	TotalPages int
	PageURL    string
	PageQuery  string
}

type AdminBannedData struct {
	AdminBase
	Banned     []model.BannedWordRow
	Total      int
	Page       int
	TotalPages int
	PageURL    string
	PageQuery  string
}

// ---- 登录/会话 ----

// AdminIndex /admin 入口：已登录进管理页，未登录去登录页（后台入口不对外暴露）
func (a *App) AdminIndex(c *gin.Context) {
	if tok, _ := c.Cookie("pansoso_admin"); tok != "" {
		a.mu.Lock()
		_, ok := a.sess[tok]
		a.mu.Unlock()
		if ok {
			c.Redirect(http.StatusFound, "/admin/resources")
			return
		}
	}
	c.Redirect(http.StatusFound, "/admin/login")
}

func (a *App) AdminLoginPage(c *gin.Context) {
	a.r.Render(c, http.StatusOK, "admin_login", AdminData{
		SiteName: a.cfg.SiteName,
		Seo:      seo.Admin(),
		Nav:      nav(),
		User:     a.userName(c),
	})
}

func (a *App) AdminLoginPost(c *gin.Context) {
	user := c.PostForm("username")
	pass := c.PostForm("password")
	if !model.AdminLogin(user, pass) {
		a.r.Render(c, http.StatusUnauthorized, "admin_login", AdminData{
			SiteName: a.cfg.SiteName, Seo: seo.Admin(), Nav: nav(), User: a.userName(c),
			Error: "用户名或密码错误",
		})
		return
	}
	tok := randomToken()
	a.mu.Lock()
	a.sess[tok] = user
	a.mu.Unlock()
	c.SetCookie("pansoso_admin", tok, 7*24*3600, "/", "", false, true)
	c.Redirect(http.StatusFound, "/admin/resources")
}

func (a *App) AdminLogout(c *gin.Context) {
	if tok, err := c.Cookie("pansoso_admin"); err == nil {
		a.mu.Lock()
		delete(a.sess, tok)
		a.mu.Unlock()
	}
	c.SetCookie("pansoso_admin", "", -1, "/", "", false, true)
	c.Redirect(http.StatusFound, "/admin/login")
}

// ---- 修改密码 ----

// AdminPasswordData 修改密码页数据
type AdminPasswordData struct {
	AdminBase
}

// adminName 从会话取当前登录管理员用户名（AdminAuth 已保证存在）
func (a *App) adminName(c *gin.Context) string {
	tok, _ := c.Cookie("pansoso_admin")
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.sess[tok]
}

func (a *App) AdminPasswordPage(c *gin.Context) {
	a.r.RenderAdmin(c, http.StatusOK, "admin_password", AdminPasswordData{
		AdminBase: a.adminBase("password"),
	})
}

func (a *App) AdminPasswordPost(c *gin.Context) {
	fail := func(msg string) {
		data := AdminPasswordData{AdminBase: a.adminBase("password")}
		data.Err = msg
		a.r.RenderAdmin(c, http.StatusBadRequest, "admin_password", data)
	}

	old := c.PostForm("old_password")
	pass := c.PostForm("new_password")
	confirm := c.PostForm("confirm_password")
	if old == "" || pass == "" || confirm == "" {
		fail("请填写完整")
		return
	}
	if n := len([]rune(pass)); n < 6 {
		fail("新密码至少 6 位")
		return
	}
	if n := len(pass); n > 72 { // bcrypt 输入上限
		fail("新密码不能超过 72 字节")
		return
	}
	if pass != confirm {
		fail("两次输入的新密码不一致")
		return
	}
	if pass == old {
		fail("新密码不能与旧密码相同")
		return
	}
	user := a.adminName(c)
	if err := model.AdminChangePassword(user, old, pass); err != nil {
		fail(err.Error())
		return
	}
	// 改密成功：吊销该账号除当前会话外的所有会话（防止旧会话残留）
	curTok, _ := c.Cookie("pansoso_admin")
	a.mu.Lock()
	for tok, u := range a.sess {
		if u == user && tok != curTok {
			delete(a.sess, tok)
		}
	}
	a.mu.Unlock()

	data := AdminPasswordData{AdminBase: a.adminBase("password")}
	data.Msg = "密码修改成功"
	a.r.RenderAdmin(c, http.StatusOK, "admin_password", data)
}

// AdminAuth 后台会话校验中间件（导出给路由层注册）
func (a *App) AdminAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		tok, _ := c.Cookie("pansoso_admin")
		a.mu.Lock()
		_, ok := a.sess[tok]
		a.mu.Unlock()
		if !ok {
			c.Redirect(http.StatusFound, "/admin/login")
			c.Abort()
			return
		}
		c.Next()
	}
}

func randomToken() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// ---- 资源管理 ----

// adminPage 后台分页解析（无前台 500 页上限，列表管理需要翻深页）
func adminPage(c *gin.Context) int {
	p := c.Query("page")
	if n, err := strconv.Atoi(p); err == nil && n > 0 {
		return n
	}
	return 1
}

// pageQuery 保留列表筛选参数（page 除外）供分页 partial 拼链接；返回值非空时已含末尾 &
func pageQuery(c *gin.Context, keys ...string) string {
	v := url.Values{}
	for _, k := range keys {
		if s := c.Query(k); s != "" {
			v.Set(k, s)
		}
	}
	if len(v) == 0 {
		return ""
	}
	return v.Encode() + "&"
}

// resourceListURL 生成携带当前分页与筛选参数的资源列表地址，供编辑页跳回原位置
func resourceListURL(c *gin.Context) string {
	v := url.Values{}
	if p := c.Query("page"); p != "" {
		v.Set("page", p)
	}
	for _, k := range []string{"q", "status", "cat"} {
		if s := c.Query(k); s != "" {
			v.Set(k, s)
		}
	}
	if len(v) == 0 {
		return "/admin/resources"
	}
	return "/admin/resources?" + v.Encode()
}

// safeBack 校验返回地址，仅允许站内资源列表路径，防开放重定向
func safeBack(raw string) string {
	if strings.HasPrefix(raw, "/admin/resources") {
		return raw
	}
	return "/admin/resources"
}

// backWithOK 在返回地址上追加操作成功标记
func backWithOK(back string) string {
	if strings.Contains(back, "?") {
		return back + "&ok=2"
	}
	return back + "?ok=2"
}

// adminBase 后台页公共数据装配
func (a *App) adminBase(menu string) AdminBase {
	return AdminBase{SiteName: a.cfg.SiteName, Seo: seo.Admin(), ActiveMenu: menu}
}

func (a *App) AdminResources(c *gin.Context) {
	page := adminPage(c)
	q := c.Query("q")
	statusQ := c.Query("status")
	catQ := c.Query("cat")
	rows, total := service.AdminList(q, statusQ, catQ, page, adminPageSize)
	catID, _ := strconv.Atoi(catQ)
	data := AdminResourcesData{
		AdminBase:  a.adminBase("resources"),
		Q:          q,
		StatusQ:    statusQ,
		CatQ:       catQ,
		CatID:      catID,
		Rows:       rows,
		Cats:       nav(),
		Total:      total,
		Page:       page,
		TotalPages: (total + adminPageSize - 1) / adminPageSize,
		PageURL:    "/admin/resources",
		PageQuery:  pageQuery(c, "q", "status", "cat"),
		ListQS:     resourceListURL(c),
	}
	if c.Query("ok") == "1" {
		data.Msg = "新增成功"
	}
	if c.Query("ok") == "2" {
		data.Msg = "保存成功"
	}
	if m := c.Query("err"); m != "" {
		data.Err = m
	}
	a.r.RenderAdmin(c, http.StatusOK, "admin_resources", data)
}

func (a *App) AdminSetStatus(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	status, err2 := strconv.Atoi(c.PostForm("status"))
	if err != nil || err2 != nil || (status != 0 && status != 1 && status != -1 && status != 2) {
		c.Redirect(http.StatusFound, "/admin/resources")
		return
	}
	service.AdminSetStatus(id, status)
	c.Redirect(http.StatusFound, c.Request.Referer())
}

// AdminResourceCat 列表行内修改分类（下拉选中即提交，回到原页）
func (a *App) AdminResourceCat(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	catID, err2 := strconv.Atoi(c.PostForm("cat_id"))
	if err != nil || err2 != nil || catID < 0 {
		c.Redirect(http.StatusFound, "/admin/resources")
		return
	}
	if err := service.AdminSetCategory(id, catID); err != nil {
		c.Redirect(http.StatusFound, "/admin/resources?err="+url.QueryEscape(err.Error()))
		return
	}
	c.Redirect(http.StatusFound, c.Request.Referer())
}

func (a *App) AdminDelete(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err == nil {
		service.AdminDelete(id)
	}
	c.Redirect(http.StatusFound, "/admin/resources")
}

// ---- 资源新增/编辑 ----

// validResourceStatus 状态合法值
func validResourceStatus(s int) bool {
	return s == 1 || s == 0 || s == 2 || s == -1
}

// parseResourceForm 解析并校验新增/编辑表单；返回装配好的资源和校验错误消息（res 始终非 nil，便于失败回显）
func (a *App) parseResourceForm(c *gin.Context) (*model.Resource, string) {
	res := &model.Resource{}
	res.Title = strings.TrimSpace(c.PostForm("title"))
	if res.Title == "" {
		return res, "标题不能为空"
	}
	if n := len([]rune(res.Title)); n > 200 {
		return res, "标题不能超过 200 字"
	}
	catID, err := strconv.Atoi(c.PostForm("category_id"))
	if err != nil || service.CategoryByID(catID) == nil {
		return res, "请选择有效分类"
	}
	res.CategoryID = catID
	res.LinkURL = strings.TrimSpace(c.PostForm("link_url"))
	if res.LinkURL == "" {
		return res, "网盘链接不能为空"
	}
	if n := len([]rune(res.LinkURL)); n > 255 {
		return res, "网盘链接不能超过 255 字"
	}
	res.LinkCode = strings.TrimSpace(c.PostForm("link_code"))
	res.ShareID = strings.TrimSpace(c.PostForm("share_id"))
	res.Source = strings.TrimSpace(c.PostForm("source"))
	res.ShareUser = strings.TrimSpace(c.PostForm("share_user"))
	res.FileSize = strings.TrimSpace(c.PostForm("file_size"))
	res.Cover = strings.TrimSpace(c.PostForm("cover"))
	res.Summary = strings.TrimSpace(c.PostForm("summary"))
	res.Content = c.PostForm("content")
	res.SeoTitle = strings.TrimSpace(c.PostForm("seo_title"))
	res.SeoDescription = strings.TrimSpace(c.PostForm("seo_description"))
	res.SeoKeywords = strings.TrimSpace(c.PostForm("seo_keywords"))
	status, err := strconv.Atoi(c.PostForm("status"))
	if err != nil || !validResourceStatus(status) {
		return res, "无效的资源状态"
	}
	res.Status = status
	if pd := strings.TrimSpace(c.PostForm("publish_date")); pd != "" {
		t, e := time.ParseInLocation("2006-01-02", pd, time.Local)
		if e != nil {
			return res, "发布日期格式不正确，应为 yyyy-mm-dd"
		}
		res.PublishDate = &t
	}
	return res, ""
}

// resourceFormFail 校验/保存失败回显：表单已填内容不丢
func (a *App) resourceFormFail(c *gin.Context, res *model.Resource, msg string) {
	data := AdminResourceEditData{
		AdminBase: a.adminBase("resources"),
		Res:       res,
		IsNew:     res.ID == 0,
		TagsStr:   c.PostForm("tags"),
		Cats:      nav(),
		Back:      safeBack(c.PostForm("back")),
	}
	data.Err = msg
	a.r.RenderAdmin(c, http.StatusBadRequest, "admin_resource_edit", data)
}

func (a *App) AdminResourceEdit(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		a.AdminResources(c)
		return
	}
	res, err := service.AdminGetResource(id)
	if err != nil {
		c.Redirect(http.StatusFound, "/admin/resources")
		return
	}
	data := AdminResourceEditData{
		AdminBase: a.adminBase("resources"),
		Res:       res,
		TagsStr:   strings.Join(service.ResourceTagNames(id), ", "),
		Cats:      nav(),
		Back:      safeBack(c.Query("back")),
	}
	a.r.RenderAdmin(c, http.StatusOK, "admin_resource_edit", data)
}

func (a *App) AdminResourceEditPost(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.Redirect(http.StatusFound, "/admin/resources")
		return
	}
	res, msg := a.parseResourceForm(c)
	res.ID = id
	if msg != "" {
		a.resourceFormFail(c, res, msg)
		return
	}
	if err := service.AdminUpdateResource(res, service.ParseTagNames(c.PostForm("tags"))); err != nil {
		a.resourceFormFail(c, res, "保存失败："+err.Error())
		return
	}
	c.Redirect(http.StatusFound, backWithOK(safeBack(c.PostForm("back"))))
}

// AdminResourceNew 新增资源表单（复用编辑模板，IsNew 区分标题与提交地址）
func (a *App) AdminResourceNew(c *gin.Context) {
	today := time.Now()
	data := AdminResourceEditData{
		AdminBase: a.adminBase("resources"),
		Res:       &model.Resource{Status: 1, PublishDate: &today},
		IsNew:     true,
		Cats:      nav(),
		Back:      "/admin/resources",
	}
	a.r.RenderAdmin(c, http.StatusOK, "admin_resource_edit", data)
}

func (a *App) AdminResourceNewPost(c *gin.Context) {
	res, msg := a.parseResourceForm(c)
	if msg != "" {
		a.resourceFormFail(c, res, msg)
		return
	}
	_, err := service.AdminCreateResource(res, service.ParseTagNames(c.PostForm("tags")))
	if err != nil {
		a.resourceFormFail(c, res, "保存失败："+err.Error())
		return
	}
	c.Redirect(http.StatusFound, "/admin/resources?ok=1")
}

// ---- 接口日志 ----

func (a *App) AdminLogs(c *gin.Context) {
	page := adminPage(c)
	logs, total := service.ListIngestLogsPage(page, adminPageSize)
	a.r.RenderAdmin(c, http.StatusOK, "admin_logs", AdminLogsData{
		AdminBase:  a.adminBase("logs"),
		Logs:       logs,
		Total:      total,
		Page:       page,
		TotalPages: (total + adminPageSize - 1) / adminPageSize,
		PageURL:    "/admin/logs",
	})
}

// ---- 反馈管理 ----

func (a *App) AdminFeedback(c *gin.Context) {
	page := adminPage(c)
	statusQ := c.Query("status")
	fbs, total := service.ListFeedbacksPage(statusQ, page, adminPageSize)
	a.r.RenderAdmin(c, http.StatusOK, "admin_feedback", AdminFeedbackData{
		AdminBase:  a.adminBase("feedback"),
		Feedbacks:  fbs,
		StatusQ:    statusQ,
		Total:      total,
		Page:       page,
		TotalPages: (total + adminPageSize - 1) / adminPageSize,
		PageURL:    "/admin/feedback",
		PageQuery:  pageQuery(c, "status"),
	})
}

func (a *App) AdminFeedbackResolve(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err == nil {
		service.SetFeedbackStatus(id, 1)
	}
	c.Redirect(http.StatusFound, "/admin/feedback")
}
