package model

import (
	"database/sql"
	"log"
	"strings"
	"time"
)

type Resource struct {
	ID             int
	Title          string
	ShareID        string
	LinkURL        string
	LinkCode       string
	Source         string
	CategoryID     int
	Cover          string
	FileSize       string
	ShareUser      string
	Summary        string
	Content        string
	PublishDate    *time.Time
	ViewCount      int
	Status         int // 1正常 0下架 -1死链 2待审核
	SubmitUserID   int // 0=爬虫提交，>0=用户投稿
	SeoTitle       string
	SeoDescription string
	SeoKeywords    string
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

// ListItem 列表/卡片所需最小字段。全站禁止 SELECT *，只取模板用到的列
type ListItem struct {
	ID          int
	Title       string
	Cover       string
	Summary     string
	PublishDate *time.Time
	ViewCount   int
}

const listCols = "id, title, cover, summary, publish_date, view_count"

func scanList(rows *sql.Rows) ([]ListItem, error) {
	list := make([]ListItem, 0, 20)
	for rows.Next() {
		var it ListItem
		var cover, summary sql.NullString
		var pd sql.NullTime
		if err := rows.Scan(&it.ID, &it.Title, &cover, &summary, &pd, &it.ViewCount); err != nil {
			return nil, err
		}
		it.Cover, it.Summary = cover.String, summary.String
		if pd.Valid {
			it.PublishDate = &pd.Time
		}
		list = append(list, it)
	}
	return list, rows.Err()
}

// GetResource 按 ID 取正常状态资源详情
func GetResource(id int) (*Resource, error) {
	const q = `SELECT id, title, share_id, link_url, link_code, source, category_id, cover, file_size, share_user,
		summary, content, publish_date, view_count, status, submit_user_id, seo_title, seo_description, seo_keywords,
		created_at, updated_at
		FROM resource WHERE id = ? AND status = 1`
	row := DB.QueryRow(q, id)
	var r Resource
	var shareID, linkURL, linkCode, source, cover, fileSize, shareUser, summary, content, seoT, seoD, seoK sql.NullString
	var pd sql.NullTime
	if err := row.Scan(&r.ID, &r.Title, &shareID, &linkURL, &linkCode, &source, &r.CategoryID, &cover, &fileSize,
		&shareUser, &summary, &content, &pd, &r.ViewCount, &r.Status, &r.SubmitUserID, &seoT, &seoD, &seoK,
		&r.CreatedAt, &r.UpdatedAt); err != nil {
		return nil, err
	}
	r.ShareID, r.LinkURL, r.LinkCode, r.Source = shareID.String, linkURL.String, linkCode.String, source.String
	r.Cover, r.FileSize, r.ShareUser = cover.String, fileSize.String, shareUser.String
	r.Summary, r.Content = summary.String, content.String
	r.SeoTitle, r.SeoDescription, r.SeoKeywords = seoT.String, seoD.String, seoK.String
	if pd.Valid {
		r.PublishDate = &pd.Time
	}
	return &r, nil
}

// ListByCategory 分类分页（走 idx_cat_status_date 索引）
func ListByCategory(catID, page, size int) ([]ListItem, int, error) {
	offset := (page - 1) * size
	rows, err := DB.Query(`SELECT `+listCols+` FROM resource
		WHERE status = 1 AND category_id = ? ORDER BY publish_date DESC, id DESC LIMIT ? OFFSET ?`, catID, size, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	list, err := scanList(rows)
	if err != nil {
		return nil, 0, err
	}
	var total int
	if err := DB.QueryRow("SELECT COUNT(*) FROM resource WHERE status = 1 AND category_id = ?", catID).Scan(&total); err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

// ListByTag 标签聚合分页
func ListByTag(tagID, page, size int) ([]ListItem, int, error) {
	offset := (page - 1) * size
	rows, err := DB.Query(`SELECT r.id, r.title, r.cover, r.summary, r.publish_date, r.view_count
		FROM resource r JOIN resource_tag rt ON rt.resource_id = r.id
		WHERE rt.tag_id = ? AND r.status = 1 ORDER BY r.publish_date DESC, r.id DESC LIMIT ? OFFSET ?`, tagID, size, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	list, err := scanList(rows)
	if err != nil {
		return nil, 0, err
	}
	var total int
	if err := DB.QueryRow(`SELECT COUNT(*) FROM resource r
		JOIN resource_tag rt ON rt.resource_id = r.id WHERE rt.tag_id = ? AND r.status = 1`, tagID).Scan(&total); err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

// SearchItem 搜索结果卡片字段（含盘类型/大小/分享人/标签/文件预览）
type SearchItem struct {
	ID          int
	Title       string
	Summary     string
	FileSize    string
	ShareUser   string
	LinkURL     string
	PublishDate *time.Time
	ViewCount   int
	PanType     string     // handler 层由 LinkURL 推导
	Tags        []string   // 卡片展示截前 3 个
	Files       []FileItem // 卡片展示截前 2 个
}

// SearchFilter 搜索页筛选条件（零值=不限）
type SearchFilter struct {
	Sort  string // ""=相关度优先 "new"=最新发布
	Pan   string // 网盘类型键（PanOptions）
	Days  int    // 分享时间范围（天）
	Year  int    // 分享年份
	Exact bool   // 精确匹配（BOOLEAN 短语）
}

// PanOption 网盘类型筛选下拉项（数据由字典 pan_type 提供，service 层装配）
type PanOption struct {
	Key  string
	Name string
}

// Search ngram 全文搜索：默认自然语言相关性排序，支持筛选叠加（前置 status=1 减少扫描行）
// panDomains 为字典解析出的网盘域名关键词（搜索结果按网盘类型过滤），空切片=不过滤
func Search(q string, f SearchFilter, panDomains []string, page, size int) ([]SearchItem, int, error) {
	mode := "IN NATURAL LANGUAGE MODE"
	against := q
	if f.Exact { // 精确匹配走 BOOLEAN 短语；剥内嵌引号防语法破坏
		mode = "IN BOOLEAN MODE"
		against = `"` + strings.ReplaceAll(q, `"`, "") + `"`
	}
	where := "status = 1 AND MATCH(title, summary) AGAINST(? " + mode + ")"
	whereArgs := []any{against}
	if len(panDomains) > 0 {
		ors := make([]string, 0, len(panDomains))
		for _, p := range panDomains {
			ors = append(ors, "link_url LIKE ?")
			whereArgs = append(whereArgs, "%"+p+"%")
		}
		where += " AND (" + strings.Join(ors, " OR ") + ")"
	}
	if f.Days > 0 {
		where += " AND publish_date >= DATE_SUB(CURDATE(), INTERVAL ? DAY)"
		whereArgs = append(whereArgs, f.Days)
	}
	if f.Year > 0 {
		where += " AND YEAR(publish_date) = ?"
		whereArgs = append(whereArgs, f.Year)
	}
	order := "score DESC, id DESC"
	if f.Sort == "new" {
		order = "publish_date DESC, id DESC"
	}
	offset := (page - 1) * size
	rows, err := DB.Query(`SELECT id, title, summary, file_size, share_user, link_url, publish_date, view_count,
		MATCH(title, summary) AGAINST(? `+mode+`) AS score
		FROM resource WHERE `+where+` ORDER BY `+order+` LIMIT ? OFFSET ?`,
		append(append([]any{against}, whereArgs...), size, offset)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	list := make([]SearchItem, 0, size)
	for rows.Next() {
		var it SearchItem
		var summary, fileSize, shareUser, linkURL sql.NullString
		var pd sql.NullTime
		var score float64
		if err := rows.Scan(&it.ID, &it.Title, &summary, &fileSize, &shareUser, &linkURL, &pd, &it.ViewCount, &score); err != nil {
			return nil, 0, err
		}
		it.Summary, it.FileSize, it.ShareUser, it.LinkURL = summary.String, fileSize.String, shareUser.String, linkURL.String
		if pd.Valid {
			it.PublishDate = &pd.Time
		}
		list = append(list, it)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	var total int
	if err := DB.QueryRow(`SELECT COUNT(*) FROM resource WHERE `+where, whereArgs...).Scan(&total); err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

// SearchTags 批量取搜索结果标签（卡片展示每条截前 3 个）
func SearchTags(ids []int) map[int][]string {
	res := make(map[int][]string, len(ids))
	if len(ids) == 0 {
		return res
	}
	args := make([]any, len(ids))
	ph := make([]string, len(ids))
	for i, id := range ids {
		args[i] = id
		ph[i] = "?"
	}
	rows, err := DB.Query(`SELECT rt.resource_id, t.name FROM resource_tag rt
		JOIN tag t ON t.id = rt.tag_id WHERE rt.resource_id IN (`+strings.Join(ph, ",")+`)
		ORDER BY rt.resource_id, t.id`, args...)
	if err != nil {
		return res
	}
	defer rows.Close()
	for rows.Next() {
		var rid int
		var name string
		if err := rows.Scan(&rid, &name); err != nil {
			break
		}
		if len(res[rid]) < 3 {
			res[rid] = append(res[rid], name)
		}
	}
	return res
}

// SearchFiles 批量取搜索结果文件预览（每条截前 2 个）
func SearchFiles(ids []int) map[int][]FileItem {
	res := make(map[int][]FileItem, len(ids))
	if len(ids) == 0 {
		return res
	}
	args := make([]any, len(ids))
	ph := make([]string, len(ids))
	for i, id := range ids {
		args[i] = id
		ph[i] = "?"
	}
	rows, err := DB.Query(`SELECT resource_id, name, is_dir, size FROM resource_file
		WHERE resource_id IN (`+strings.Join(ph, ",")+`) ORDER BY resource_id, sort, id`, args...)
	if err != nil {
		return res
	}
	defer rows.Close()
	for rows.Next() {
		var rid int
		var f FileItem
		var isDir int
		var size sql.NullString
		if err := rows.Scan(&rid, &f.Name, &isDir, &size); err != nil {
			break
		}
		f.IsDir = isDir == 1
		f.Size = size.String
		if len(res[rid]) < 2 {
			res[rid] = append(res[rid], f)
		}
	}
	return res
}

// LatestByCategory 分类最新 N 条（首页分块）
func LatestByCategory(catID, limit int) ([]ListItem, error) {
	rows, err := DB.Query(`SELECT `+listCols+` FROM resource
		WHERE status = 1 AND category_id = ? ORDER BY publish_date DESC, id DESC LIMIT ?`, catID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanList(rows)
}

// ListHot 热门榜（首页/侧栏高频调用，service 层缓存 10 分钟）
func ListHot(limit int) ([]ListItem, error) {
	rows, err := DB.Query(`SELECT `+listCols+` FROM resource
		WHERE status = 1 ORDER BY view_count DESC, id DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanList(rows)
}

// Related 同分类相关推荐（详情页底部内链）
func Related(catID, excludeID, limit int) ([]ListItem, error) {
	rows, err := DB.Query(`SELECT `+listCols+` FROM resource
		WHERE status = 1 AND category_id = ? AND id <> ? ORDER BY publish_date DESC, id DESC LIMIT ?`, catID, excludeID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanList(rows)
}

// ListBySource 同来源渠道推荐（详情页侧栏「同来源资源」）
func ListBySource(source string, excludeID, limit int) ([]ListItem, error) {
	if source == "" {
		return nil, nil
	}
	rows, err := DB.Query(`SELECT `+listCols+` FROM resource
		WHERE status = 1 AND source = ? AND id <> ? ORDER BY publish_date DESC, id DESC LIMIT ?`, source, excludeID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanList(rows)
}

// ListLatest 最新入库（详情页侧栏「最新资源」）
func ListLatest(limit int) ([]ListItem, error) {
	rows, err := DB.Query(`SELECT `+listCols+` FROM resource
		WHERE status = 1 ORDER BY id DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanList(rows)
}

// IncView 浏览计数：读走缓存、写直通（主键单行更新，代价极小，避免缓存与计数错配）
func IncView(id int) {
	if _, err := DB.Exec("UPDATE resource SET view_count = view_count + 1 WHERE id = ?", id); err != nil {
		log.Printf("IncView(%d) 失败: %v", id, err)
	}
}

func CountResources() int {
	var n int
	_ = DB.QueryRow("SELECT COUNT(*) FROM resource WHERE status = 1").Scan(&n)
	return n
}

type SitemapRow struct {
	ID        int
	UpdatedAt time.Time
}

// SitemapMeta 已发布资源总数 + 最大更新时间（sitemap index 计算 shard 数与 lastmod）
func SitemapMeta() (count int, lastmod time.Time, ok bool) {
	var t sql.NullTime
	if err := DB.QueryRow("SELECT COUNT(*), MAX(updated_at) FROM resource WHERE status = 1").Scan(&count, &t); err != nil || !t.Valid {
		return count, time.Time{}, false
	}
	return count, t.Time, true
}

// SitemapRows sitemap 分片（每片 ≤10000 URL）
func SitemapRows(offset, limit int) ([]SitemapRow, error) {
	rows, err := DB.Query("SELECT id, updated_at FROM resource WHERE status = 1 ORDER BY id LIMIT ? OFFSET ?", limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := make([]SitemapRow, 0, limit)
	for rows.Next() {
		var r SitemapRow
		if err := rows.Scan(&r.ID, &r.UpdatedAt); err != nil {
			return nil, err
		}
		list = append(list, r)
	}
	return list, rows.Err()
}

// ResourceTagNames 详情页展示标签
func ResourceTagNames(id int) ([]string, error) {
	rows, err := DB.Query(`SELECT t.name FROM tag t JOIN resource_tag rt ON rt.tag_id = t.id
		WHERE rt.resource_id = ? ORDER BY t.id`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	names := make([]string, 0, 4)
	for rows.Next() {
		var n string
		if err := rows.Scan(&n); err != nil {
			return nil, err
		}
		names = append(names, n)
	}
	return names, rows.Err()
}
