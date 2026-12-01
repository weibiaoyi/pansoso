package handler

import (
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"pansoso/model"
	"pansoso/service"
)

const sitemapPageSize = 10000

// SitemapIndex 动态生成 sitemap index，指向分片子 sitemap
func (a *App) SitemapIndex(c *gin.Context) {
	n := (service.CountStatus1Resources() + sitemapPageSize - 1) / sitemapPageSize
	if n < 1 {
		n = 1
	}
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n")
	b.WriteString(`<sitemapindex xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">` + "\n")
	for i := 1; i <= n; i++ {
		fmt.Fprintf(&b, "  <sitemap><loc>%s/sitemap/%d</loc></sitemap>\n", a.cfg.SiteURL, i)
	}
	b.WriteString("</sitemapindex>")
	writeXML(c, b.String())
}

// SitemapPage 子 sitemap：首页 + 分类页 + 标签页 + 详情页分片
func (a *App) SitemapPage(c *gin.Context) {
	n, err := strconv.Atoi(c.Param("n"))
	if err != nil || n < 1 {
		a.NotFound(c)
		return
	}
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n")
	b.WriteString(`<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">` + "\n")

	// 首页（若第一片）
	if n == 1 {
		fmt.Fprintf(&b, "  <url><loc>%s/</loc><changefreq>hourly</changefreq><priority>1.0</priority></url>\n", a.cfg.SiteURL)
		fmt.Fprintf(&b, "  <url><loc>%s/tags</loc><changefreq>daily</changefreq><priority>0.8</priority></url>\n", a.cfg.SiteURL)
		for _, cat := range nav() {
			fmt.Fprintf(&b, "  <url><loc>%s/category/%s</loc><changefreq>daily</changefreq><priority>0.8</priority></url>\n", a.cfg.SiteURL, cat.Slug)
		}
		for _, t := range service.ListTopTags(200) {
			fmt.Fprintf(&b, "  <url><loc>%s/tag/%s</loc><changefreq>daily</changefreq><priority>0.7</priority></url>\n", a.cfg.SiteURL, url.PathEscape(t.Name))
		}
	}

	rows, err := model.SitemapRows((n-1)*sitemapPageSize, sitemapPageSize)
	if err == nil {
		for _, r := range rows {
			fmt.Fprintf(&b, "  <url><loc>%s/doc/%d.html</loc><lastmod>%s</lastmod><priority>0.6</priority></url>\n",
				a.cfg.SiteURL, r.ID, r.UpdatedAt.Format("2006-01-02"))
		}
	}
	b.WriteString("</urlset>")
	writeXML(c, b.String())
}

// Robots 只禁后台与 API；搜索页放开抓取（配合 meta noindex，二者不可同时禁）
func (a *App) Robots(c *gin.Context) {
	c.String(http.StatusOK, "User-agent: *\nDisallow: /admin/\nDisallow: /api/\nSitemap: %s/sitemap.xml\n", a.cfg.SiteURL)
}

func writeXML(c *gin.Context, s string) {
	c.Header("Content-Type", "application/xml; charset=utf-8")
	c.String(http.StatusOK, s)
}
