package model

import (
	"crypto/md5"
	"database/sql"
	"fmt"
	"strings"
	"time"
)

// IngestItem 爬虫提交的单条资源契约
type IngestItem struct {
	ShareID      string       `json:"share_id"` // 网盘分享唯一标识，去重主键
	LinkURL      string       `json:"link_url"`
	LinkCode     string       `json:"link_code"`
	Title        string       `json:"title"`
	Summary      string       `json:"summary"`
	Content      string       `json:"content"`
	CategorySlug string       `json:"category_slug"`
	Tags         []string     `json:"tags"`
	PublishDate  string       `json:"publish_date"` // yyyy-mm-dd
	Source       string       `json:"source"`
	Cover        string       `json:"cover"`
	FileSize     string       `json:"file_size"`  // 资源总大小，如 "55.6MB"
	ShareUser    string       `json:"share_user"` // 分享者昵称
	Files        []IngestFile `json:"files"`      // 文件清单
	Seo          *IngestSeo   `json:"seo"`
}

// IngestFile 文件清单条目
type IngestFile struct {
	Name  string `json:"name"`
	IsDir bool   `json:"is_dir"`
	Size  string `json:"size"`
}

type IngestSeo struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Keywords    string `json:"keywords"`
}

// ItemResult 逐条提交结果（部分成功也逐条返回，便于爬虫侧补偿重试）
type ItemResult struct {
	ShareID string `json:"share_id"`
	Result  string `json:"result"` // created / updated / duplicated / error
	ID      int    `json:"id"`
	Message string `json:"message,omitempty"`
}

// TitleHash 规范化标题哈希（去空白转小写后 MD5）——去重备用键
func TitleHash(title string) string {
	h := md5.Sum([]byte(strings.ToLower(strings.Join(strings.Fields(title), ""))))
	return fmt.Sprintf("%x", h)
}

// IngestBatch 批量幂等入库：share_id 命中且链接未变 → duplicated；
// share_id 或 title_hash 命中且内容有变 → updated；均未命中 → created。
func IngestBatch(items []IngestItem, catMap map[string]int) (results []ItemResult, created, updated, duplicated, errs int, err error) {
	tx, err := DB.Begin()
	if err != nil {
		return nil, 0, 0, 0, 0, err
	}
	defer tx.Rollback() // 提交后回滚无副作用

	for _, it := range items {
		r := ItemResult{ShareID: it.ShareID}

		if strings.TrimSpace(it.Title) == "" || strings.TrimSpace(it.LinkURL) == "" {
			r.Result, r.Message = "error", "title 或 link_url 为空"
			errs++
			results = append(results, r)
			continue
		}
		catID, ok := catMap[it.CategorySlug]
		if !ok {
			r.Result, r.Message = "error", "category_slug 不存在: "+it.CategorySlug
			errs++
			results = append(results, r)
			continue
		}

		var pd sql.NullTime
		if it.PublishDate != "" {
			if t, e := time.ParseInLocation("2006-01-02", it.PublishDate, time.Local); e == nil {
				pd = sql.NullTime{Time: t, Valid: true}
			}
		}
		hash := TitleHash(it.Title)
		var seoT, seoD, seoK string
		if it.Seo != nil {
			seoT, seoD, seoK = it.Seo.Title, it.Seo.Description, it.Seo.Keywords
		}

		// 1) share_id 命中
		var id int64
		var oldLink string
		if it.ShareID != "" {
			_ = tx.QueryRow("SELECT id, link_url FROM resource WHERE share_id = ?", it.ShareID).Scan(&id, &oldLink)
		}
		// 2) 退化用 title_hash 命中（同资源换新分享链接的场景）
		if id == 0 {
			_ = tx.QueryRow("SELECT id FROM resource WHERE title_hash = ?", hash).Scan(&id)
		}

		switch {
		case id != 0 && it.ShareID != "" && oldLink == it.LinkURL:
			r.Result, r.ID = "duplicated", int(id)
			duplicated++
		case id != 0:
			_, e := tx.Exec(`UPDATE resource SET title=?, share_id=IF(?='', share_id, ?), link_url=?, link_code=?, source=?,
				category_id=?, cover=?, file_size=?, share_user=?, summary=?, content=?, publish_date=?, status=1, title_hash=?,
				seo_title=?, seo_description=?, seo_keywords=? WHERE id=?`,
				it.Title, it.ShareID, it.ShareID, it.LinkURL, it.LinkCode, it.Source, catID, it.Cover, it.FileSize,
				it.ShareUser, it.Summary, it.Content, pd, hash, seoT, seoD, seoK, id)
			if e != nil {
				r.Result, r.Message = "error", e.Error()
				errs++
			} else {
				r.Result, r.ID = "updated", int(id)
				updated++
			}
		default:
			var shareArg any
			if it.ShareID == "" {
				shareArg = nil // 空值须落 NULL，避免唯一键 '' 冲突
			} else {
				shareArg = it.ShareID
			}
			res, e := tx.Exec(`INSERT INTO resource (title, share_id, link_url, link_code, source, category_id, cover,
				file_size, share_user, summary, content, publish_date, status, title_hash, seo_title, seo_description, seo_keywords)
				VALUES (?,?,?,?,?,?,?,?,?,?,?, ?,1,?,?,?,?)`,
				it.Title, shareArg, it.LinkURL, it.LinkCode, it.Source, catID, it.Cover, it.FileSize, it.ShareUser,
				it.Summary, it.Content, pd, hash, seoT, seoD, seoK)
			if e != nil {
				r.Result, r.Message = "error", e.Error()
				errs++
			} else {
				id, _ = res.LastInsertId()
				r.Result, r.ID = "created", int(id)
				created++
			}
		}

		// 标签整组替换（仅新建/更新时）
		if id != 0 && (r.Result == "created" || r.Result == "updated") && len(it.Tags) > 0 {
			_, _ = tx.Exec("DELETE FROM resource_tag WHERE resource_id = ?", id)
			for _, tn := range it.Tags {
				tid := getOrCreateTag(tx, tn)
				if tid != 0 {
					_, _ = tx.Exec("INSERT IGNORE INTO resource_tag (resource_id, tag_id) VALUES (?, ?)", id, tid)
				}
			}
		}

		// 文件清单整组替换（仅新建/更新时）
		if id != 0 && (r.Result == "created" || r.Result == "updated") && len(it.Files) > 0 {
			ReplaceFiles(tx, int(id), it.Files)
		}
		results = append(results, r)
	}

	if err = tx.Commit(); err != nil {
		return results, created, updated, duplicated, errs, err
	}
	return results, created, updated, duplicated, errs, nil
}

