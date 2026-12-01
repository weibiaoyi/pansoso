package handler

import (
	"net/http"
	"regexp"
	"strings"

	"github.com/gin-gonic/gin"

	"pansoso/model"
	"pansoso/pkg/seo"
)

const userCookie = "pansoso_u"

var usernameRe = regexp.MustCompile(`^[\p{Han}a-zA-Z0-9_]{2,20}$`)

// ---- 前台用户会话 ----

// currentUser 取当前登录用户（未登录返回 nil）
func (a *App) currentUser(c *gin.Context) *model.User {
	tok, _ := c.Cookie(userCookie)
	if tok == "" {
		return nil
	}
	a.mu.Lock()
	u := a.usess[tok]
	a.mu.Unlock()
	return u
}

// userName 便捷取用户名（模板 header 用）
func (a *App) userName(c *gin.Context) string {
	if u := a.currentUser(c); u != nil {
		return u.Username
	}
	return ""
}

// UserAuth 前台用户会话校验中间件
func (a *App) UserAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		if a.currentUser(c) == nil {
			c.Redirect(http.StatusFound, "/login?next="+c.Request.URL.Path)
			c.Abort()
			return
		}
		c.Next()
	}
}

func (a *App) setUserSession(c *gin.Context, u *model.User) {
	tok := randomToken()
	a.mu.Lock()
	a.usess[tok] = u
	a.mu.Unlock()
	c.SetCookie(userCookie, tok, 30*24*3600, "/", "", false, true)
}

func (a *App) clearUserSession(c *gin.Context) {
	if tok, err := c.Cookie(userCookie); err == nil {
		a.mu.Lock()
		delete(a.usess, tok)
		a.mu.Unlock()
	}
	c.SetCookie(userCookie, "", -1, "/", "", false, true)
}

// ---- 注册 / 登录 / 退出 ----

// LoginPage 登录页（支持 next 回跳）
func (a *App) LoginPage(c *gin.Context) {
	if a.currentUser(c) != nil {
		c.Redirect(http.StatusFound, "/")
		return
	}
	next := c.Query("next")
	if !safeNext(next) {
		next = ""
	}
	a.r.Render(c, http.StatusOK, "login", PageData{
		SiteName: a.cfg.SiteName,
		Seo:      seo.UserPage("登录", "/login"),
		Nav:      nav(),
		Next:     next,
		Err:      c.Query("err"),
	})
}

func (a *App) LoginPost(c *gin.Context) {
	username := strings.TrimSpace(c.PostForm("username"))
	pass := c.PostForm("password")
	next := c.PostForm("next")
	if !safeNext(next) {
		next = "/"
	}
	u, ok := model.UserLogin(username, pass)
	if !ok {
		a.r.Render(c, http.StatusUnauthorized, "login", PageData{
			SiteName: a.cfg.SiteName, Seo: seo.UserPage("登录", "/login"), Nav: nav(),
			Err: "用户名或密码错误", User: "",
		})
		return
	}
	a.setUserSession(c, u)
	c.Redirect(http.StatusFound, next)
}

func (a *App) Logout(c *gin.Context) {
	a.clearUserSession(c)
	c.Redirect(http.StatusFound, "/")
}

// RegisterPage 注册页
func (a *App) RegisterPage(c *gin.Context) {
	if a.currentUser(c) != nil {
		c.Redirect(http.StatusFound, "/")
		return
	}
	a.r.Render(c, http.StatusOK, "register", PageData{
		SiteName: a.cfg.SiteName,
		Seo:      seo.UserPage("注册", "/register"),
		Nav:      nav(),
		Err:      c.Query("err"),
	})
}

func (a *App) RegisterPost(c *gin.Context) {
	username := strings.TrimSpace(c.PostForm("username"))
	pass := c.PostForm("password")
	pass2 := c.PostForm("password2")

	fail := func(msg string) {
		a.r.Render(c, http.StatusBadRequest, "register", PageData{
			SiteName: a.cfg.SiteName, Seo: seo.UserPage("注册", "/register"), Nav: nav(),
			Err: msg,
		})
	}

	if !usernameRe.MatchString(username) {
		fail("用户名须为 2~20 位字母、数字、下划线或中文")
		return
	}
	if len(pass) < 6 || len(pass) > 64 {
		fail("密码长度须为 6~64 位")
		return
	}
	if pass != pass2 {
		fail("两次输入的密码不一致")
		return
	}
	if model.UserExists(username) {
		fail("用户名已被占用")
		return
	}
	uid, err := model.CreateUser(username, pass)
	if err != nil || uid == 0 {
		fail("注册失败，请稍后再试")
		return
	}
	a.setUserSession(c, &model.User{ID: uid, Username: username, Status: 1})
	c.Redirect(http.StatusFound, "/?welcome=1")
}

// safeNext 只允许站内相对路径回跳，防开放重定向
func safeNext(next string) bool {
	return strings.HasPrefix(next, "/") && !strings.HasPrefix(next, "//") && len(next) > 1
}
