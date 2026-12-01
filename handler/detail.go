package handler

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"pansoso/pkg/seo"
	"pansoso/service"
)

// Detail 详情页：/doc/:id 整段捕获（param 值如 "123.html"）
//
// Gin 不支持 /doc/:id-:slug.html 这类同段双参数写法（直接 panic），
// 因此路由只注册 /doc/:id，后缀与 ID 在这里解析；无 .html 的访问 301 到规范地址（唯一标准 URL）。
func (a *App) Detail(c *gin.Context) {
	raw := c.Param("id")

	if !strings.HasSuffix(raw, ".html") {
		if id, err := strconv.Atoi(raw); err == nil && id > 0 {
			c.Redirect(http.StatusMovedPermanently, fmt.Sprintf("/doc/%d.html", id))
			return
		}
		a.NotFound(c)
		return
	}

	id, err := strconv.Atoi(strings.TrimSuffix(raw, ".html"))
	if err != nil || id <= 0 {
		a.NotFound(c)
		return
	}
	res, err := service.GetDetail(id)
	if err != nil {
		a.NotFound(c)
		return
	}
	// 浏览计数与访问记录异步写直通，不阻塞渲染（gin.Context 不可跨 goroutine，先取值再进协程）
	visitUID := 0
	if u := a.currentUser(c); u != nil {
		visitUID = u.ID
	}
	visitIP := c.ClientIP()
	go func() {
		service.TouchView(id)
		service.LogVisit(id, visitUID, visitIP)
	}()

	// 分类反查（导航缓存里查，不再查库）
	var catName, catURL string
	for _, cat := range nav() {
		if cat.ID == res.CategoryID {
			catName = cat.Name
			catURL = "/category/" + cat.Slug
			break
		}
	}

	related := service.Related(res.CategoryID, id, 6)
	resTags := service.ResourceTagNames(id)

	// 面包屑末位：当前资源标题（截断，无链接）
	curCrumb := res.Title
	if r := []rune(curCrumb); len(r) > 20 {
		curCrumb = string(r[:20]) + "…"
	}

	data := PageData{
		SiteName:   a.cfg.SiteName,
		Seo:        seo.Detail(res, catName),
		Nav:        nav(),
		Res:        res,
		ResTags:    resTags,
		Related:    related,
		Breadcrumb: []Crumb{{Name: catName, URL: catURL}, {Name: curCrumb}},
		Files:      service.ResourceFiles(id),
		Latest:     service.ListLatest(8),
		SameSource: service.ListBySource(res.Source, id, 6),
		PanType:    service.PanTypeOf(res.LinkURL),
		User:       a.userName(c),
	}
	if c.Query("fbok") == "1" {
		data.Msg = "反馈已提交，感谢你的贡献！"
	}
	if data.User != "" {
		if u := a.currentUser(c); u != nil {
			data.IsFav = service.IsFavorited(u.ID, id)
		}
	}
	a.r.Render(c, http.StatusOK, "detail", data)
}

// GoLink 「进入网盘」跳转：记录一次转存后 302 到真实分享链接
func (a *App) GoLink(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		a.NotFound(c)
		return
	}
	res, err := service.GetDetail(id) // 仅 status=1 的资源
	if err != nil {
		a.NotFound(c)
		return
	}
	uid, ip := a.currentUserID(c), c.ClientIP()
	go service.LogTransfer(id, uid, ip)
	c.Redirect(http.StatusFound, res.LinkURL)
}

// TransferBeacon 「复制链接」打点：记录一次转存（sendBeacon/fetch POST，无返回体）
func (a *App) TransferBeacon(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		c.Status(http.StatusNoContent)
		return
	}
	if _, err := service.GetDetail(id); err != nil {
		c.Status(http.StatusNoContent)
		return
	}
	uid, ip := a.currentUserID(c), c.ClientIP()
	go service.LogTransfer(id, uid, ip)
	c.Status(http.StatusNoContent)
}

// currentUserID 当前登录用户 ID（未登录 0）
func (a *App) currentUserID(c *gin.Context) int {
	if u := a.currentUser(c); u != nil {
		return u.ID
	}
	return 0
}
