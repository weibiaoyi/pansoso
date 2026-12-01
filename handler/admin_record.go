package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"pansoso/model"
	"pansoso/service"
)

// AdminRecordsData 访问/转存记录页数据（两页共用结构，各自独立模板）
type AdminRecordsData struct {
	AdminBase
	Rows       []RecordRowView
	Q          string
	Rid        int // 资源 ID 过滤（从资源列表“记录”链接进入）
	Total      int
	Page       int
	TotalPages int
	PageURL    string
	PageQuery  string
}

// RecordRowView 记录展示行
type RecordRowView struct {
	ID         int64
	ResourceID int
	ResTitle   string
	Username   string
	IP         string
	CreatedAt  string
}

// adminRecords 访问/转存记录页装配（recordType 1=访问 2=转存，两页各自独立模板）
func (a *App) adminRecords(c *gin.Context, menu, page string, recordType int) {
	pageNo := adminPage(c)
	q := c.Query("q")
	rid, _ := strconv.Atoi(c.Query("rid"))
	var rows []model.RecordRow
	var total int
	if recordType == 1 {
		rows, total = service.ListVisitsPage(q, rid, pageNo, adminPageSize)
	} else {
		rows, total = service.ListTransfersPage(q, rid, pageNo, adminPageSize)
	}
	views := make([]RecordRowView, 0, len(rows))
	for _, r := range rows {
		views = append(views, RecordRowView{
			ID:         r.ID,
			ResourceID: r.ResourceID,
			ResTitle:   r.ResTitle,
			Username:   r.Username,
			IP:         r.IP,
			CreatedAt:  r.CreatedAt.Format("2006-01-02 15:04"),
		})
	}
	data := AdminRecordsData{
		AdminBase:  a.adminBase(menu),
		Rows:       views,
		Q:          q,
		Rid:        rid,
		Total:      total,
		Page:       pageNo,
		TotalPages: (total + adminPageSize - 1) / adminPageSize,
		PageURL:    "/admin/" + map[int]string{1: "visits", 2: "transfers"}[recordType],
		PageQuery:  pageQuery(c, "q", "rid"),
	}
	a.r.RenderAdmin(c, http.StatusOK, page, data)
}

// AdminVisits 访问记录页
func (a *App) AdminVisits(c *gin.Context) {
	a.adminRecords(c, "visits", "admin_visits", 1)
}

// AdminTransfers 转存记录页
func (a *App) AdminTransfers(c *gin.Context) {
	a.adminRecords(c, "transfers", "admin_transfers", 2)
}
