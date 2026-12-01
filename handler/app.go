package handler

import (
	"net/http"
	"strconv"
	"sync"

	"github.com/gin-gonic/gin"

	"pansoso/config"
	"pansoso/model"
	"pansoso/pkg/render"
	"pansoso/pkg/seo"
	"pansoso/service"
)

// App 应用依赖容器（单进程；后台/用户会话存内存）
type App struct {
	cfg   *config.Config
	r     *render.Renderer
	sess  map[string]string      // 管理员会话 token -> 用户名
	usess map[string]*model.User // 前台用户会话 token -> 用户
	mu    sync.Mutex
}

func NewApp(cfg *config.Config, r *render.Renderer) *App {
	return &App{cfg: cfg, r: r, sess: map[string]string{}, usess: map[string]*model.User{}}
}

// PageData 页面渲染统一数据（SEO 槽 + 导航 + 各页字段）
type PageData struct {
	SiteName string
	Seo      seo.SeoData
	Nav      []model.Category

	// 列表页
	List       []model.ListItem
	Cat        *model.Category
	Tag        *model.Tag
	Q          string
	Page       int
	TotalPages int
	Total      int

	// 搜索页
	SearchList []model.SearchItem
	Filter     model.SearchFilter
	Pans       []model.PanOption
	Years      []int
	FQS        string // 当前筛选参数串（&开头），分页链接拼接用

	// 详情页
	Res        *model.Resource
	ResTags    []string
	Related    []model.ListItem
	Breadcrumb []Crumb
	Files      []model.FileItem // 文件清单
	Latest     []model.ListItem // 侧栏最新资源
	SameSource []model.ListItem // 同来源资源
	PanType    string           // 网盘类型（夸克网盘/百度网盘…）
	IsFav      bool             // 当前用户是否已收藏

	// 用户态（全站 header 显示 + 用户页表单反馈）
	User string // 已登录用户名，空为未登录
	Next string // 登录后回跳地址
	Msg  string // 一次性成功提示
	Err  string // 表单错误提示

	// 首页
	Blocks    []service.CategoryBlock
	Hot       []model.ListItem
	Tags      []model.Tag
	HotSearch []model.Tag // 搜索框下方热门搜索直达（取 Tags 前 10，点击进 /search）

	// 标签索引页（/tags）
	TagList []model.Tag // 全部标签（当前页）
	TopTags []model.Tag // 热度排行 Top N
}

// Crumb 面包屑
type Crumb struct {
	Name string
	URL  string
}

// pageParam 分页解析：默认第 1 页，封顶 500 页（超出按 404，规避深分页与无意义收录）
func pageParam(c *gin.Context) (int, bool) {
	p := c.Param("page")
	if p == "" {
		p = c.Query("page")
	}
	if p == "" {
		return 1, true
	}
	n, err := strconv.Atoi(p)
	if err != nil || n < 1 {
		return 1, true
	}
	if n > 500 {
		return 0, false
	}
	return n, true
}

func nav() []model.Category {
	cats, _ := service.CategoriesAll()
	return cats
}

// homeNav 首页 chips：仅展示首页推荐分类（导航与投稿下拉仍用全量 nav）
func homeNav() []model.Category {
	cats, _ := service.CategoriesAll()
	list := make([]model.Category, 0, len(cats))
	for _, c := range cats {
		if c.IsHome == 1 {
			list = append(list, c)
		}
	}
	return list
}

// NotFound 404 统一出口：必须传完整零值数据（原方案传 nil 会变 500 的教训）
func (a *App) NotFound(c *gin.Context) {
	a.r.Render(c, http.StatusNotFound, "404", PageData{
		SiteName: a.cfg.SiteName,
		Seo:      seo.NotFound(),
		Nav:      nav(),
		User:     a.userName(c),
	})
}
