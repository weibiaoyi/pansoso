package service

import (
	"strings"
	"time"

	"pansoso/model"
	"pansoso/pkg/cache"
)

// 屏蔽词：生效词表整表进内存（TTL 10 分钟），审核动作后主动失效。
// 单进程部署无多实例失效问题；拦截在查询层（查询词命中即无结果），零 SQL 开销。

const keyBannedWords = "banned_words"

func bannedWordsCached() []string {
	if v, ok := cache.Get(keyBannedWords); ok {
		if ws, ok := v.([]string); ok {
			return ws
		}
	}
	ws, err := model.ActiveBannedWords()
	if err != nil {
		return nil
	}
	cache.Set(keyBannedWords, ws, 10*time.Minute)
	return ws
}

// BannedHit 搜索词是否命中生效屏蔽词（两侧同用 NormalizeWord 规范化后做子串匹配）
func BannedHit(q string) bool {
	ws := bannedWordsCached()
	if len(ws) == 0 {
		return false
	}
	nq := model.NormalizeWord(q)
	if nq == "" {
		return false
	}
	for _, w := range ws {
		if strings.Contains(nq, w) {
			return true
		}
	}
	return false
}

// ---- 提交与审核 ----

func CreateBannedWords(words []string, userID int) (int, error) {
	return model.CreateBannedWords(words, userID)
}

func ListBannedWordsPage(page, size int) ([]model.BannedWordRow, int) {
	l, total, _ := model.ListBannedWordsPage(page, size)
	return l, total
}

func ApproveBannedWord(id int) {
	if err := model.ApproveBannedWord(id); err == nil {
		cache.Delete(keyBannedWords)
	}
}

func DeleteBannedWord(id int) {
	if err := model.DeleteBannedWord(id); err == nil {
		cache.Delete(keyBannedWords)
	}
}

// AdminCreateBannedWord 后台新增（免审核直接生效），成功后刷新内存词表
func AdminCreateBannedWord(word string) error {
	if err := model.AdminCreateBannedWord(word); err != nil {
		return err
	}
	cache.Delete(keyBannedWords)
	return nil
}

// AdminUpdateBannedWord 后台改词（保留原状态与来源），成功后刷新内存词表
func AdminUpdateBannedWord(id int, word string) error {
	if err := model.UpdateBannedWord(id, word); err != nil {
		return err
	}
	cache.Delete(keyBannedWords)
	return nil
}
