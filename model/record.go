package model

import (
	"time"
)

// 记录类型
const (
	RecordVisit    = 1 // 访问（详情页浏览）
	RecordTransfer = 2 // 转存（进入网盘 / 复制链接）
)

// RecordRow 后台记录列表行（联资源标题与用户名）
type RecordRow struct {
	ID         int64
	ResourceID int
	ResTitle   string
	Username   string // 空表示匿名
	IP         string
	CreatedAt  time.Time
}

// AddRecord 写一条资源记录；写失败仅忽略（记录不阻塞页面）
func AddRecord(resourceID, userID, rtype int, ip string) error {
	_, err := DB.Exec("INSERT INTO resource_record (resource_id, user_id, type, ip) VALUES (?, ?, ?, ?)",
		resourceID, userID, rtype, ip)
	return err
}

// ListRecordsPage 后台记录分页：rtype 1访问 2转存；q 资源标题模糊；rid 定位单个资源（0=不过滤）
func ListRecordsPage(rtype int, q string, rid, page, size int) ([]RecordRow, int, error) {
	where := "1=1"
	var args []any
	if rtype == RecordVisit || rtype == RecordTransfer {
		where += " AND rec.type = ?"
		args = append(args, rtype)
	}
	if rid > 0 {
		where += " AND rec.resource_id = ?"
		args = append(args, rid)
	}
	if q != "" {
		where += " AND r.title LIKE ?"
		args = append(args, "%"+q+"%")
	}
	var total int
	if err := DB.QueryRow("SELECT COUNT(*) FROM resource_record rec JOIN resource r ON r.id = rec.resource_id WHERE "+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	args = append(args, size, (page-1)*size)
	rows, err := DB.Query(`SELECT rec.id, rec.resource_id, r.title, IFNULL(u.username, ''), IFNULL(rec.ip, ''), rec.created_at
		FROM resource_record rec
		JOIN resource r ON r.id = rec.resource_id
		LEFT JOIN user u ON u.id = rec.user_id
		WHERE `+where+` ORDER BY rec.id DESC LIMIT ? OFFSET ?`, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	list := make([]RecordRow, 0, size)
	for rows.Next() {
		var row RecordRow
		if err := rows.Scan(&row.ID, &row.ResourceID, &row.ResTitle, &row.Username, &row.IP, &row.CreatedAt); err != nil {
			return nil, 0, err
		}
		list = append(list, row)
	}
	return list, total, rows.Err()
}
