package handler

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"pansoso/pkg/seo"
	"pansoso/service"
)

// FavoritesPage 我的收藏
func (a *App) FavoritesPage(c *gin.Context) {
	u := a.currentUser(c)
	list := service.ListFavorites(u.ID)
	a.r.Render(c, http.StatusOK, "favorites", PageData{
		SiteName: a.cfg.SiteName,
		Seo:      seo.UserPage("我的收藏", "/favorites"),
		Nav:      nav(),
		List:     list,
		User:     u.Username,
	})
}

// FavoriteToggle 收藏/取消收藏（表单提交，回跳详情页）
func (a *App) FavoriteToggle(c *gin.Context) {
	u := a.currentUser(c)
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		c.Redirect(http.StatusFound, "/")
		return
	}
	service.ToggleFavorite(u.ID, id)
	back := c.Request.Referer()
	if back == "" || !strings.Contains(back, a.cfg.SiteURL) {
		back = "/doc/" + strconv.Itoa(id) + ".html"
	}
	c.Redirect(http.StatusFound, back)
}

// FeedbackPost 问题反馈（详情页表单）
func (a *App) FeedbackPost(c *gin.Context) {
	u := a.currentUser(c)
	resID, err1 := strconv.Atoi(c.PostForm("resource_id"))
	fbType, err2 := strconv.Atoi(c.PostForm("type"))
	if err1 != nil || err2 != nil || resID <= 0 || fbType < 1 || fbType > 3 {
		c.Redirect(http.StatusFound, "/")
		return
	}
	note := strings.TrimSpace(c.PostForm("note"))
	if len([]rune(note)) > 500 {
		note = string([]rune(note)[:500])
	}
	_ = service.CreateFeedback(u.ID, resID, fbType, note)
	c.Redirect(http.StatusFound, "/doc/"+strconv.Itoa(resID)+".html?fbok=1")
}

// SubmitPage 用户投稿页
func (a *App) SubmitPage(c *gin.Context) {
	a.r.Render(c, http.StatusOK, "submit", PageData{
		SiteName: a.cfg.SiteName,
		Seo:      seo.UserPage("投稿", "/submit"),
		Nav:      nav(),
		User:     a.userName(c),
		Msg:      c.Query("ok"),
	})
}

// SubmitPost 用户投稿提交 → status=2 待审核
func (a *App) SubmitPost(c *gin.Context) {
	u := a.currentUser(c)
	title := strings.TrimSpace(c.PostForm("title"))
	linkURL := strings.TrimSpace(c.PostForm("link_url"))
	linkCode := strings.TrimSpace(c.PostForm("link_code"))
	summary := strings.TrimSpace(c.PostForm("summary"))
	catID, _ := strconv.Atoi(c.PostForm("category_id"))

	fail := func(msg string) {
		a.r.Render(c, http.StatusBadRequest, "submit", PageData{
			SiteName: a.cfg.SiteName, Seo: seo.UserPage("投稿", "/submit"), Nav: nav(),
			User: u.Username, Err: msg,
		})
	}

	if len([]rune(title)) < 2 || len([]rune(title)) > 100 {
		fail("标题长度须为 2~100 字")
		return
	}
	if !strings.HasPrefix(linkURL, "http://") && !strings.HasPrefix(linkURL, "https://") {
		fail("网盘链接必须以 http:// 或 https:// 开头")
		return
	}
	if len([]rune(summary)) > 300 {
		fail("简介请控制在 300 字以内")
		return
	}
	cat := service.CategoryByID(catID)
	if cat == nil {
		fail("请选择有效分类")
		return
	}
	if err := service.SubmitResource(u.ID, catID, title, linkURL, linkCode, summary); err != nil {
		fail("该资源已存在或与现有资源重复")
		return
	}
	c.Redirect(http.StatusFound, "/submit?ok=1")
}
