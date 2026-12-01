package model

// AddFavorite 收藏（已存在则忽略，幂等）
func AddFavorite(userID, resourceID int) error {
	_, err := DB.Exec("INSERT IGNORE INTO favorite (user_id, resource_id) VALUES (?, ?)", userID, resourceID)
	return err
}

// RemoveFavorite 取消收藏
func RemoveFavorite(userID, resourceID int) error {
	_, err := DB.Exec("DELETE FROM favorite WHERE user_id = ? AND resource_id = ?", userID, resourceID)
	return err
}

// IsFavorited 是否已收藏
func IsFavorited(userID, resourceID int) bool {
	var n int
	_ = DB.QueryRow("SELECT COUNT(*) FROM favorite WHERE user_id = ? AND resource_id = ?", userID, resourceID).Scan(&n)
	return n > 0
}

// ToggleFavorite 收藏/取消收藏二合一，返回操作后状态（true=已收藏）
func ToggleFavorite(userID, resourceID int) bool {
	if IsFavorited(userID, resourceID) {
		_ = RemoveFavorite(userID, resourceID)
		return false
	}
	_ = AddFavorite(userID, resourceID)
	return true
}

// ListFavorites 我的收藏列表（只列正常状态资源，按收藏时间倒序）
func ListFavorites(userID, limit int) ([]ListItem, error) {
	rows, err := DB.Query(`SELECT r.id, r.title, r.cover, r.summary, r.publish_date, r.view_count
		FROM favorite f JOIN resource r ON r.id = f.resource_id
		WHERE f.user_id = ? AND r.status = 1
		ORDER BY f.created_at DESC, f.resource_id DESC LIMIT ?`, userID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanList(rows)
}
