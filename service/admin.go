package service

import (
	"errors"
	"fmt"
	"strings"

	"pansoso/model"
	"pansoso/pkg/cache"
)

// ---- 缓存失效口径 ----

// invalidateCats 分类变化：导航/首页分块都依赖 cats 缓存
func invalidateCats() {
	cache.Delete(keyCats)
	cache.Delete(keyHome)
}

// invalidateTags 标签变化：热门标签（带 limit 参数）与标签分页（带 page/size 参数）都要清
func invalidateTags() {
	cache.Delete(keyTagsTotal)
	cache.DeletePrefix("tags_top:")
	cache.DeletePrefix("tags_page:")
}

func invalidateResource(id int) {
	cache.Delete(fmt.Sprintf("res:%d", id))
}

// ---- 资源管理 ----

func AdminList(q, statusFilter, catFilter string, page, size int) ([]model.AdminRow, int) {
	rows, total, err := model.AdminList(q, statusFilter, catFilter, page, size)
	if err != nil {
		return nil, 0
	}
	return rows, total
}

func AdminSetStatus(id, status int) {
	if err := model.SetResourceStatus(id, status); err == nil {
		invalidateResource(id)
	}
}

// AdminSetCategory 列表行内修改分类（分类影响详情页与列表展示，须失效缓存）
func AdminSetCategory(id, catID int) error {
	if CategoryByID(catID) == nil {
		return errors.New("分类不存在")
	}
	if err := model.SetResourceCategory(id, catID); err != nil {
		return err
	}
	invalidateResource(id)
	return nil
}

func AdminDelete(id int) {
	if err := model.DeleteResource(id); err == nil {
		invalidateResource(id)
	}
}

// AdminGetResource 后台编辑页取资源（不限状态）
func AdminGetResource(id int) (*model.Resource, error) {
	return model.AdminGetResource(id)
}

// AdminUpdateResource 保存编辑并定向失效缓存：详情/首页分块（标题、分类、标签、链接、状态都可能影响）
func AdminUpdateResource(r *model.Resource, tagNames []string) error {
	if err := model.AdminUpdateResource(r); err != nil {
		return err
	}
	if err := model.ReplaceResourceTags(r.ID, tagNames); err != nil {
		return err
	}
	invalidateResource(r.ID)
	cache.Delete(keyHome)
	cache.Delete(keyHot)
	return nil
}

// AdminCreateResource 手工新增资源（含标签），失效首页/热门缓存
func AdminCreateResource(r *model.Resource, tagNames []string) (int, error) {
	id, err := model.CreateResource(r)
	if err != nil {
		return 0, err
	}
	if err := model.ReplaceResourceTags(id, tagNames); err != nil {
		return id, err
	}
	cache.Delete(keyHome)
	cache.Delete(keyHot)
	return id, nil
}

// ---- 分类管理 ----

func AdminCategoriesPage(page, size int) ([]model.AdminCategoryRow, int, error) {
	return model.AdminCategoriesPage(page, size)
}

// AdminSaveCategory id=0 新建，否则更新；slug 唯一性校验由 handler 调 CategorySlugExists 完成
func AdminSaveCategory(c model.Category) error {
	var err error
	if c.ID == 0 {
		err = model.CreateCategory(c)
	} else {
		err = model.UpdateCategory(c)
	}
	if err == nil {
		invalidateCats()
	}
	return err
}

// AdminToggleCategoryHome 行内切换首页推荐标记（首页 chips 与分块即时生效）
func AdminToggleCategoryHome(id int) (int, error) {
	isHome, err := model.ToggleCategoryHome(id)
	if err == nil {
		invalidateCats()
	}
	return isHome, err
}

// AdminDeleteCategory 删除分类（有资源时返回错误由 handler 提示迁移）
func AdminDeleteCategory(id int) error {
	n, err := model.CountResourcesInCategory(id)
	if err != nil {
		return err
	}
	if n > 0 {
		return fmt.Errorf("该分类下还有 %d 个资源，请先迁移", n)
	}
	if err := model.DeleteCategory(id); err != nil {
		return err
	}
	invalidateCats()
	return nil
}

// ---- 标签管理 ----

func AdminTagsPage(q string, orphanOnly bool, page, size int) ([]model.AdminTagRow, int) {
	rows, total, err := model.AdminTagsPage(q, orphanOnly, page, size)
	if err != nil {
		return nil, 0
	}
	return rows, total
}

// AdminRenameTag 重命名后前台 /tag/:name 路由随新名生效
func AdminRenameTag(id int, name string) error {
	if err := model.RenameTag(id, name); err != nil {
		return err
	}
	invalidateTags()
	return nil
}

func AdminDeleteTag(id int) error {
	if err := model.DeleteTag(id); err != nil {
		return err
	}
	invalidateTags()
	return nil
}

// AdminCreateTag 新建标签（唯一性校验由 handler 完成）
func AdminCreateTag(name string) error {
	if err := model.CreateTag(name); err != nil {
		return err
	}
	invalidateTags()
	return nil
}

// AdminMergeTag 合并标签关联到目标标签并删除源标签
func AdminMergeTag(srcID int, dstName string) error {
	if err := model.MergeTag(srcID, dstName); err != nil {
		return err
	}
	invalidateTags()
	return nil
}

// AdminSuggestTags 标签输入提示（编辑/新增资源表单用）
func AdminSuggestTags(q string) []string {
	names, _ := model.TagSuggest(q, 10)
	return names
}

// AdminOrphanTagCount 孤儿标签总数（清理按钮确认提示用）
func AdminOrphanTagCount() int {
	return model.CountOrphanTags()
}

// AdminCleanOrphanTags 一键清理孤儿标签，返回清理数
func AdminCleanOrphanTags() (int64, error) {
	n, err := model.DeleteOrphanTags()
	if err != nil {
		return 0, err
	}
	invalidateTags()
	return n, nil
}

// AdminDeleteTags 批量删除标签及关联
func AdminDeleteTags(ids []int) error {
	if err := model.DeleteTagsByIDs(ids); err != nil {
		return err
	}
	invalidateTags()
	return nil
}

// ---- 日志与反馈 ----

func ListIngestLogsPage(page, size int) ([]model.IngestLog, int) {
	logs, total, err := model.ListIngestLogsPage(page, size)
	if err != nil {
		return nil, 0
	}
	return logs, total
}

func ListFeedbacksPage(statusFilter string, page, size int) ([]model.FeedbackRow, int) {
	rows, total, err := model.ListFeedbacksPage(statusFilter, page, size)
	if err != nil {
		return nil, 0
	}
	return rows, total
}

// ParseTagNames 解析标签输入：逗号/中文逗号/分号/空格/换行分隔，去重去空，上限 10 个、单个 1~30 字
func ParseTagNames(raw string) []string {
	fields := strings.FieldsFunc(raw, func(r rune) bool {
		return r == ',' || r == '，' || r == ';' || r == '；' || r == '\n' || r == '\r' || r == ' ' || r == '\t'
	})
	seen := make(map[string]struct{}, len(fields))
	names := make([]string, 0, len(fields))
	for _, f := range fields {
		name := strings.TrimSpace(f)
		n := len([]rune(name))
		if n < 1 || n > 30 {
			continue
		}
		if _, dup := seen[name]; dup {
			continue
		}
		seen[name] = struct{}{}
		names = append(names, name)
		if len(names) >= 10 {
			break
		}
	}
	return names
}
