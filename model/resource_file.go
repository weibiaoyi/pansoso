package model

import "database/sql"

// FileItem 文件清单条目
type FileItem struct {
	ID         int
	ResourceID int
	Name       string
	IsDir      bool
	Size       string
}

// FilesByResource 取资源文件清单（按 sort 排序）
func FilesByResource(resourceID int) ([]FileItem, error) {
	rows, err := DB.Query(`SELECT id, resource_id, name, is_dir, size FROM resource_file
		WHERE resource_id = ? ORDER BY sort, id`, resourceID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := make([]FileItem, 0, 8)
	for rows.Next() {
		var f FileItem
		var isDir int
		var size sql.NullString
		if err := rows.Scan(&f.ID, &f.ResourceID, &f.Name, &isDir, &size); err != nil {
			return nil, err
		}
		f.IsDir = isDir == 1
		f.Size = size.String
		list = append(list, f)
	}
	return list, rows.Err()
}

// ReplaceFiles 整组替换文件清单（爬虫更新时）
func ReplaceFiles(tx *sql.Tx, resourceID int, files []IngestFile) {
	if _, err := tx.Exec("DELETE FROM resource_file WHERE resource_id = ?", resourceID); err != nil {
		return
	}
	for i, f := range files {
		isDir := 0
		if f.IsDir {
			isDir = 1
		}
		_, _ = tx.Exec("INSERT INTO resource_file (resource_id, name, is_dir, size, sort) VALUES (?, ?, ?, ?, ?)",
			resourceID, f.Name, isDir, f.Size, i)
	}
}
