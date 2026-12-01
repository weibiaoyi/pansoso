package model

import "database/sql"

type Category struct {
	ID             int
	Name           string
	Slug           string
	Sort           int
	SeoTitle       string
	SeoDescription string
	SeoKeywords    string
	IsHome         int // 1=首页推荐（展示在首页），0=仅导航与分类页
}

const catCols = "id, name, slug, sort, seo_title, seo_description, seo_keywords, is_home"

// AllCategories 全量分类（service 层缓存 1 小时）
func AllCategories() ([]Category, error) {
	rows, err := DB.Query("SELECT " + catCols + " FROM category ORDER BY sort, id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := make([]Category, 0, 8)
	for rows.Next() {
		var c Category
		var t, d, k sql.NullString
		if err := rows.Scan(&c.ID, &c.Name, &c.Slug, &c.Sort, &t, &d, &k, &c.IsHome); err != nil {
			return nil, err
		}
		c.SeoTitle, c.SeoDescription, c.SeoKeywords = t.String, d.String, k.String
		list = append(list, c)
	}
	return list, rows.Err()
}

// ---- 后台分类管理 ----

// AdminCategoryRow 管理端分类行（带资源计数）
type AdminCategoryRow struct {
	Category
	ResCount int
}

// AdminCategoriesPage 后台分类分页（含各分类资源数）
func AdminCategoriesPage(page, size int) ([]AdminCategoryRow, int, error) {
	var total int
	if err := DB.QueryRow("SELECT COUNT(*) FROM category").Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := DB.Query(`SELECT c.id, c.name, c.slug, c.sort, c.seo_title, c.seo_description, c.seo_keywords, c.is_home,
		(SELECT COUNT(*) FROM resource r WHERE r.category_id = c.id) AS cnt
		FROM category c ORDER BY c.sort, c.id LIMIT ? OFFSET ?`, size, (page-1)*size)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	list := make([]AdminCategoryRow, 0, size)
	for rows.Next() {
		var row AdminCategoryRow
		var t, d, k sql.NullString
		if err := rows.Scan(&row.ID, &row.Name, &row.Slug, &row.Sort, &t, &d, &k, &row.IsHome, &row.ResCount); err != nil {
			return nil, 0, err
		}
		row.SeoTitle, row.SeoDescription, row.SeoKeywords = t.String, d.String, k.String
		list = append(list, row)
	}
	return list, total, rows.Err()
}

// CategorySlugExists slug 唯一性校验（excludeID>0 时排除自身，编辑场景用）
func CategorySlugExists(slug string, excludeID int) (bool, error) {
	var n int
	err := DB.QueryRow("SELECT COUNT(*) FROM category WHERE slug = ? AND id != ?", slug, excludeID).Scan(&n)
	return n > 0, err
}

func CreateCategory(c Category) error {
	_, err := DB.Exec(`INSERT INTO category (name, slug, sort, seo_title, seo_description, seo_keywords, is_home)
		VALUES (?,?,?,?,?,?,?)`, c.Name, c.Slug, c.Sort, c.SeoTitle, c.SeoDescription, c.SeoKeywords, c.IsHome)
	return err
}

func UpdateCategory(c Category) error {
	_, err := DB.Exec(`UPDATE category SET name=?, slug=?, sort=?, seo_title=?, seo_description=?, seo_keywords=?, is_home=?
		WHERE id=?`, c.Name, c.Slug, c.Sort, c.SeoTitle, c.SeoDescription, c.SeoKeywords, c.IsHome, c.ID)
	return err
}

// ToggleCategoryHome 翻转首页推荐标记，返回翻转后的值（1=推荐）
func ToggleCategoryHome(id int) (int, error) {
	var cur int
	if err := DB.QueryRow("SELECT is_home FROM category WHERE id = ?", id).Scan(&cur); err != nil {
		return 0, err
	}
	next := 1
	if cur == 1 {
		next = 0
	}
	if _, err := DB.Exec("UPDATE category SET is_home = ? WHERE id = ?", next, id); err != nil {
		return 0, err
	}
	return next, nil
}

// CountResourcesInCategory 删除前校验：分类下资源数
func CountResourcesInCategory(id int) (int, error) {
	var n int
	err := DB.QueryRow("SELECT COUNT(*) FROM resource WHERE category_id = ?", id).Scan(&n)
	return n, err
}

func DeleteCategory(id int) error {
	_, err := DB.Exec("DELETE FROM category WHERE id = ?", id)
	return err
}
