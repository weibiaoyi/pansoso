package service

import (
	"pansoso/model"
)

// ---- 资源访问/转存记录 ----

// LogVisit 记录一次访问（详情页渲染后异步调用）
func LogVisit(resourceID, userID int, ip string) {
	_ = model.AddRecord(resourceID, userID, model.RecordVisit, ip)
}

// LogTransfer 记录一次转存（进入网盘跳转 / 复制链接时异步调用）
func LogTransfer(resourceID, userID int, ip string) {
	_ = model.AddRecord(resourceID, userID, model.RecordTransfer, ip)
}

// ListVisitsPage 后台访问记录分页
func ListVisitsPage(q string, rid, page, size int) ([]model.RecordRow, int) {
	rows, total, err := model.ListRecordsPage(model.RecordVisit, q, rid, page, size)
	if err != nil {
		return nil, 0
	}
	return rows, total
}

// ListTransfersPage 后台转存记录分页
func ListTransfersPage(q string, rid, page, size int) ([]model.RecordRow, int) {
	rows, total, err := model.ListRecordsPage(model.RecordTransfer, q, rid, page, size)
	if err != nil {
		return nil, 0
	}
	return rows, total
}

// ---- 后台用户管理 ----

func ListUsersPage(q, statusFilter string, page, size int) ([]model.AdminUserRow, int) {
	rows, total, err := model.ListUsersPage(q, statusFilter, page, size)
	if err != nil {
		return nil, 0
	}
	return rows, total
}

func SetUserStatus(id, status int) error {
	return model.SetUserStatus(id, status)
}
