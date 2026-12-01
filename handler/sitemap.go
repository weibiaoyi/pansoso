package handler

import (
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"pansoso/model"
	"pansoso/pkg/cache"
	"pansoso/service"
)

const sitemapPageSize = 10000

// sitemap 渲染结果缓存 1 小时：分片查询一次最多拉 1 万行，
// 爬虫高频抓取时不能让它变成打 DB 的入口；后台发布资源最迟 1 小时进 sitemap，可接受
const sitemapCacheTTL = time.Hour

const (
	keySitemapMeta = "sitemap:meta"
	keySitemapIdx  = "sitemap:index"
	keySitemapPage = "sitemap:page:%d"
)

// sitemapMeta 资源总数与全站 lastmod（缓存 1 小时）
type sitemapMeta struct {
	count     int
	lastmod   time.Time
	hasLastmd bool
}

func getSitemapMeta() sitemapMeta {
	if v, ok := cache.Get(keySitemapMeta); ok {
		if m, ok := v.(sitemapMeta); ok {
			return m
		}
	}
	count, lastmod, ok := model.SitemapMeta()
	m := sitemapMeta{count: count, lastmod: lastmod, hasLastmd: ok}
	cache.Set(keySitemapMeta, m, sitemapCacheTTL)
	return m
}

func sitemapShards(count int) int {
	n := (count + sitemapPageSize - 1) / sitemapPageSize
	if n < 1 {
		n = 1
	}
	return n
}

// SitemapIndex 动态生成 sitemap index，指向分片子 sitemap
func (a *App) SitemapIndex(c *gin.Context) {
	var xml string
	if v, ok := cache.Get(keySitemapIdx); ok {
		if s, ok := v.(string); ok {
			xml = s
		}
	}
	if xml == "" {
		m := getSitemapMeta()
		var b strings.Builder
		b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n")
		b.WriteString(`<sitemapindex xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">` + "\n")
		for i := 1; i <= sitemapShards(m.count); i++ {
			if m.hasLastmd {
				fmt.Fprintf(&b, "  <sitemap><loc>%s/sitemap/%d</loc><lastmod>%s</lastmod></sitemap>\n",
					a.cfg.SiteURL, i, m.lastmod.Format("2006-01-02"))
			} else {
				fmt.Fprintf(&b, "  <sitemap><loc>%s/sitemap/%d</loc></sitemap>\n", a.cfg.SiteURL, i)
			}
		}
		b.WriteString("</sitemapindex>")
		xml = b.String()
		cache.Set(keySitemapIdx, xml, sitemapCacheTTL)
	}
	c.Header("Cache-Control", "public, max-age=3600")
	writeXML(c, xml)
}

// SitemapPage 子 sitemap：首页 + 分类页 + 标签页 + 详情页分片；越界分片直接 404
func (a *App) SitemapPage(c *gin.Context) {
	n, err := strconv.Atoi(c.Param("n"))
	if err != nil || n < 1 {
		a.NotFound(c)
		return
	}
	if n > sitemapShards(getSitemapMeta().count) {
		a.NotFound(c)
		return
	}
	key := fmt.Sprintf(keySitemapPage, n)
	var xml string
	if v, ok := cache.Get(key); ok {
		if s, ok := v.(string); ok {
			xml = s
		}
	}
	if xml == "" {
		var b strings.Builder
		b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n")
		b.WriteString(`<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">` + "\n")

		// 首页（若第一片）
		if n == 1 {
			fmt.Fprintf(&b, "  <url><loc>%s/</loc><changefreq>hourly</changefreq><priority>1.0</priority></url>\n", a.cfg.SiteURL)
			fmt.Fprintf(&b, "  <url><loc>%s/tags</loc><changefreq>daily</changefreq><priority>0.8</priority></url>\n", a.cfg.SiteURL)
			fmt.Fprintf(&b, "  <url><loc>%s/feed.xml</loc><changefreq>daily</changefreq><priority>0.5</priority></url>\n", a.cfg.SiteURL)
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
		xml = b.String()
		cache.Set(key, xml, sitemapCacheTTL)
	}
	c.Header("Cache-Control", "public, max-age=3600")
	writeXML(c, xml)
}

// Robots 只禁后台与 API；搜索页放开抓取（配合 meta noindex，二者不可同时禁）
// Disallow: /admin 前缀匹配同时拦住 /admin 与 /admin/xxx；/go/ 是 302 出站跳转页，禁抓省预算
func (a *App) Robots(c *gin.Context) {
	c.Header("Cache-Control", "public, max-age=3600")
	c.String(http.StatusOK, "User-agent: *\nDisallow: /admin\nDisallow: /api/\nDisallow: /go/\nSitemap: %s/sitemap.xml\n", a.cfg.SiteURL)
}

func writeXML(c *gin.Context, s string) {
	c.Header("Content-Type", "application/xml; charset=utf-8")
	c.String(http.StatusOK, s)
}
