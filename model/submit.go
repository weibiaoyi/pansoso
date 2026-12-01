package model

import (
	"errors"
	"log"
)

// ErrDuplicateResource 投稿与现有资源标题重复（title_hash 唯一键冲突）
var ErrDuplicateResource = errors.New("该资源已存在或与现有资源重复")

// SubmitResource 用户投稿：status=2 待审核；标题 hash 去重
func SubmitResource(userID, catID int, title, linkURL, linkCode, summary string) error {
	hash := TitleHash(title)
	var n int
	_ = DB.QueryRow("SELECT COUNT(*) FROM resource WHERE title_hash = ?", hash).Scan(&n)
	if n > 0 {
		return ErrDuplicateResource
	}
	_, err := DB.Exec(`INSERT INTO resource (title, share_id, link_url, link_code, source, category_id, summary,
		publish_date, status, title_hash, submit_user_id)
		VALUES (?, NULL, ?, ?, 'user', ?, ?, CURDATE(), 2, ?, ?)`,
		title, linkURL, linkCode, catID, summary, hash, userID)
	if err != nil {
		log.Printf("SubmitResource 插入失败: %v", err)
		return ErrDuplicateResource
	}
	return nil
}
