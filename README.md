# 盘搜搜 pansoso

> 自研的网盘资源聚合搜索站 —— Go + Gin + MySQL 单体 SSR 架构，爬虫外置，SEO 优先，单二进制部署。

**在线体验：<https://pansoso.itptg.com/>**

演示站点即生产同款代码运行，数据为爬虫实时提交的真实资源，可直接搜索、浏览详情、注册体验收藏与投稿功能。

---

## 项目简介

盘搜搜是一个「展示 + 查询 + 轻量后台 + 数据提交接口」四位一体的网盘资源聚合站。项目本身**不做采集**：抓取、去重初筛、死链巡检全部由独立的爬虫项目完成，通过带鉴权的 HTTP 接口把数据推入本站。这种「爬虫外置」的架构让本站保持极小的资源占用（单二进制 + 一个 MySQL），可以稳定跑在低配 VPS 上。

整体完全自主研发，代码分层清晰、无多余依赖，适合作为以下场景的参考实现：

- 网盘资源 / 内容聚合类站点的完整前后端
- Go `html/template` + `embed` 内嵌资源的单二进制部署方案
- MySQL `ngram` 全文索引驱动的中文搜索
- 面向百度 + Google 双线的 SEO 工程落地（伪静态、canonical、TDK 自动生成、JSON-LD、分片 sitemap）

## 核心特性

**前台**

- 资源搜索：MySQL 8 ngram 全文索引，支持关键词 + 分类 + 网盘来源 + 年份组合筛选
- 分类页 / 标签页 / 标签索引页，全部伪静态化并带独立分页
- 资源详情页：网盘类型自动识别（按域名规则识别夸克、百度、阿里、123、移动等 9 种网盘并展示对应徽章）、文件清单、分享者、二维码转存、相关资源推荐
- 用户系统：注册 / 登录（cookie + session），登录后可收藏、反馈、投稿
- 投稿默认进入「待审核」状态，后台人工审核通过后才对外展示
- 屏蔽词查询入口，内置滑块验证码防机器
- 亮 / 暗双主题切换，localStorage 持久化，刷新无闪烁

**SEO**

- 详情页 `/doc/:id` `.html` 伪静态后缀，全站 URL 层级 ≤ 2
- 每页独立 TDK（自定义优先、规则自动生成兜底）+ canonical + JSON-LD 结构化数据
- 分片式 `sitemap.xml`（每片 ≤ 10000 URL）+ `robots.txt` 动态生成
- 搜索页 `noindex`，死链与下架资源自动移出 sitemap
- 可选注入百度统计与百度站长验证码（环境变量配置，未配置则不输出）

**后台（入口隐藏，仅 `/admin` 可达）**

- 资源管理：搜索 / 分类 / 状态筛选，编辑，上下架，死链清理，投稿审核
- 分类、标签（含同义合并、孤儿清理）、字典管理
- 屏蔽词管理、用户管理（禁用强制下线）、反馈处理
- 接口日志：爬虫提交量 / 去重命中 / 错误明细，是验证爬虫是否正常的唯一窗口
- 访问量 / 转存量记录报表
- 可选接入大模型（兼容 OpenAI 接口，默认适配硅基流动）：单条或批量生成 SEO 三字段、分类建议，批量任务异步执行 + 进度轮询

**爬虫对接接口**

- `POST /api/ingest`：批量提交资源（1~100 条/次），`share_id` + `title_hash` 双键幂等去重，逐条返回结果便于爬虫补偿重试
- `POST /api/link-status`：死链状态回写，自动清缓存
- 均使用 `X-Token` 请求头鉴权，常量时间比较防时序攻击

## 技术栈

| 组件 | 选型 |
| --- | --- |
| 语言 / Web 框架 | Go 1.26 / Gin（Release 模式，仅保留 Recovery） |
| 数据库 | MySQL 8.x（InnoDB + ngram 全文索引） |
| 模板 | `html/template`，`embed` 内嵌进二进制，启动时预解析 |
| 缓存 | `go-cache` 内存缓存（分类 / 热榜 / 详情分层 TTL） |
| 密码 | `golang.org/x/crypto` bcrypt 单向加密 |
| 部署形态 | CGO 关闭交叉编译，单个静态二进制（约 21MB），无需服务器安装 Go |

