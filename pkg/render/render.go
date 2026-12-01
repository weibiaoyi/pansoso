package render

import (
	"fmt"
	"html/template"
	"io/fs"
	"log"

	"github.com/gin-gonic/gin"
)

// Renderer 启动时把每页与布局/片段预解析成独立模板集，运行时零解析开销
type Renderer struct {
	sets map[string]*template.Template
}

// 站点级可选注入（百度统计/站长验证码），空值时模板不输出对应标签
var (
	baiduHM    string
	baiduVcode string
)

var pages = []string{
	"index", "category", "tag", "tags", "detail", "search", "404",
	"login", "register", "favorites", "submit", "banned",
	"admin_login", "disclaimer", "privacy",
}

// adminPages 登录后的后台页：走 admin_base 布局（侧边栏菜单），与前台 base 布局隔离
var adminPages = []string{
	"admin_resources", "admin_resource_edit", "admin_categories", "admin_tags",
	"admin_logs", "admin_feedback", "admin_banned",
	"admin_users", "admin_visits", "admin_transfers", "admin_dict", "admin_dict_data",
	"admin_password", "admin_llm", "admin_llm_batch",
}

var funcs = template.FuncMap{
	"add": func(a, b int) int { return a + b },
	"sub": func(a, b int) int { return a - b },
	// baiduHM / baiduVcode 站点级可选配置：未配置时返回空串，模板用 {{if}} 判空决定是否输出
	"baiduHM":    func() string { return baiduHM },
	"baiduVcode": func() string { return baiduVcode },
	// pages 分页页码窗口：总数 ≤7 全列；否则列出首尾页与当前页 ±1，0 表示省略号占位
	"pages": func(page, total int) []int {
		if total <= 0 {
			return nil
		}
		if total <= 7 {
			seq := make([]int, total)
			for i := range seq {
				seq[i] = i + 1
			}
			return seq
		}
		set := map[int]bool{1: true, total: true, page: true}
		if page-1 > 1 {
			set[page-1] = true
		}
		if page+1 < total {
			set[page+1] = true
		}
		out := make([]int, 0, 8)
		prev := 0
		for i := 1; i <= total; i++ {
			if !set[i] {
				continue
			}
			if prev != 0 && i-prev > 1 {
				out = append(out, 0)
			}
			out = append(out, i)
			prev = i
		}
		return out
	},
	// pageHref 后台分页链接拼接：query 为已 Encode 的筛选串（非空时含末尾 &），
	// 返回 template.URL 绕开 URL 过滤器的二次转义（参数均由 url.Values.Encode 产出，无注入面）
	"pageHref": func(base, query string, page int) template.URL {
		if query == "" {
			return template.URL(fmt.Sprintf("%s?page=%d", base, page))
		}
		return template.URL(fmt.Sprintf("%s?%spage=%d", base, query, page))
	},
}

func New(fsys fs.FS, hmKey, vcode string) *Renderer {
	baiduHM, baiduVcode = hmKey, vcode
	r := &Renderer{sets: make(map[string]*template.Template, len(pages)+len(adminPages))}
	parse := func(page, layout string) {
		t, err := template.New(page).Funcs(funcs).ParseFS(fsys,
			"templates/layout/"+layout,
			"templates/partials/*.html",
			"templates/pages/"+page+".html",
		)
		if err != nil {
			log.Fatalf("模板 %s 解析失败: %v", page, err)
		}
		r.sets[page] = t
	}
	for _, p := range pages {
		parse(p, "base.html")
	}
	for _, p := range adminPages {
		parse(p, "admin_base.html")
	}
	return r
}

// Render 渲染前台页面；404 等异常页也必须传完整数据（Seo 零值），否则模板执行报错变 500
func (r *Renderer) Render(c *gin.Context, status int, page string, data any) {
	r.exec(c, status, page, "base", data)
}

// RenderAdmin 渲染后台页面（admin_base 布局）
func (r *Renderer) RenderAdmin(c *gin.Context, status int, page string, data any) {
	r.exec(c, status, page, "admin_base", data)
}

func (r *Renderer) exec(c *gin.Context, status int, page, layout string, data any) {
	c.Status(status)
	c.Header("Content-Type", "text/html; charset=utf-8")
	if err := r.sets[page].ExecuteTemplate(c.Writer, layout, data); err != nil {
		log.Printf("渲染 %s 失败: %v", page, err)
	}
}
