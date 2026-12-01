package config

import "os"

// Config 全部配置走环境变量覆盖 + 默认值（默认值仅适配本地开发库，生产务必通过环境变量注入）
type Config struct {
	DSN         string // MySQL 连接串
	Port        string
	SiteName    string
	SiteURL     string // 含协议，用于 canonical / sitemap / robots
	IngestToken string // 爬虫提交接口共享 token
	AdminUser   string
	AdminPass   string
	BaiduHM     string // 百度统计 hm.js 站点 ID，空=不加载统计脚本
	BaiduVcode  string // 百度站长平台站点验证码（codeva-xxx），空=不输出验证 meta
}

func Load() *Config {
	return &Config{
		DSN:         getenv("PANSOSO_DSN", "root:123456@tcp(127.0.0.1:3306)/pansoso?charset=utf8mb4&parseTime=true&loc=Local"),
		Port:        getenv("PANSOSO_PORT", "3561"),
		SiteName:    getenv("PANSOSO_SITE_NAME", "盘搜搜"),
		SiteURL:     getenv("PANSOSO_SITE_URL", "http://localhost:3561"),
		IngestToken: getenv("PANSOSO_INGEST_TOKEN", "dev-token-change-me"),
		AdminUser:   getenv("PANSOSO_ADMIN_USER", "admin"),
		AdminPass:   getenv("PANSOSO_ADMIN_PASS", "admin123"),
		BaiduHM:     getenv("PANSOSO_BAIDU_HM", ""),
		BaiduVcode:  getenv("PANSOSO_BAIDU_VCODE", ""),
	}
}

func getenv(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
