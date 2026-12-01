# ================================================================
# 本地（local）环境配置
# 用途：./deploy.ps1 local 时加载，设置环境变量后 go run .
# 对应当前开发机的 MySQL，一般不用改
# ================================================================

$AppVars = [ordered]@{
    "PANSOSO_DSN"          = "root:123456@tcp(127.0.0.1:3306)/pansoso?charset=utf8mb4&parseTime=true&loc=Local"
    "PANSOSO_PORT"         = "3561"
    "PANSOSO_SITE_NAME"    = "盘搜搜"
    "PANSOSO_SITE_URL"     = "http://localhost:3561"
    "PANSOSO_INGEST_TOKEN" = "dev-token-change-me"
    "PANSOSO_ADMIN_USER"   = "admin"
    "PANSOSO_ADMIN_PASS"   = "admin123"
    "TZ"                   = "Asia/Shanghai"
}

$AppPort = "3561"
