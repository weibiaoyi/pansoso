package model

import (
	"time"
)

// AdminUserRow 后台用户列表行（含投稿数/收藏数统计）
type AdminUserRow struct {
	ID          int
	Username    string
	Status      int // 1正常 0禁用
	SubmitCount int
	FavCount    int
	CreatedAt   time.Time
}

// ListUsersPage 后台前台用户分页：q 用户名模糊、statusFilter "1"/"0"/""（空=全部）
func ListUsersPage(q, statusFilter string, page, size int) ([]AdminUserRow, int, error) {
	where := "1=1"
	var args []any
	if q != "" {
		where += " AND u.username LIKE ?"
		args = append(args, "%"+q+"%")
	}
	if statusFilter == "1" || statusFilter == "0" {
		where += " AND u.status = ?"
		args = append(args, statusFilter)
	}
	var total int
	if err := DB.QueryRow("SELECT COUNT(*) FROM user u WHERE "+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	args = append(args, size, (page-1)*size)
	rows, err := DB.Query(`SELECT u.id, u.username, u.status, u.created_at,
		(SELECT COUNT(*) FROM resource r WHERE r.submit_user_id = u.id),
		(SELECT COUNT(*) FROM favorite f WHERE f.user_id = u.id)
		FROM user u WHERE `+where+` ORDER BY u.id DESC LIMIT ? OFFSET ?`, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	list := make([]AdminUserRow, 0, size)
	for rows.Next() {
		var r AdminUserRow
		if err := rows.Scan(&r.ID, &r.Username, &r.Status, &r.CreatedAt, &r.SubmitCount, &r.FavCount); err != nil {
			return nil, 0, err
		}
		list = append(list, r)
	}
	return list, total, rows.Err()
}

// SetUserStatus 禁用/启用前台用户
func SetUserStatus(id, status int) error {
	_, err := DB.Exec("UPDATE user SET status = ? WHERE id = ?", status, id)
	return err
}
