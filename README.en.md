# pansoso

> Self-developed cloud-drive resource aggregation & search site — Go + Gin + MySQL monolithic SSR, external crawler, SEO-first, single-binary deployment.

**Live demo: <https://pansoso.itptg.com/>**

The demo runs exactly the same code as this repository, with real resources continuously ingested by an external crawler. Feel free to search, browse detail pages, and register to try favorites and submissions.

## Highlights

- **External-crawler architecture**: this site only does rendering, search, a lightweight admin panel, and an authenticated ingest API. Crawling, dedup, and dead-link detection live in a separate crawler project.
- **Chinese full-text search** backed by MySQL 8 ngram indexes, with filters by category / drive type / year.
- **SEO engineering**: static-looking `.html` URLs, per-page TDK auto-generation, canonical, JSON-LD, sharded sitemap, robots.txt, optional Baidu Analytics injection.
- **User system**: register / login (cookie + session), favorites, feedback, submissions (pending review by default).
- **Hidden admin panel** at `/admin`: resource moderation, categories, tags, dictionary, banned words, ingest logs, visit/transfer stats, optional LLM-powered SEO field generation (OpenAI-compatible API).
- **Single-binary deployment**: templates and static assets are embedded via `go:embed`; cross-compile with CGO disabled — no Go toolchain needed on the server (~21MB binary).

## Quick Start

Requirements: Go 1.26+, MySQL 8.x.

```sql
CREATE DATABASE pansoso DEFAULT CHARSET utf8mb4;
-- then import sql/schema.sql (full schema); sql/pansoso.sql adds 10 demo rows (optional)
```

```powershell
# Windows: double-click deploy\本地启动.bat, or:
.\deploy\deploy.ps1 local
```

Default address http://localhost:3561, admin panel at `/admin` (default `admin` / `admin123` — override via env vars in production).

All configuration is via environment variables (`PANSOSO_DSN`, `PANSOSO_PORT`, `PANSOSO_SITE_URL`, `PANSOSO_INGEST_TOKEN`, `PANSOSO_ADMIN_USER/PASS`, `PANSOSO_BAIDU_HM`, `PANSOSO_BAIDU_VCODE`, ...). See the configuration table in [README.md](README.md) for details.

## Crawler API

```
POST /api/ingest        # batch submit 1~100 items, X-Token auth, idempotent dedup by share_id/title_hash
POST /api/link-status   # dead-link write-back
```

Request/response field reference is documented in [README.md](README.md#爬虫数据对接).

## License

[Apache License 2.0](LICENSE)
