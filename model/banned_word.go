package model

import (
	"errors"
	"strings"
	"time"
)

// 屏蔽词状态
const (
	BannedPending = 0 // 待审核
	BannedActive  = 1 // 生效
)

// 屏蔽词来源
const (
	BannedByUser  = 0 // 前台用户提交（需审核）
	BannedByAdmin = 1 // 后台添加（免审核直接生效）
)

// ErrBannedWordDup 与现有屏蔽词重复（规范化后冲突）
var ErrBannedWordDup = errors.New("该词已存在")

// NormalizeWord 屏蔽词规范化（提交与匹配两侧必须同源）：去全部空白 + 转小写
func NormalizeWord(s string) string {
	return strings.ToLower(strings.Join(strings.Fields(s), ""))
}

// BannedWordRow 后台屏蔽词列表行
type BannedWordRow struct {
	ID        int
	Word      string
	Status    int // 0待审核 1生效
	Source    int // 0用户提交 1后台添加
	Submitter string
	CreatedAt time.Time
}

// CreateBannedWords 批量入库（INSERT IGNORE + uk_normalized 天然去重），返回实际新增数
func CreateBannedWords(words []string, userID int) (int, error) {
	if len(words) == 0 {
		return 0, nil
	}
	var sb strings.Builder
	sb.WriteString("INSERT IGNORE INTO banned_word (word, normalized, submit_user_id) VALUES ")
	args := make([]any, 0, len(words)*3)
	for i, w := range words {
		if i > 0 {
			sb.WriteByte(',')
		}
		sb.WriteString("(?,?,?)")
		args = append(args, w, NormalizeWord(w), userID)
	}
	res, err := DB.Exec(sb.String(), args...)
	if err != nil {
		return 0, err
	}
	n, _ := res.RowsAffected()
	return int(n), nil
}

// ActiveBannedWords 全部生效词（规范化后），整表进内存缓存由 service 层管理
func ActiveBannedWords() ([]string, error) {
	rows, err := DB.Query("SELECT normalized FROM banned_word WHERE status = 1")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := make([]string, 0, 64)
	for rows.Next() {
		var w string
		if err := rows.Scan(&w); err != nil {
			return nil, err
		}
		list = append(list, w)
	}
	return list, rows.Err()
}

// ListBannedWordsPage 后台分页列表（待审核在前）；后台添加显示「后台」，用户提交显示用户名或「匿名」
func ListBannedWordsPage(page, size int) ([]BannedWordRow, int, error) {
	var total int
	if err := DB.QueryRow("SELECT COUNT(*) FROM banned_word").Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := DB.Query(`SELECT b.id, b.word, b.status, b.source,
			CASE WHEN b.source = 1 THEN '后台' ELSE IFNULL(u.username, '匿名') END,
			b.created_at
		FROM banned_word b LEFT JOIN user u ON u.id = b.submit_user_id
		ORDER BY b.status ASC, b.id DESC LIMIT ? OFFSET ?`, size, (page-1)*size)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	list := make([]BannedWordRow, 0, size)
	for rows.Next() {
		var b BannedWordRow
		if err := rows.Scan(&b.ID, &b.Word, &b.Status, &b.Source, &b.Submitter, &b.CreatedAt); err != nil {
			return nil, 0, err
		}
		list = append(list, b)
	}
	return list, total, rows.Err()
}

// AdminCreateBannedWord 后台新增：免审核直接生效（source=后台添加，置生效时间）
func AdminCreateBannedWord(word string) error {
	nk := NormalizeWord(word)
	var one int
	if err := DB.QueryRow("SELECT 1 FROM banned_word WHERE normalized = ?", nk).Scan(&one); err == nil {
		return ErrBannedWordDup
	}
	res, err := DB.Exec("INSERT IGNORE INTO banned_word (word, normalized, status, source, reviewed_at) VALUES (?,?,1,1,NOW())", word, nk)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrBannedWordDup
	}
	return nil
}

// UpdateBannedWord 改词（保留原状态与来源；规范化唯一键冲突返回重复错误）
func UpdateBannedWord(id int, word string) error {
	nk := NormalizeWord(word)
	var one int
	if err := DB.QueryRow("SELECT 1 FROM banned_word WHERE normalized = ? AND id != ?", nk, id).Scan(&one); err == nil {
		return ErrBannedWordDup
	}
	_, err := DB.Exec("UPDATE banned_word SET word = ?, normalized = ? WHERE id = ?", word, nk, id)
	return err
}

// ApproveBannedWord 审核通过（仅待审核可过，置生效时间）
func ApproveBannedWord(id int) error {
	_, err := DB.Exec("UPDATE banned_word SET status = 1, reviewed_at = NOW() WHERE id = ? AND status = 0", id)
	return err
}

// DeleteBannedWord 删除（驳回与撤下同走此处；物理删除，允许该词重新提交）
func DeleteBannedWord(id int) error {
	_, err := DB.Exec("DELETE FROM banned_word WHERE id = ?", id)
	return err
}