func getOrCreateTag(tx *sql.Tx, name string) int64 {
	name = strings.TrimSpace(name)
	if name == "" {
		return 0
	}
	var id int64
	err := tx.QueryRow("SELECT id FROM tag WHERE name = ?", name).Scan(&id)
	if err == sql.ErrNoRows {
		res, e := tx.Exec("INSERT INTO tag (name) VALUES (?)", name)
		if e == nil {
			id, _ = res.LastInsertId()
		}
	}
	return id
}

// GetIDByShareID 供状态回写后定位缓存键
func GetIDByShareID(shareID string) int {
	var id int
	_ = DB.QueryRow("SELECT id FROM resource WHERE share_id = ?", shareID).Scan(&id)
	return id
}

// SetLinkStatus 死链状态回写（爬虫侧探测，本站只落库）
func SetLinkStatus(shareID string, status int) (int64, error) {
	res, err := DB.Exec("UPDATE resource SET status = ? WHERE share_id = ?", status, shareID)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

// ---- 提交接口日志 ----

type IngestLog struct {
	ID          int
	CreatedAt   time.Time
	Total       int
	Created     int
	Updated     int
	Duplicated  int
	Errors      int
	ErrorDetail string
}

func WriteIngestLog(total, created, updated, duplicated, errors int, detail string) {
	_, _ = DB.Exec(`INSERT INTO ingest_log (total, created, updated, duplicated, errors, error_detail)
		VALUES (?,?,?,?,?,?)`, total, created, updated, duplicated, errors, detail)
}

// ListIngestLogsPage 后台日志分页
func ListIngestLogsPage(page, size int) ([]IngestLog, int, error) {
	var total int
	if err := DB.QueryRow("SELECT COUNT(*) FROM ingest_log").Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := DB.Query(`SELECT id, created_at, total, created, updated, duplicated, errors, error_detail
		FROM ingest_log ORDER BY id DESC LIMIT ? OFFSET ?`, size, (page-1)*size)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	list := make([]IngestLog, 0, size)
	for rows.Next() {
		var l IngestLog
		var detail sql.NullString
		if err := rows.Scan(&l.ID, &l.CreatedAt, &l.Total, &l.Created, &l.Updated, &l.Duplicated, &l.Errors, &detail); err != nil {
			return nil, 0, err
		}
		l.ErrorDetail = detail.String
		list = append(list, l)
	}
	return list, total, rows.Err()
}
