package handler

import (
	"net/http"
	"net/url"
	"strconv"

	"github.com/gin-gonic/gin"

	"pansoso/service"
)

// AdminUsersData 用户管理页数据
type AdminUsersData struct {
	AdminBase
	Rows       []AdminUserRowView
	Q          string
	StatusQ    string
	Total      int
	Page       int
	TotalPages int
	PageURL    string
	PageQuery  string
}

// AdminUserRowView 模板展示行（用户名套引转义由 html/template 自动处理）
type AdminUserRowView struct {
	ID          int
	Username    string
	Status      int
	SubmitCount int
	FavCount    int
	CreatedAt   string
}

func (a *App) AdminUsers(c *gin.Context) {
	page := adminPage(c)
	q := c.Query("q")
	statusQ := c.Query("status")
	rows, total := service.ListUsersPage(q, statusQ, page, adminPageSize)
	views := make([]AdminUserRowView, 0, len(rows))
	for _, r := range rows {
		views = append(views, AdminUserRowView{
			ID:          r.ID,
			Username:    r.Username,
			Status:      r.Status,
			SubmitCount: r.SubmitCount,
			FavCount:    r.FavCount,
			CreatedAt:   r.CreatedAt.Format("2006-01-02 15:04"),
		})
	}
	data := AdminUsersData{
		AdminBase:  a.adminBase("users"),
		Rows:       views,
		Q:          q,
		StatusQ:    statusQ,
		Total:      total,
		Page:       page,
		TotalPages: (total + adminPageSize - 1) / adminPageSize,
		PageURL:    "/admin/users",
		PageQuery:  pageQuery(c, "q", "status"),
	}
	if c.Query("ok") == "1" {
		data.Msg = "操作成功"
	}
	if m := c.Query("err"); m != "" {
		data.Err = m
	}
	a.r.RenderAdmin(c, http.StatusOK, "admin_users", data)
}

// AdminUserStatus 禁用/启用用户；禁用时强制下线该用户的全部会话
func (a *App) AdminUserStatus(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	status, err2 := strconv.Atoi(c.PostForm("status"))
	if err != nil || err2 != nil || (status != 0 && status != 1) {
		c.Redirect(http.StatusFound, "/admin/users?err="+url.QueryEscape("无效的用户 ID"))
		return
	}
	back := func(msg string) {
		c.Redirect(http.StatusFound, "/admin/users?err="+url.QueryEscape(msg))
	}
	if err := service.SetUserStatus(id, status); err != nil {
		back("操作失败，请稍后再试")
		return
	}
	if status == 0 {
		a.mu.Lock()
		for tok, u := range a.usess {
			if u != nil && u.ID == id {
				delete(a.usess, tok)
			}
		}
		a.mu.Unlock()
	}
	c.Redirect(http.StatusFound, "/admin/users?ok=1")
}
