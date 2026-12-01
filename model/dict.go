package model

import (
	"database/sql"
	"errors"
	"time"
)

// DictType 字典类型（若依风格：先建类型再维护项）
type DictType struct {
	ID        int
	Name      string
	Type      string
	Status    int
	Remark    string
	ItemCount int
	CreatedAt time.Time
}

// DictItem 字典项；extra 存扩展参数（网盘类型=链接域名关键词，逗号分隔）
type DictItem struct {
	ID        int
	DictType  string
	Label     string
	Value     string
	Sort      int
	Status    int
	Extra     string
	Remark    string
	CreatedAt time.Time
}

// ListDictTypesPage 后台字典类型分页（含字典项计数）
func ListDictTypesPage(page, size int) ([]DictType, int, error) {
	var total int
	if err := DB.QueryRow("SELECT COUNT(*) FROM dict_type").Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := DB.Query(`SELECT t.id, t.name, t.type, t.status, t.remark, t.created_at,
		(SELECT COUNT(*) FROM dict_item i WHERE i.dict_type = t.type)
		FROM dict_type t ORDER BY t.id LIMIT ? OFFSET ?`, size, (page-1)*size)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	list := make([]DictType, 0, size)
	for rows.Next() {
		var t DictType
		var remark sql.NullString
		if err := rows.Scan(&t.ID, &t.Name, &t.Type, &t.Status, &remark, &t.CreatedAt, &t.ItemCount); err != nil {
			return nil, 0, err
		}
		t.Remark = remark.String
		list = append(list, t)
	}
	return list, total, rows.Err()
}

// GetDictType 按类型键取字典类型
func GetDictType(typ string) (*DictType, error) {
	var t DictType
	var remark sql.NullString
	err := DB.QueryRow("SELECT id, name, type, status, remark FROM dict_type WHERE type = ?", typ).
		Scan(&t.ID, &t.Name, &t.Type, &t.Status, &remark)
	if err != nil {
		return nil, err
	}
	t.Remark = remark.String
	return &t, nil
}

// GetDictTypeByID 按 ID 取字典类型
func GetDictTypeByID(id int) (*DictType, error) {
	var t DictType
	var remark sql.NullString
	err := DB.QueryRow("SELECT id, name, type, status, remark FROM dict_type WHERE id = ?", id).
		Scan(&t.ID, &t.Name, &t.Type, &t.Status, &remark)
	if err != nil {
		return nil, err
	}
	t.Remark = remark.String
	return &t, nil
}

// DictTypeExists 类型键是否已被其他记录占用（excludeID=0 时查全表）
func DictTypeExists(typ string, excludeID int) (bool, error) {
	var n int
	err := DB.QueryRow("SELECT COUNT(*) FROM dict_type WHERE type = ? AND id <> ?", typ, excludeID).Scan(&n)
	return n > 0, err
}

// CreateDictType 新建字典类型
func CreateDictType(name, typ string, status int, remark string) error {
	_, err := DB.Exec("INSERT INTO dict_type (name, type, status, remark) VALUES (?, ?, ?, ?)",
		name, typ, status, remark)
	return err
}

// UpdateDictType 更新字典类型；类型键变更时同步级联字典项的 dict_type
func UpdateDictType(id int, name, typ string, status int, remark string, oldType string) error {
	tx, err := DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec("UPDATE dict_type SET name=?, type=?, status=?, remark=? WHERE id=?",
		name, typ, status, remark, id); err != nil {
		return err
	}
	if typ != oldType {
		if _, err := tx.Exec("UPDATE dict_item SET dict_type=? WHERE dict_type=?", typ, oldType); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// DeleteDictType 删除字典类型及其全部字典项
func DeleteDictType(id int) error {
	var typ string
	if err := DB.QueryRow("SELECT type FROM dict_type WHERE id = ?", id).Scan(&typ); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}
		return err
	}
	tx, err := DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec("DELETE FROM dict_item WHERE dict_type = ?", typ); err != nil {
		return err
	}
	if _, err := tx.Exec("DELETE FROM dict_type WHERE id = ?", id); err != nil {
		return err
	}
	return tx.Commit()
}

// ListDictItemsPage 某字典类型的字典项分页（后台管理，含停用）
func ListDictItemsPage(typ string, page, size int) ([]DictItem, int, error) {
	var total int
	if err := DB.QueryRow("SELECT COUNT(*) FROM dict_item WHERE dict_type = ?", typ).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := DB.Query(`SELECT id, dict_type, label, value, sort, status, extra, remark, created_at
		FROM dict_item WHERE dict_type = ? ORDER BY sort, id LIMIT ? OFFSET ?`, typ, size, (page-1)*size)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	list := make([]DictItem, 0, size)
	for rows.Next() {
		var it DictItem
		var extra, remark sql.NullString
		if err := rows.Scan(&it.ID, &it.DictType, &it.Label, &it.Value, &it.Sort, &it.Status, &extra, &remark, &it.CreatedAt); err != nil {
			return nil, 0, err
		}
		it.Extra, it.Remark = extra.String, remark.String
		list = append(list, it)
	}
	return list, total, rows.Err()
}

// ActiveDictItems 某字典类型的启用字典项（前台使用，如网盘类型识别）
func ActiveDictItems(typ string) ([]DictItem, error) {
	rows, err := DB.Query(`SELECT value, label, extra FROM dict_item
		WHERE dict_type = ? AND status = 1 ORDER BY sort, id`, typ)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := make([]DictItem, 0)
	for rows.Next() {
		var it DictItem
		var extra sql.NullString
		if err := rows.Scan(&it.Value, &it.Label, &extra); err != nil {
			return nil, err
		}
		it.Extra = extra.String
		list = append(list, it)
	}
	return list, rows.Err()
}

// DictItemValueExists 同类型下 value 是否已被其他项占用
func DictItemValueExists(typ, value string, excludeID int) (bool, error) {
	var n int
	err := DB.QueryRow("SELECT COUNT(*) FROM dict_item WHERE dict_type = ? AND value = ? AND id <> ?",
		typ, value, excludeID).Scan(&n)
	return n > 0, err
}

// CreateDictItem 新建字典项
func CreateDictItem(typ, label, value string, sort, status int, extra, remark string) error {
	_, err := DB.Exec(`INSERT INTO dict_item (dict_type, label, value, sort, status, extra, remark)
		VALUES (?, ?, ?, ?, ?, ?, ?)`, typ, label, value, sort, status, extra, remark)
	return err
}

// UpdateDictItem 更新字典项（所属类型键不变）
func UpdateDictItem(id int, typ, label, value string, sort, status int, extra, remark string) error {
	_, err := DB.Exec(`UPDATE dict_item SET dict_type=?, label=?, value=?, sort=?, status=?, extra=?, remark=?
		WHERE id=?`, typ, label, value, sort, status, extra, remark, id)
	return err
}

// DeleteDictItem 删除字典项
func DeleteDictItem(id int) error {
	_, err := DB.Exec("DELETE FROM dict_item WHERE id = ?", id)
	return err
}
