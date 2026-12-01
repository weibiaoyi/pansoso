package model

import (
	"database/sql"
	"fmt"
	"strings"
)

type Tag struct {
	ID    int
	Name  string
	Count int // 关联的正常资源数（status=1）
}

// TagByName 按名称精确取标签
func TagByName(name string) (*Tag, error) {
	var t Tag
	err := DB.QueryRow("SELECT id, name FROM tag WHERE name = ?", name).Scan(&t.ID, &t.Name)
	if err != nil {
		return nil, err
	}
	return &t, nil
}

// tagListQuery 统一计数口径：只统计 status=1 资源的关联，保证数字与标签详情页条数一致
const tagListQuery = `SELECT t.id, t.name, COUNT(rt.resource_id) AS cnt
	FROM tag t
	JOIN resource_tag rt ON rt.tag_id = t.id
	JOIN resource r ON r.id = rt.resource_id AND r.status = 1
	GROUP BY t.id, t.name`

func scanTags(rows *sql.Rows) (Tag, error) {
	var t Tag
	err := rows.Scan(&t.ID, &t.Name, &t.Count)
	return t, err
}

// ListTopTags 按正常资源引用数取热门标签（首页区块/热度排行/sitemap 用）
func ListTopTags(limit int) ([]Tag, error) {
	rows, err := DB.Query(tagListQuery+" ORDER BY cnt DESC, t.id LIMIT ?", limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := make([]Tag, 0, limit)
	for rows.Next() {
		t, err := scanTags(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, t)
	}
	return list, rows.Err()
}

// ListTagsPage 全部标签分页（只含有正常资源的标签，按资源数降序）
func ListTagsPage(page, size int) ([]Tag, error) {
	rows, err := DB.Query(tagListQuery+" ORDER BY cnt DESC, t.id LIMIT ? OFFSET ?", size, (page-1)*size)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := make([]Tag, 0, size)
	for rows.Next() {
		t, err := scanTags(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, t)
	}
	return list, rows.Err()
}

// CountTags 有正常资源关联的标签总数（标签索引页 badge / 总页数）
func CountTags() int {
	var n int
	_ = DB.QueryRow(`SELECT COUNT(DISTINCT rt.tag_id) FROM resource_tag rt
		JOIN resource r ON r.id = rt.resource_id AND r.status = 1`).Scan(&n)
	return n
}

// ---- 后台标签管理 ----

// AdminTagRow 管理端标签行（计数口径为全部关联资源，含下架/死链，供运营判断清理）
type AdminTagRow struct {
	ID    int
	Name  string
	Count int
}

// AdminTagsPage 管理端标签分页（含无关联的孤儿标签，按关联数降序；orphanOnly 只看无关联）
func AdminTagsPage(q string, orphanOnly bool, page, size int) ([]AdminTagRow, int, error) {
	where := "1=1"
	var args []any
	if q != "" {
		where += " AND t.name LIKE ?"
		args = append(args, "%"+q+"%")
	}
	if orphanOnly {
		where += " AND NOT EXISTS (SELECT 1 FROM resource_tag rt WHERE rt.tag_id = t.id)"
	}
	var total int
	if err := DB.QueryRow("SELECT COUNT(*) FROM tag t WHERE "+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	args = append(args, size, (page-1)*size)
	rows, err := DB.Query(`SELECT t.id, t.name, COUNT(rt.resource_id) AS cnt
		FROM tag t LEFT JOIN resource_tag rt ON rt.tag_id = t.id
		WHERE `+where+`
		GROUP BY t.id, t.name ORDER BY cnt DESC, t.id LIMIT ? OFFSET ?`, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	list := make([]AdminTagRow, 0, size)
	for rows.Next() {
		var t AdminTagRow
		if err := rows.Scan(&t.ID, &t.Name, &t.Count); err != nil {
			return nil, 0, err
		}
		list = append(list, t)
	}
	return list, total, rows.Err()
}

// CreateTag 新建标签（唯一性校验由调用方先 TagNameExists 完成）
func CreateTag(name string) error {
	_, err := DB.Exec("INSERT INTO tag (name) VALUES (?)", name)
	return err
}

// TagSuggest 标签名输入提示：包含匹配，按关联资源数降序
func TagSuggest(q string, limit int) ([]string, error) {
	rows, err := DB.Query(`SELECT t.name, COUNT(rt.resource_id) AS cnt
		FROM tag t LEFT JOIN resource_tag rt ON rt.tag_id = t.id
		WHERE t.name LIKE ? GROUP BY t.id, t.name ORDER BY cnt DESC, t.id LIMIT ?`, "%"+q+"%", limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	names := make([]string, 0, limit)
	for rows.Next() {
		var n string
		var cnt int
		if err := rows.Scan(&n, &cnt); err != nil {
			return nil, err
		}
		names = append(names, n)
	}
	return names, rows.Err()
}

// MergeTag 把 src 标签的资源关联全部转移给名为 dstName 的已有标签，然后删除 src
func MergeTag(srcID int, dstName string) error {
	var dstID int
	if err := DB.QueryRow("SELECT id FROM tag WHERE name = ?", dstName).Scan(&dstID); err != nil {
		return fmt.Errorf("目标标签不存在：%s", dstName)
	}
	if dstID == srcID {
		return fmt.Errorf("目标标签不能是自己")
	}
	tx, err := DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`INSERT IGNORE INTO resource_tag (resource_id, tag_id)
		SELECT resource_id, ? FROM resource_tag WHERE tag_id = ?`, dstID, srcID); err != nil {
		return err
	}
	if _, err := tx.Exec("DELETE FROM resource_tag WHERE tag_id = ?", srcID); err != nil {
		return err
	}
	if _, err := tx.Exec("DELETE FROM tag WHERE id = ?", srcID); err != nil {
		return err
	}
	return tx.Commit()
}

// CountOrphanTags 无任何资源关联的孤儿标签数
func CountOrphanTags() int {
	var n int
	_ = DB.QueryRow(`SELECT COUNT(*) FROM tag t
		WHERE NOT EXISTS (SELECT 1 FROM resource_tag rt WHERE rt.tag_id = t.id)`).Scan(&n)
	return n
}

// DeleteOrphanTags 清理全部孤儿标签，返回清理数
func DeleteOrphanTags() (int64, error) {
	res, err := DB.Exec(`DELETE t FROM tag t
		WHERE NOT EXISTS (SELECT 1 FROM resource_tag rt WHERE rt.tag_id = t.id)`)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

// DeleteTagsByIDs 批量删除标签及资源关联
func DeleteTagsByIDs(ids []int) error {
	if len(ids) == 0 {
		return nil
	}
	ph := make([]string, len(ids))
	args := make([]any, len(ids))
	for i, id := range ids {
		ph[i] = "?"
		args[i] = id
	}
	in := "(" + strings.Join(ph, ",") + ")"
	tx, err := DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec("DELETE FROM resource_tag WHERE tag_id IN "+in, args...); err != nil {
		return err
	}
	if _, err := tx.Exec("DELETE FROM tag WHERE id IN "+in, args...); err != nil {
		return err
	}
	return tx.Commit()
}

// TagNameExists 重命名前唯一性校验（excludeID>0 时排除自身）
func TagNameExists(name string, excludeID int) (bool, error) {
	var n int
	err := DB.QueryRow("SELECT COUNT(*) FROM tag WHERE name = ? AND id != ?", name, excludeID).Scan(&n)
	return n > 0, err
}

func RenameTag(id int, name string) error {
	_, err := DB.Exec("UPDATE tag SET name = ? WHERE id = ?", name, id)
	return err
}

// DeleteTag 删标签并清关联
func DeleteTag(id int) error {
	if _, err := DB.Exec("DELETE FROM resource_tag WHERE tag_id = ?", id); err != nil {
		return err
	}
	_, err := DB.Exec("DELETE FROM tag WHERE id = ?", id)
	return err
}