## 目录结构

```
pansoso/
├── main.go               # 入口：embed 模板/静态资源，初始化 DB 与管理员
├── config/               # 环境变量配置装载
├── router/               # 全站路由表
├── handler/              # 请求处理（页面渲染 / 表单 / API）
├── service/              # 业务逻辑（搜索、ingest、LLM、缓存读写）
├── model/                # 数据库表映射与查询
├── pkg/
│   ├── render/           # 模板预解析渲染器
│   ├── seo/              # TDK / canonical / JSON-LD / sitemap 生成
│   ├── cache/            # go-cache 封装
│   └── captcha/          # 滑块验证码
├── sql/
│   ├── schema.sql        # 全量建表（新库直接导入）
│   ├── pansoso.sql       # 演示数据（10 条示例资源，可选）
│   └── migrate_v*.sql    # 历次增量迁移（老库按序执行）
├── templates/            # layout / pages / partials 三段式模板
├── static/               # CSS / JS（同样内嵌进二进制）
└── deploy/               # 本地启动、打包、发布、迁移 PowerShell 脚本
```

## 快速开始

### 环境要求

- Go 1.26+
- MySQL 8.x（需要 ngram 全文索引，5.7 以下不支持）

### 1. 建库导入

```sql
CREATE DATABASE pansoso DEFAULT CHARSET utf8mb4;
```

然后把 [sql/schema.sql](sql/schema.sql) 导入该库（Navicat / mysql CLI / 1Panel 数据库界面均可）。想要 10 条演示数据，再导入 [sql/pansoso.sql](sql/pansoso.sql)。

已有旧库升级：按版本顺序执行 `sql/migrate_v*.sql`（均为 `CREATE TABLE IF NOT EXISTS`，可重复执行）。

### 2. 启动

Windows 直接双击 `deploy\本地启动.bat`；或命令行：

```powershell
.\deploy\deploy.ps1 local
```

脚本会加载 `deploy/env.local.ps1` 中的环境变量并 `go run .`。默认地址 **http://localhost:3561**。

### 3. 进入后台

后台入口**不设在任何导航链接里**，直接访问 `/admin`，未登录自动跳转登录页。首次启动会按环境变量自动创建管理员，默认账号：

```
用户名：admin
密码：  admin123
```

> 生产环境务必通过 `PANSOSO_ADMIN_USER` / `PANSOSO_ADMIN_PASS` 覆盖默认值。

## 配置说明

全部配置走环境变量（默认值仅适配本地开发），见 [config/config.go](config/config.go)：

| 环境变量 | 默认值 | 说明 |
| --- | --- | --- |
| `PANSOSO_DSN` | `root:123456@tcp(127.0.0.1:3306)/pansoso?charset=utf8mb4&parseTime=true&loc=Local` | MySQL 连接串 |
| `PANSOSO_PORT` | `3561` | 监听端口（生产建议 8080 + Nginx 反代） |
| `PANSOSO_SITE_NAME` | `盘搜搜` | 站点名（用于 TDK、标题、JSON-LD） |
| `PANSOSO_SITE_URL` | `http://localhost:3561` | 站点正式地址（影响 canonical / sitemap / robots） |
| `PANSOSO_INGEST_TOKEN` | `dev-token-change-me` | 爬虫提交接口共享密钥，**生产必改** |
| `PANSOSO_ADMIN_USER` | `admin` | 后台管理员账号，首次启动自动创建 |
| `PANSOSO_ADMIN_PASS` | `admin123` | 后台管理员密码，**生产必改** |
| `PANSOSO_BAIDU_HM` | 空 | 百度统计 hm.js 站点 ID，留空不加载统计脚本 |
| `PANSOSO_BAIDU_VCODE` | 空 | 百度站长平台验证码（`codeva-xxx`），留空不输出 meta |
| `TZ` | 系统时区 | 建议容器部署时显式设为 `Asia/Shanghai` |

