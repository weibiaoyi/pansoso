package seo

import (
	"encoding/json"
	"fmt"
	"html/template"
	"strings"

	"pansoso/model"
)

// SeoData 全站统一 SEO 数据：TDK + robots + canonical + JSON-LD
type SeoData struct {
	Title       string
	Description string
	Keywords    string
	Robots      string
	Canonical   string
	Schema      template.JS // 声明为 template.JS，避免 html/template 在 script 上下文里二次转义成字符串

	// Open Graph（社交分享卡片），仅详情页填充，零值时模板不输出
	OGTitle       string
	OGDescription string
	OGType        string
}

var siteName, siteURL string

func Configure(name, url string) {
	siteName, siteURL = name, url
}

// Home 首页：泛网盘聚合搜索定位（核心词前置，平台词完整覆盖）
func Home() SeoData {
	// WebSite + SearchAction JSON-LD：搜索框语义化（Google 有效、百度无害）
	schema, _ := json.Marshal(map[string]any{
		"@context": "https://schema.org",
		"@type":    "WebSite",
		"name":     siteName,
		"url":      siteURL,
		"potentialAction": map[string]any{
			"@type":       "SearchAction",
			"target":      siteURL + "/search?q={search_term_string}",
			"query-input": "required name=search_term_string",
		},
	})
	return SeoData{
		Title:       "网盘聚合搜索 - " + siteName + "｜夸克网盘/百度网盘/阿里云盘资源搜索引擎",
		Description: siteName + "是免费的网盘聚合搜索引擎，聚合夸克网盘、百度网盘、阿里云盘、迅雷、UC网盘等主流网盘资源，覆盖电影、电视剧、动漫、软件、学习资料等海量内容，每日持续更新，无需登录即可搜索。",
		Keywords:    "网盘搜索,网盘聚合搜索,网盘资源,夸克网盘搜索,百度网盘搜索,阿里云盘搜索,资源搜索,免费资源,学习资料," + siteName,
		Robots:      "index,follow",
		Canonical:   siteURL + "/",
		Schema:      template.JS(schema),
	}
}

// Disclaimer 免责声明页（正常收录：展示责任边界，提升站点信任度）
func Disclaimer() SeoData {
	return SeoData{
		Title:       "免责声明 - " + siteName,
		Description: siteName + "免责声明：本站为网盘资源聚合搜索引擎，不存储任何资源文件，资源版权归原作者所有，仅供学习交流使用，提供侵权投诉与删除渠道。",
		Keywords:    siteName + ",免责声明,侵权投诉",
		Robots:      "index,follow",
		Canonical:   siteURL + "/disclaimer",
	}
}

// Privacy 隐私政策页（正常收录）
func Privacy() SeoData {
	return SeoData{
		Title:       "隐私政策 - " + siteName,
		Description: siteName + "隐私政策：说明本站收集的信息范围（账号、cookie、匿名统计）、数据用途、第三方共享情况与用户数据权利，保护您的个人隐私。",
		Keywords:    siteName + ",隐私政策,用户数据保护",
		Robots:      "index,follow",
		Canonical:   siteURL + "/privacy",
	}
}

// Category 分类页：自定义优先，分页页追加「第N页」
func Category(cat *model.Category, page int) SeoData {
	title := cat.SeoTitle
	if title == "" {
		title = fmt.Sprintf("%s网盘资源免费下载 - %s", cat.Name, siteName)
	}
	if page > 1 {
		title += fmt.Sprintf(" - 第%d页", page)
	}
	desc := cat.SeoDescription
	if desc == "" {
		desc = fmt.Sprintf("最新%s网盘资源合集，%s每日更新，免费获取，持续补充。", cat.Name, siteName)
	}
	kw := cat.SeoKeywords
	if kw == "" {
		kw = cat.Name + "," + cat.Name + "资源," + cat.Name + "下载"
	}
	canonical := fmt.Sprintf("%s/category/%s", siteURL, cat.Slug)
	if page > 1 {
		canonical = fmt.Sprintf("%s/category/%s/page/%d", siteURL, cat.Slug, page)
	}
	return SeoData{Title: title, Description: desc, Keywords: kw, Robots: "index,follow", Canonical: canonical}
}

