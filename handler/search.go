package handler

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"pansoso/model"
	"pansoso/pkg/seo"
	"pansoso/service"
)

// Search 搜索结果页：noindex,follow；robots.txt 不禁抓（noindex 必须能被读到）
func (a *App) Search(c *gin.Context) {
	q := strings.TrimSpace(c.Query("q"))
	if q == "" {
		c.Redirect(http.StatusFound, "/")
		return
	}
	page, ok := pageParam(c)
	if !ok {
		a.NotFound(c)
		return
	}
	f := parseSearchFilter(c)
	// 屏蔽词拦截：查询词命中即无结果（不泄露命中信息，防止探测词表）
	list, total := []model.SearchItem{}, 0
	if !service.BannedHit(q) {
		list, total = service.Search(q, f, page, 20)
	}
	for i := range list { // 盘类型徽标由分享链接推导（字典驱动）
		list[i].PanType = service.PanTypeOf(list[i].LinkURL)
	}
	data := PageData{
		SiteName:   a.cfg.SiteName,
		Seo:        seo.Search(q),
		Nav:        nav(),
		Q:          q,
		SearchList: list,
		Filter:     f,
		Pans:       service.PanFilterOptions(),
		Years:      searchYears(),
		FQS:        filterQS(f),
		Total:      total,
		Page:       page,
		TotalPages: (total + 19) / 20,
		User:       a.userName(c),
	}
	a.r.Render(c, http.StatusOK, "search", data)
}

// parseSearchFilter 解析并白名单化搜索筛选参数（非法值一律归零）
func parseSearchFilter(c *gin.Context) model.SearchFilter {
	f := model.SearchFilter{Sort: c.Query("sort"), Pan: c.Query("pan")}
	if f.Sort != "new" {
		f.Sort = ""
	}
	found := false
	for _, p := range service.PanFilterOptions() {
		if p.Key == f.Pan {
			found = true
			break
		}
	}
	if !found {
		f.Pan = ""
	}
	switch c.Query("time") {
	case "7":
		f.Days = 7
	case "30":
		f.Days = 30
	case "90":
		f.Days = 90
	case "365":
		f.Days = 365
	}
	if y, err := strconv.Atoi(c.Query("year")); err == nil && y >= 2000 && y <= time.Now().Year()+1 {
		f.Year = y
	}
	f.Exact = c.Query("exact") == "1"
	return f
}

// searchYears 年份下拉：今年起倒推 6 年
func searchYears() []int {
	now := time.Now().Year()
	years := make([]int, 0, 6)
	for y := now; y >= now-5; y-- {
		years = append(years, y)
	}
	return years
}

// filterQS 当前筛选条件的查询串（以 & 开头，供分页链接原样携带）
func filterQS(f model.SearchFilter) string {
	var sb strings.Builder
	if f.Sort == "new" {
		sb.WriteString("&sort=new")
	}
	if f.Pan != "" {
		sb.WriteString("&pan=" + f.Pan)
	}
	if f.Days > 0 {
		fmt.Fprintf(&sb, "&time=%d", f.Days)
	}
	if f.Year > 0 {
		fmt.Fprintf(&sb, "&year=%d", f.Year)
	}
	if f.Exact {
		sb.WriteString("&exact=1")
	}
	return sb.String()
}