本地开发改 `deploy/env.local.ps1` 即可；线上环境变量在部署面板（如 1Panel 运行环境）中填写，**任何密钥都不进代码仓库**。

## 爬虫数据对接

### 提交资源

```
POST /api/ingest
Header: X-Token: <PANSOSO_INGEST_TOKEN 的值>
Content-Type: application/json
```

```json
{
  "items": [
    {
      "share_id": "唯一标识，幂等去重主键",
      "link_url": "https://pan.quark.cn/s/xxxx",
      "link_code": "提取码，可空",
      "title": "资源标题（必填）",
      "summary": "摘要",
      "content": "详细介绍",
      "category_slug": "分类别名，如 chuzhong",
      "tags": ["标签1", "标签2"],
      "publish_date": "2026-11-27",
      "source": "来源渠道",
      "cover": "封面图URL，可空",
      "file_size": "55.6MB",
      "share_user": "分享者昵称",
      "files": [
        { "name": "xxx.pdf", "is_dir": false, "size": "12.3MB" }
      ],
      "seo": { "title": "", "description": "", "keywords": "" }
    }
  ]
}
```

去重规则（逐条返回，便于爬虫补偿重试）：

- `share_id` 命中且链接未变 → `duplicated`
- `share_id` 或规范化标题哈希命中且内容有变 → `updated`
- 均未命中 → `created`

### 死链回写

```
POST /api/link-status
Header: X-Token: <同上>
```

```json
{ "items": [ { "share_id": "xxx", "status": -1 } ] }
```

## 生产部署

推荐「本地交叉编译 + 单二进制上传」的方式，服务器**无需安装 Go**：

```powershell
# Windows 上一键打包 linux/amd64 静态二进制（模板与静态资源全部内嵌）
.\deploy\deploy.ps1 build
```

产物为根目录 `pansoso-linux`，上传服务器赋权 `755` 后运行即可。也可用 `deploy\打包上线.bat`。

以 1Panel 的 Go 运行环境为例，三个常见坑：

1. 运行环境默认启动命令是 `go run main.go`，部署预编译二进制必须改成 `./pansoso-linux`，否则报找不到 main.go
2. MySQL 与 Go 运行环境是不同容器时，必须加入同一 Docker 网络，DSN 里的数据库地址写**容器名**（如 `1Panel-mysql-xxx`），写 `127.0.0.1` 必然连接被拒
3. 环境变量在运行环境的面板界面里配置（可先跑 `.\deploy\deploy.ps1 prod -ShowEnv` 打印出待填清单）

功能升级涉及新表时，先执行对应 `sql/migrate_v*.sql` 再发布新版二进制。

## 页面路由总览

| 路由 | 说明 |
| --- | --- |
| `/` | 首页（分类区块 + 热榜 + 热门标签） |
| `/category/:slug` `/category/:slug/page/:n` | 分类列表页 |
| `/tag/:name` `/tags` | 标签聚合页 / 标签索引 |
| `/doc/:id` | 资源详情页（伪静态 `.html`） |
| `/search` | 搜索结果页（noindex） |
| `/login` `/register` `/favorites` `/submit` | 用户相关 |
| `/disclaimer` `/privacy` `/banned` | 免责声明 / 隐私政策 / 屏蔽词查询 |
| `/sitemap.xml` `/sitemap/:n` `/robots.txt` | SEO 基建 |
| `/go/:id` | 进入网盘跳转（带打点） |
| `/admin` | 后台（隐藏入口） |
| `/api/ingest` `/api/link-status` `/api/transfer/:id` | API |

## 安全设计

- 后台入口不暴露在任何页面链接中，仅可通过路由地址访问
- 爬虫接口 `X-Token` 常量时间比较鉴权，单批 ≤ 100 条
- 用户密码 bcrypt 单向加密；登录回跳仅允许站内相对路径，防开放重定向
- 投稿默认待审核，防止 UGC 滥用；屏蔽词覆盖标题/摘要/内容命中即拦截

## 开源协议

[Apache License 2.0](LICENSE)
