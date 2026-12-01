package model

import (
	"database/sql"
	"fmt"
	"time"

	"golang.org/x/crypto/bcrypt"
)

// ---- 后台资源管理 ----

type AdminRow struct {
	ID             int
	Title          string
	Status         int
	ViewCount      int
	TransferCount  int
	CategoryID     int
	CategoryName   string
	UpdatedAt      time.Time
	SeoTitle       string
	SeoDescription string
	SeoKeywords    string
}

// SeoComplete SEO 三项是否齐备（列表列展示用）
func (r AdminRow) SeoComplete() bool {
	return r.SeoTitle != "" && r.SeoDescription != "" && r.SeoKeywords != ""
}

// SeoPartial 部分填写（有值但不齐）
func (r AdminRow) SeoPartial() bool {
	return !r.SeoComplete() && (r.SeoTitle != "" || r.SeoDescription != "" || r.SeoKeywords != "")
}

// AdminList 后台资源分页：q 标题模糊、statusFilter 状态、catFilter 分类 ID（空串=全部）
func AdminList(q, statusFilter, catFilter string, page, size int) ([]AdminRow, int, error) {
	where := "1=1"
	var args []any
	if q != "" {
		where += " AND r.title LIKE ?"
		args = append(args, "%"+q+"%")
	}
	if statusFilter == "1" || statusFilter == "0" || statusFilter == "-1" || statusFilter == "2" {
		where += " AND r.status = ?"
		args = append(args, statusFilter)
	}
	if catFilter != "" && catFilter != "0" {
		where += " AND r.category_id = ?"
		args = append(args, catFilter)
	}
	var total int
	if err := DB.QueryRow("SELECT COUNT(*) FROM resource r WHERE "+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	args = append(args, size, (page-1)*size)
	rows, err := DB.Query(`SELECT r.id, r.title, r.status, r.view_count,
		(SELECT COUNT(*) FROM resource_record rec WHERE rec.resource_id = r.id AND rec.type = 2),
		r.category_id, IFNULL(c.name, ''), r.updated_at,
		IFNULL(r.seo_title, ''), IFNULL(r.seo_description, ''), IFNULL(r.seo_keywords, '')
		FROM resource r LEFT JOIN category c ON c.id = r.category_id
		WHERE `+where+` ORDER BY r.id DESC LIMIT ? OFFSET ?`, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	list := make([]AdminRow, 0, size)
	for rows.Next() {
		var r AdminRow
		if err := rows.Scan(&r.ID, &r.Title, &r.Status, &r.ViewCount, &r.TransferCount, &r.CategoryID, &r.CategoryName, &r.UpdatedAt,
			&r.SeoTitle, &r.SeoDescription, &r.SeoKeywords); err != nil {
			return nil, 0, err
		}
		list = append(list, r)
	}
	return list, total, rows.Err()
}

// AdminGetResource 按 ID 取资源（不限状态，后台编辑用）
func AdminGetResource(id int) (*Resource, error) {
	const q = `SELECT id, title, share_id, link_url, link_code, source, category_id, cover, file_size, share_user,
		summary, content, publish_date, view_count, status, submit_user_id, seo_title, seo_description, seo_keywords,
		created_at, updated_at
		FROM resource WHERE id = ?`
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

// AdminUpdateResource 后台编辑保存（标题/链接字段/分类/摘要/内容/发布日期/状态/SEO）
func AdminUpdateResource(r *Resource) error {
	var shareArg any
	if r.ShareID == "" {
		shareArg = nil // 空值须落 NULL，避免唯一键 '' 冲突
	} else {
		shareArg = r.ShareID
	}
	_, err := DB.Exec(`UPDATE resource SET title=?, share_id=?, link_url=?, link_code=?, source=?, cover=?,
		file_size=?, share_user=?, category_id=?, summary=?, content=?, publish_date=?, status=?, title_hash=?,
		seo_title=?, seo_description=?, seo_keywords=? WHERE id=?`,
		r.Title, shareArg, r.LinkURL, r.LinkCode, r.Source, r.Cover,
		r.FileSize, r.ShareUser, r.CategoryID, r.Summary, r.Content, r.PublishDate, r.Status, TitleHash(r.Title),
		r.SeoTitle, r.SeoDescription, r.SeoKeywords, r.ID)
	return err
}

// CreateResource 后台手工新增（与爬虫 ingest 同一套 title_hash 去重键与空 share_id 落 NULL 规则）
func CreateResource(r *Resource) (int, error) {
	var shareArg any
	if r.ShareID == "" {
		shareArg = nil
	} else {
		shareArg = r.ShareID
	}
	res, err := DB.Exec(`INSERT INTO resource (title, share_id, link_url, link_code, source, category_id, cover,
		file_size, share_user, summary, content, publish_date, status, title_hash, seo_title, seo_description, seo_keywords)
		VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		r.Title, shareArg, r.LinkURL, r.LinkCode, r.Source, r.CategoryID, r.Cover,
		r.FileSize, r.ShareUser, r.Summary, r.Content, r.PublishDate, r.Status,
		TitleHash(r.Title), r.SeoTitle, r.SeoDescription, r.SeoKeywords)
	if err != nil {
		return 0, err
	}
	id, err := res.LastInsertId()
	return int(id), err
}

// ReplaceResourceTags 标签整组替换：清空旧关联 → 逐个 get-or-create → 重建关联（与爬虫 ingest 同一套建标逻辑）
func ReplaceResourceTags(resourceID int, tagNames []string) error {
	tx, err := DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec("DELETE FROM resource_tag WHERE resource_id = ?", resourceID); err != nil {
		return err
	}
	for _, tn := range tagNames {
		tid := getOrCreateTag(tx, tn)
		if tid != 0 {
			if _, err := tx.Exec("INSERT IGNORE INTO resource_tag (resource_id, tag_id) VALUES (?, ?)", resourceID, tid); err != nil {
				return err
			}
		}
	}
	return tx.Commit()
}

func SetResourceStatus(id, status int) error {
	_, err := DB.Exec("UPDATE resource SET status = ? WHERE id = ?", status, id)
	return err
}

// SetResourceCategory 列表行内修改分类
func SetResourceCategory(id, catID int) error {
	_, err := DB.Exec("UPDATE resource SET category_id = ? WHERE id = ?", catID, id)
	return err
}

func DeleteResource(id int) error {
	if _, err := DB.Exec("DELETE FROM resource_tag WHERE resource_id = ?", id); err != nil {
		return err
	}
	if _, err := DB.Exec("DELETE FROM resource_file WHERE resource_id = ?", id); err != nil {
		return err
	}
	if _, err := DB.Exec("DELETE FROM favorite WHERE resource_id = ?", id); err != nil {
		return err
	}
	_, err := DB.Exec("DELETE FROM resource WHERE id = ?", id)
	return err
}

// ---- 管理员 ----

func EnsureAdmin(user, pass string) {
	var n int
	_ = DB.QueryRow("SELECT COUNT(*) FROM admin_user").Scan(&n)
	if n > 0 {
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(pass), bcrypt.DefaultCost)
	if err != nil {
		return
	}
	_, _ = DB.Exec("INSERT INTO admin_user (username, password_hash) VALUES (?, ?)", user, string(hash))
}

func AdminLogin(user, pass string) bool {
	var hash string
	if err := DB.QueryRow("SELECT password_hash FROM admin_user WHERE username = ?", user).Scan(&hash); err != nil {
		return false
	}
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(pass)) == nil
}

// AdminChangePassword 校验旧密码后更新为新密码（bcrypt）
func AdminChangePassword(user, oldPass, newPass string) error {
	var hash string
	if err := DB.QueryRow("SELECT password_hash FROM admin_user WHERE username = ?", user).Scan(&hash); err != nil {
		return fmt.Errorf("账号不存在")
	}
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(oldPass)) != nil {
		return fmt.Errorf("旧密码错误")
	}
	newHash, err := bcrypt.GenerateFromPassword([]byte(newPass), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	_, err = DB.Exec("UPDATE admin_user SET password_hash = ? WHERE username = ?", string(newHash), user)
	return err
}

var _ = sql.ErrNoRows // 保留 database/sql 引用（scan 占位）
