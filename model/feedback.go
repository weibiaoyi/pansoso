package model

import (
	"database/sql"
	"time"
)

// 反馈类型
const (
	FeedbackDeadLink = 1 // 链接失效
	FeedbackBadCode  = 2 // 提取码错误
	FeedbackOther    = 3 // 其他
)

// FeedbackRow 后台反馈列表行（联用户名与资源标题）
type FeedbackRow struct {
	ID         int
	Username   string
	ResourceID int
	ResTitle   string
	Type       int
	Note       string
	Status     int // 0待处理 1已处理
	CreatedAt  time.Time
}

// CreateFeedback 提交反馈
func CreateFeedback(userID, resourceID, fbType int, note string) error {
	_, err := DB.Exec("INSERT INTO feedback (user_id, resource_id, type, note) VALUES (?, ?, ?, ?)",
		userID, resourceID, fbType, note)
	return err
}

// ListFeedbacksPage 后台反馈分页（statusFilter: "" 全部 / "0" 待处理 / "1" 已处理）
func ListFeedbacksPage(statusFilter string, page, size int) ([]FeedbackRow, int, error) {
	where := "1=1"
	var args []any
	if statusFilter == "0" || statusFilter == "1" {
		where += " AND f.status = ?"
		args = append(args, statusFilter)
	}
	var total int
	if err := DB.QueryRow(`SELECT COUNT(*) FROM feedback f JOIN user u ON u.id = f.user_id
		JOIN resource r ON r.id = f.resource_id WHERE `+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	args = append(args, size, (page-1)*size)
	rows, err := DB.Query(`SELECT f.id, u.username, f.resource_id, r.title, f.type, f.note, f.status, f.created_at
		FROM feedback f
		JOIN user u ON u.id = f.user_id
		JOIN resource r ON r.id = f.resource_id
		WHERE `+where+` ORDER BY f.status ASC, f.id DESC LIMIT ? OFFSET ?`, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	list := make([]FeedbackRow, 0, size)
	for rows.Next() {
		var f FeedbackRow
		var note sql.NullString
		if err := rows.Scan(&f.ID, &f.Username, &f.ResourceID, &f.ResTitle, &f.Type, &note, &f.Status, &f.CreatedAt); err != nil {
			return nil, 0, err
		}
		f.Note = note.String
		list = append(list, f)
	}
	return list, total, rows.Err()
}

// SetFeedbackStatus 标记反馈处理状态
func SetFeedbackStatus(id, status int) error {
	_, err := DB.Exec("UPDATE feedback SET status = ? WHERE id = ?", status, id)
	return err
}
