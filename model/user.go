package model

import (
	"database/sql"
	"errors"
	"time"

	"golang.org/x/crypto/bcrypt"
)

// User 前台注册用户
type User struct {
	ID        int
	Username  string
	Status    int
	CreatedAt time.Time
}

// ErrDuplicateUsername 用户名已被占用（唯一键冲突）
var ErrDuplicateUsername = errors.New("用户名已被占用")

// CreateUser 注册：用户名唯一，冲突返回 ErrDuplicateUsername
func CreateUser(username, pass string) (int, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(pass), bcrypt.DefaultCost)
	if err != nil {
		return 0, err
	}
	res, err := DB.Exec("INSERT INTO user (username, password_hash) VALUES (?, ?)", username, string(hash))
	if err != nil {
		return 0, ErrDuplicateUsername
	}
	id, _ := res.LastInsertId()
	return int(id), nil
}

// UserLogin 校验用户名密码；成功返回用户（禁用账号拒绝登录）
func UserLogin(username, pass string) (*User, bool) {
	var u User
	var hash string
	err := DB.QueryRow("SELECT id, username, password_hash, status FROM user WHERE username = ?", username).
		Scan(&u.ID, &u.Username, &hash, &u.Status)
	if err == sql.ErrNoRows {
		return nil, false
	}
	if err != nil {
		return nil, false
	}
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(pass)) != nil {
		return nil, false
	}
	if u.Status != 1 {
		return nil, false
	}
	return &u, true
}

// UserExists 用户名是否已存在（注册页即时校验用）
func UserExists(username string) bool {
	var n int
	_ = DB.QueryRow("SELECT COUNT(*) FROM user WHERE username = ?", username).Scan(&n)
	return n > 0
}
