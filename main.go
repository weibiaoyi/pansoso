// 盘搜搜：爬虫外置的网盘资源聚合展示站（Go + Gin + MySQL SSR 单体）
package main

import (
	"embed"
	"io/fs"
	"log"
	"net/http"

	"pansoso/config"
	"pansoso/handler"
	"pansoso/model"
	"pansoso/pkg/render"
	"pansoso/pkg/seo"
	"pansoso/router"
)

//go:embed templates
var templateFS embed.FS

//go:embed static
var staticFS embed.FS

func main() {
	cfg := config.Load()

	model.InitDB(cfg.DSN)
	model.EnsureAdmin(cfg.AdminUser, cfg.AdminPass)
	seo.Configure(cfg.SiteName, cfg.SiteURL)

	r := render.New(templateFS, cfg.BaiduHM, cfg.BaiduVcode)
	app := handler.NewApp(cfg, r)

	static, err := fs.Sub(staticFS, "static")
	if err != nil {
		log.Fatalf("静态资源嵌入失败: %v", err)
	}

	engine := router.Setup(app, http.FS(static))
	log.Printf("%s 启动: http://localhost:%s", cfg.SiteName, cfg.Port)
	if err := engine.Run(":" + cfg.Port); err != nil {
		log.Fatal(err)
	}
}