// Tag 标签聚合页（长尾流量入口）
func Tag(name string, page int) SeoData {
	title := fmt.Sprintf("%s相关网盘资源下载 - %s", name, siteName)
	if page > 1 {
		title += fmt.Sprintf(" - 第%d页", page)
	}
	canonical := fmt.Sprintf("%s/tag/%s", siteURL, name)
	if page > 1 {
		canonical = fmt.Sprintf("%s/tag/%s/page/%d", siteURL, name, page)
	}
	return SeoData{
		Title:       title,
		Description: fmt.Sprintf("%s相关的网盘资源聚合页，%s每日更新，汇集最新、最全的%s资源。", name, siteName, name),
		Keywords:    name + "," + name + "下载," + name + "资源",
		Robots:      "index,follow",
		Canonical:   canonical,
	}
}

// Tags 标签索引页（/tags，长尾导航入口）
func Tags(page int) SeoData {
	title := "热门标签大全 - " + siteName
	canonical := fmt.Sprintf("%s/tags", siteURL)
	if page > 1 {
		title = fmt.Sprintf("热门标签大全 - 第%d页 - %s", page, siteName)
		canonical = fmt.Sprintf("%s/tags/page/%d", siteURL, page)
	}
	return SeoData{
		Title:       title,
		Description: siteName + "热门标签大全，按资源数量排序并附资源计数，快速定位小说、影视、教程等各类型网盘资源聚合页。",
		Keywords:    "热门标签,标签大全,资源分类,网盘资源标签",
		Robots:      "index,follow",
		Canonical:   canonical,
	}
}

// Detail 详情页：TDK 自动生成为主力（爬虫量级数据 seo_ 字段多为空）
func Detail(r *model.Resource, catName string) SeoData {
	title := r.SeoTitle
	if title == "" {
		title = fmt.Sprintf("%s - %s", r.Title, siteName)
	} else if !strings.Contains(title, siteName) {
		// 自定义 SEO 标题补站名后缀：品牌词随长尾页累积，已含站名则不重复追加
		title += " - " + siteName
	}
	desc := r.SeoDescription
	if desc == "" {
		desc = cut(r.Summary, 120) + "，免费下载完整版。"
	}
	kw := r.SeoKeywords
	if kw == "" {
		kw = catName + "," + r.Title
	}
	canonical := fmt.Sprintf("%s/doc/%d.html", siteURL, r.ID)

	// Article JSON-LD（双线 SEO：Google 有效、百度无害）
	m := map[string]any{
		"@context":         "https://schema.org",
		"@type":            "Article",
		"headline":         r.Title,
		"description":      desc,
		"mainEntityOfPage": canonical,
		"articleSection":   catName,
	}
	if r.PublishDate != nil {
		m["datePublished"] = r.PublishDate.Format("2006-01-02")
		m["dateModified"] = r.UpdatedAt.Format("2006-01-02")
	} else {
		m["dateModified"] = r.UpdatedAt.Format("2006-01-02")
	}
	schema, _ := json.Marshal(m)

	return SeoData{
		Title:         title,
		Description:   desc,
		Keywords:      kw,
		Robots:        "index,follow",
		Canonical:     canonical,
		Schema:        template.JS(schema),
		OGTitle:       title,
		OGDescription: desc,
		OGType:        "article",
	}
}

// Search 搜索结果页：noindex,follow，避免动态搜索稀释权重
func Search(q string) SeoData {
	return SeoData{
		Title:       q + " 搜索结果 - " + siteName,
		Description: "",
		Keywords:    "",
		Robots:      "noindex,follow",
		Canonical:   siteURL + "/search",
	}
}

// NotFound 404 页也必须给完整零值数据（nil 会让模板执行报错 → 500）
func NotFound() SeoData {
	return SeoData{Title: "页面不存在 - " + siteName, Robots: "noindex,follow", Canonical: siteURL + "/404"}
}

// Admin 后台页全部 noindex
func Admin() SeoData {
	return SeoData{Title: "后台 - " + siteName, Robots: "noindex,nofollow", Canonical: siteURL + "/admin"}
}

// UserPage 前台用户页（登录/注册/收藏/投稿）全部 noindex
func UserPage(title, path string) SeoData {
	return SeoData{Title: title + " - " + siteName, Robots: "noindex,follow", Canonical: siteURL + path}
}

func cut(s string, n int) string {
	r := []rune(strings.TrimSpace(s))
	if len(r) <= n {
		return string(r)
	}
	return string(r[:n])
}
