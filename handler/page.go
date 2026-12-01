package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"pansoso/pkg/seo"
	"pansoso/service"
)

// Home 首页：热门搜索词 chips + 各分类最新 12 条分块（3 列网格）+ 热门榜 + 热门标签
func (a *App) Home(c *gin.Context) {
	tags := service.ListTopTags(20)
	hotSearch := tags
	if len(hotSearch) > 10 {
		hotSearch = hotSearch[:10]
	}
	data := PageData{
		SiteName:  a.cfg.SiteName,
		Seo:       seo.Home(),
		Nav:       homeNav(),
		Blocks:    service.HomeBlocks(6),
		Hot:       service.Hot(10),
		Tags:      tags,
		HotSearch: hotSearch,
		User:      a.userName(c),
	}
	a.r.Render(c, http.StatusOK, "index", data)
}

// Disclaimer 免责声明页（正常收录：展示责任边界，提升站点信任度）
func (a *App) Disclaimer(c *gin.Context) {
	a.r.Render(c, http.StatusOK, "disclaimer", PageData{
		SiteName: a.cfg.SiteName,
		Seo:      seo.Disclaimer(),
		Nav:      nav(),
		User:     a.userName(c),
	})
}

// Privacy 隐私政策页（正常收录）
func (a *App) Privacy(c *gin.Context) {
	a.r.Render(c, http.StatusOK, "privacy", PageData{
		SiteName: a.cfg.SiteName,
		Seo:      seo.Privacy(),
		Nav:      nav(),
		User:     a.userName(c),
	})
}

// Category 分类列表页（/category/:slug 与 /category/:slug/page/:page 共用）
func (a *App) Category(c *gin.Context) {
	page, ok := pageParam(c)
	if !ok {
		a.NotFound(c)
		return
	}
	cat := service.CategoryBySlug(c.Param("slug"))
	if cat == nil {
		a.NotFound(c)
		return
	}
	list, total := service.ListByCategory(cat.ID, page, 20)
	data := PageData{
		SiteName:   a.cfg.SiteName,
		Seo:        seo.Category(cat, page),
		Nav:        nav(),
		Cat:        cat,
		List:       list,
		Total:      total,
		Page:       page,
		TotalPages: (total + 19) / 20,
		Breadcrumb: []Crumb{{Name: cat.Name, URL: "/category/" + cat.Slug}},
		User:       a.userName(c),
	}
	a.r.Render(c, http.StatusOK, "category", data)
}

// Tag 标签聚合页（/tag/:name 与 /tag/:name/page/:page 共用，长尾流量入口）
func (a *App) Tag(c *gin.Context) {
	page, ok := pageParam(c)
	if !ok {
		a.NotFound(c)
		return
	}
	tag := service.TagByName(c.Param("name"))
	if tag == nil {
		a.NotFound(c)
		return
	}
	list, total := service.ListByTag(tag.ID, page, 20)
	data := PageData{
		SiteName:   a.cfg.SiteName,
		Seo:        seo.Tag(tag.Name, page),
		Nav:        nav(),
		Tag:        tag,
		List:       list,
		Total:      total,
		Page:       page,
		TotalPages: (total + 19) / 20,
		Breadcrumb: []Crumb{{Name: tag.Name, URL: "/tag/" + tag.Name}},
		User:       a.userName(c),
	}
	a.r.Render(c, http.StatusOK, "tag", data)
}

// tagsPageSize 标签索引页每页标签数（100/页：目录网格密度与翻页效率的平衡点）
const tagsPageSize = 100

// Tags 标签索引页（/tags 与 /tags/page/:page 共用）：热度排行 Top6 + 全部标签分页云
func (a *App) Tags(c *gin.Context) {
	page, ok := pageParam(c)
	if !ok {
		a.NotFound(c)
		return
	}
	list, total, totalPages := service.TagsPage(page, tagsPageSize)
	if page > 1 && len(list) == 0 {
		a.NotFound(c)
		return
	}
	data := PageData{
		SiteName:   a.cfg.SiteName,
		Seo:        seo.Tags(page),
		Nav:        nav(),
		TagList:    list,
		TopTags:    service.ListTopTags(6),
		Total:      total,
		Page:       page,
		TotalPages: totalPages,
		Breadcrumb: []Crumb{{Name: "热门标签"}},
		User:       a.userName(c),
	}
	a.r.Render(c, http.StatusOK, "tags", data)
}
