package service

import (
	"pansoso/model"
)

// ---- 用户收藏 ----

func ToggleFavorite(userID, resourceID int) bool {
	return model.ToggleFavorite(userID, resourceID)
}

func IsFavorited(userID, resourceID int) bool {
	return model.IsFavorited(userID, resourceID)
}

func ListFavorites(userID int) []model.ListItem {
	l, _ := model.ListFavorites(userID, 100)
	return l
}

// ---- 反馈 ----

func CreateFeedback(userID, resourceID, fbType int, note string) error {
	return model.CreateFeedback(userID, resourceID, fbType, note)
}

func SetFeedbackStatus(id, status int) {
	_ = model.SetFeedbackStatus(id, status)
}

// ---- 投稿 ----

func SubmitResource(userID, catID int, title, linkURL, linkCode, summary string) error {
	return model.SubmitResource(userID, catID, title, linkURL, linkCode, summary)
}

// ---- 详情页侧栏 ----

func ListBySource(source string, excludeID, limit int) []model.ListItem {
	l, _ := model.ListBySource(source, excludeID, limit)
	return l
}

func ListLatest(limit int) []model.ListItem {
	l, _ := model.ListLatest(limit)
	return l
}

func ResourceFiles(resourceID int) []model.FileItem {
	f, _ := model.FilesByResource(resourceID)
	return f
}
