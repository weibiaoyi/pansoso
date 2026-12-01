package handler

import (
	"encoding/xml"
	"fmt"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"pansoso/model"
	"pansoso/pkg/cache"
)

// RSS 最新资源订阅（/feed.xml），渲染结果缓存 10 分钟
const (
	rssLimit    = 50
	rssCacheKey = "feed:xml"
	rssCacheTTL = 10 * time.Minute
)

// RSS 生成 RSS 2.0：最新 50 条已发布资源，链接指向详情页
func (a *App) RSS(c *gin.Context) {
	var feed string
	if v, ok := cache.Get(rssCacheKey); ok {
		if s, ok := v.(string); ok {
			feed = s
		}
	}
	if feed == "" {
		items, err := model.ListLatest(rssLimit)
		if err != nil {
			items = nil
		}
		var b strings.Builder
		b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n")
		b.WriteString(`<rss version="2.0">` + "\n")
		b.WriteString("  <channel>\n")
		fmt.Fprintf(&b, "    <title>%s</title>\n", xmlEscape(a.cfg.SiteName))
		fmt.Fprintf(&b, "    <link>%s/</link>\n", a.cfg.SiteURL)
		fmt.Fprintf(&b, "    <description>%s</description>\n", xmlEscape(a.cfg.SiteName+"最新网盘资源订阅"))
		fmt.Fprintf(&b, "    <language>zh-CN</language>\n")
		for _, it := range items {
			link := fmt.Sprintf("%s/doc/%d.html", a.cfg.SiteURL, it.ID)
			b.WriteString("    <item>\n")
			fmt.Fprintf(&b, "      <title>%s</title>\n", xmlEscape(it.Title))
			fmt.Fprintf(&b, "      <link>%s</link>\n", link)
			fmt.Fprintf(&b, "      <guid>%s</guid>\n", link)
			if it.Summary != "" {
				fmt.Fprintf(&b, "      <description>%s</description>\n", xmlEscape(it.Summary))
			}
			if it.PublishDate != nil {
				fmt.Fprintf(&b, "      <pubDate>%s</pubDate>\n", it.PublishDate.Format(time.RFC1123Z))
			}
			b.WriteString("    </item>\n")
		}
		b.WriteString("  </channel>\n")
		b.WriteString("</rss>")
		feed = b.String()
		cache.Set(rssCacheKey, feed, rssCacheTTL)
	}
	c.Header("Cache-Control", "public, max-age=600")
	writeXML(c, feed)
}

// xmlEscape RSS 是 XML 不是 HTML，标题/摘要必须按 XML 规则转义
func xmlEscape(s string) string {
	var b strings.Builder
	_ = xml.EscapeText(&b, []byte(s))
	return b.String()
}
