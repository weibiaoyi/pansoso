package router

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"pansoso/handler"
)

// Setup 全站路由表（页面全部 SSR；关闭 Gin 调试，仅 Recovery）
func Setup(a *handler.App, static http.FileSystem) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.Recovery())

	// 静态资源（嵌入二进制；StaticFS 内部已同时注册 GET/HEAD）
	r.StaticFS("/static", static)

	// page 页面路由成对注册 GET/HEAD：Gin 不自动把 HEAD 映射到 GET 路由，
	// 漏注册会让 HEAD 探测/监控/SEO 工具全站误报 404。
	// 必须走原生 HEAD 注册而非中间件改写 Method，net/http 才会按规范丢弃 HEAD 响应体
	page := func(path string, h gin.HandlerFunc) {
		r.GET(path, h)
		r.HEAD(path, h)
	}

	// 页面路由
	page("/", a.Home)
	page("/category/:slug", a.Category)
	page("/category/:slug/page/:page", a.Category)
	page("/tag/:name", a.Tag)
	page("/tag/:name/page/:page", a.Tag)
	page("/tags", a.Tags)
	page("/tags/page/:page", a.Tags)
	page("/doc/:id", a.Detail)
	page("/search", a.Search)
	page("/sitemap.xml", a.SitemapIndex)
	page("/sitemap/:n", a.SitemapPage)
	page("/robots.txt", a.Robots)
	page("/feed.xml", a.RSS)

	// 法律条款页（footer 链接入站）
	page("/disclaimer", a.Disclaimer)
	page("/privacy", a.Privacy)

	// 屏蔽词（匿名提交，滑块验证码防机器）
	page("/banned", a.BannedPage)
	r.POST("/banned", a.BannedPost)
	r.GET("/captcha/new", a.CaptchaNew)
	r.GET("/captcha/bg", a.CaptchaBG)
	r.GET("/captcha/piece", a.CaptchaPiece)

	// 爬虫提交接口（token 鉴权；生产叠加 IP 白名单）
	r.POST("/api/ingest", a.Ingest)
	r.POST("/api/link-status", a.LinkStatus)

	// 转存打点：进入网盘跳转 + 复制链接 beacon（均匿名可触发）
	page("/go/:id", a.GoLink)
	r.POST("/api/transfer/:id", a.TransferBeacon)

	// 前台用户（登录/注册/收藏/反馈/投稿）
	page("/login", a.LoginPage)
	r.POST("/login", a.LoginPost)
	page("/register", a.RegisterPage)
	r.POST("/register", a.RegisterPost)
	r.GET("/logout", a.Logout)
	user := r.Group("/", a.UserAuth())
	{
		user.GET("/favorites", a.FavoritesPage)
		user.HEAD("/favorites", a.FavoritesPage)
		user.POST("/favorite/:id", a.FavoriteToggle)
		user.POST("/feedback", a.FeedbackPost)
		user.GET("/submit", a.SubmitPage)
		user.HEAD("/submit", a.SubmitPage)
		user.POST("/submit", a.SubmitPost)
	}

	// 后台（入口不对外暴露，直接输 /admin 访问）
	r.GET("/admin", a.AdminIndex)
	r.GET("/admin/login", a.AdminLoginPage)
	r.POST("/admin/login", a.AdminLoginPost)
	r.GET("/admin/logout", a.AdminLogout)
	adm := r.Group("/admin", a.AdminAuth())
	{
		adm.GET("/resources", a.AdminResources)
		adm.GET("/resources/new", a.AdminResourceNew)
		adm.POST("/resources/new", a.AdminResourceNewPost)
		adm.GET("/resources/edit/:id", a.AdminResourceEdit)
		adm.POST("/resources/edit/:id", a.AdminResourceEditPost)
		adm.POST("/resources/status/:id", a.AdminSetStatus)
		adm.POST("/resources/cat/:id", a.AdminResourceCat)
		adm.POST("/resources/delete/:id", a.AdminDelete)
		adm.POST("/resources/aiseo/:id", a.AdminResourceAISEOInline)
		adm.POST("/resources/aiseo-batch", a.AdminBatchAISEOByIDs)
		adm.GET("/categories", a.AdminCategories)
		adm.POST("/categories/save", a.AdminCategorySave)
		adm.POST("/categories/home/:id", a.AdminCategoryToggleHome)
		adm.POST("/categories/delete/:id", a.AdminCategoryDelete)
		adm.GET("/tags", a.AdminTags)
		adm.GET("/tags/suggest", a.AdminTagsSuggest)
		adm.POST("/tags/create", a.AdminTagCreate)
		adm.POST("/tags/rename/:id", a.AdminTagRename)
		adm.POST("/tags/merge/:id", a.AdminTagMerge)
		adm.POST("/tags/batch-delete", a.AdminTagBatchDelete)
		adm.POST("/tags/clean-orphans", a.AdminTagsCleanOrphans)
		adm.POST("/tags/delete/:id", a.AdminTagDelete)
		adm.GET("/logs", a.AdminLogs)
		adm.GET("/feedback", a.AdminFeedback)
		adm.POST("/feedback/resolve/:id", a.AdminFeedbackResolve)
		adm.GET("/banned", a.AdminBanned)
		adm.POST("/banned/create", a.AdminBannedCreate)
		adm.POST("/banned/update/:id", a.AdminBannedUpdate)
		adm.POST("/banned/approve/:id", a.AdminBannedApprove)
		adm.POST("/banned/delete/:id", a.AdminBannedDelete)

		// 修改密码
		adm.GET("/password", a.AdminPasswordPage)
		adm.POST("/password", a.AdminPasswordPost)

		// 前台用户管理（禁用时强制下线会话）
		adm.GET("/users", a.AdminUsers)
		adm.POST("/users/status/:id", a.AdminUserStatus)

		// 访问/转存记录
		adm.GET("/visits", a.AdminVisits)
		adm.GET("/transfers", a.AdminTransfers)

		// 字典管理（若依风格：字典类型 → 字典项）
		adm.GET("/dict", a.AdminDict)
		adm.POST("/dict/save", a.AdminDictSave)
		adm.POST("/dict/delete/:id", a.AdminDictDelete)
		adm.GET("/dict/data/:type", a.AdminDictData)
		adm.POST("/dict/data/:type/save", a.AdminDictDataSave)
		adm.POST("/dict/data/:type/delete/:id", a.AdminDictDataDelete)

		// 大模型配置（硅基流动：SEO 生成与分类建议）
		adm.GET("/llm", a.AdminLLM)
		adm.POST("/llm/save", a.AdminLLMSave)
		adm.POST("/llm/test", a.AdminLLMTest)

		// AI 批量生成（异步任务 + 进度轮询）
		adm.GET("/llm/batch", a.AdminLLMBatch)
		adm.POST("/llm/batch/start", a.AdminLLMBatchStart)
		adm.GET("/llm/batch/status", a.AdminLLMBatchStatus)

		// 资源编辑页 AI 生成（AJAX，结果回填表单人工确认）
		adm.POST("/resources/ai-seo", a.AdminResourceAISEO)
	}

	r.NoRoute(a.NotFound)
	return r
}
