package model

// ---- AI 批量生成配套 ----

// ListIDsForBatch 批量任务候选 ID：正常/待审核状态；regen=false 时仅取 SEO 未生成（seo_title 为空）的资源
func ListIDsForBatch(regen bool, limit int) ([]int, error) {
	where := "status IN (1, 2)"
	if !regen {
		where += " AND seo_title = ''"
	}
	rows, err := DB.Query("SELECT id FROM resource WHERE "+where+" ORDER BY id LIMIT ?", limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	ids := make([]int, 0, limit)
	for rows.Next() {
		var id int
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

// ApplyAIFields 批量任务落库：
// - SEO 三字段仅在生成结果非空时写入（避免空结果清掉已有值）
// - 摘要仅在原值为空时回填（保留人工内容）
// - newCat>0 时更新分类，=0 保持不变（应用策略由调用方在 service 层决定）
func ApplyAIFields(id int, seoTitle, seoDesc, seoKw, summary string, newCat int) error {
	_, err := DB.Exec(`UPDATE resource SET
		seo_title = IF(? = '', seo_title, ?),
		seo_description = IF(? = '', seo_description, ?),
		seo_keywords = IF(? = '', seo_keywords, ?),
		summary = IF(summary = '', ?, summary),
		category_id = IF(? > 0, ?, category_id)
		WHERE id = ?`,
		seoTitle, seoTitle, seoDesc, seoDesc, seoKw, seoKw, summary, newCat, newCat, id)
	return err
}

// MergeResourceTags 标签合并：现有关联与新增标签去重后整组重建
func MergeResourceTags(resourceID int, tagNames []string) error {
	existing, err := ResourceTagNames(resourceID)
	if err != nil {
		return err
	}
	set := make(map[string]bool, len(existing)+len(tagNames))
	for _, n := range existing {
		set[n] = true
	}
	all := existing
	changed := false
	for _, n := range tagNames {
		if n == "" || set[n] {
			continue
		}
		set[n] = true
		all = append(all, n)
		changed = true
	}
	if !changed {
		return nil
	}
	return ReplaceResourceTags(resourceID, all)
}
