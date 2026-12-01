package service

import (
	"fmt"
	"strings"

	"pansoso/model"
	"pansoso/pkg/cache"
)

// IngestSummary 提交接口汇总
type IngestSummary struct {
	Total      int `json:"total"`
	Created    int `json:"created"`
	Updated    int `json:"updated"`
	Duplicated int `json:"duplicated"`
	Errors     int `json:"errors"`
}

// LinkStatusItem 死链状态回写契约
type LinkStatusItem struct {
	ShareID string `json:"share_id"`
	Status  int    `json:"status"` // 1恢复 / -1死链
}

// Ingest 提交入口：幂等去重入库 + 缓存定向失效 + 落接口日志
func Ingest(items []model.IngestItem) ([]model.ItemResult, IngestSummary) {
	cats, _ := CategoriesAll()
	catMap := make(map[string]int, len(cats))
	for _, c := range cats {
		catMap[c.Slug] = c.ID
	}

	results, cr, up, dup, errs, err := model.IngestBatch(items, catMap)
	if err != nil {
		results = append(results, model.ItemResult{Result: "error", Message: "批量写入失败: " + err.Error()})
		errs++
	}

	// 详情缓存定向失效
	for _, r := range results {
		if r.ID > 0 {
			cache.Delete(fmt.Sprintf("res:%d", r.ID))
		}
	}
	if cr+up > 0 {
		cache.Delete(keyHome)
		cache.Delete(keyHot)
	}

	model.WriteIngestLog(len(items), cr, up, dup, errs, summarizeErrors(results))
	return results, IngestSummary{Total: len(items), Created: cr, Updated: up, Duplicated: dup, Errors: errs}
}

func summarizeErrors(results []model.ItemResult) string {
	var msg []string
	for _, r := range results {
		if r.Result == "error" {
			msg = append(msg, r.Message)
		}
	}
	s := strings.Join(msg, "; ")
	if len(s) > 500 {
		s = s[:500]
	}
	return s
}

// LinkStatus 死链回写：只落库 + 清缓存，探测归爬虫侧
func LinkStatus(items []LinkStatusItem) (int, error) {
	updated := 0
	for _, it := range items {
		if it.Status != 1 && it.Status != -1 {
			continue
		}
		id := model.GetIDByShareID(it.ShareID)
		affected, err := model.SetLinkStatus(it.ShareID, it.Status)
		if err != nil {
			return updated, err
		}
		if affected > 0 {
			updated++
			if id > 0 {
				cache.Delete(fmt.Sprintf("res:%d", id))
			}
		}
	}
	return updated, nil
}
