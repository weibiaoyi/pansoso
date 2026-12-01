package service

import (
	"fmt"
	"time"

	"pansoso/model"
	"pansoso/pkg/cache"
)

// 缓存键约定：cats=全量分类(1h) / home_blocks=首页分块(10m) / hot=热门榜(10m) / res:{id}=详情(5m)
const (
	keyCats      = "cats"
	keyHome      = "home_blocks"
	keyHot       = "hot"
	keyTagsTotal = "tags_total"
)

func CategoriesAll() ([]model.Category, error) {
	if v, ok := cache.Get(keyCats); ok {
		if cats, ok := v.([]model.Category); ok {
			return cats, nil
		}
	}
	cats, err := model.AllCategories()
	if err != nil {
		return cats, err
	}
	cache.Set(keyCats, cats, time.Hour)
	return cats, nil
}

func CategoryBySlug(slug string) *model.Category {
	cats, _ := CategoriesAll()
	for i := range cats {
		if cats[i].Slug == slug {
			return &cats[i]
		}
	}
	return nil
}

// CategoryByID 按 ID 查分类（投稿校验用，走分类缓存）
func CategoryByID(id int) *model.Category {
	cats, _ := CategoriesAll()
	for i := range cats {
		if cats[i].ID == id {
			return &cats[i]
		}
	}
	return nil
}

func TagByName(name string) *model.Tag {
	t, err := model.TagByName(name)
	if err != nil {
		return nil
	}
	return t
}

// GetDetail 详情缓存 5 分钟（爬虫更新/状态回写/后台编辑时定向清除）
func GetDetail(id int) (*model.Resource, error) {
	key := fmt.Sprintf("res:%d", id)
	if v, ok := cache.Get(key); ok {
		if r, ok := v.(*model.Resource); ok {
			return r, nil
		}
	}
	r, err := model.GetResource(id)
	if err != nil {
		return nil, err
	}
	cache.Set(key, r, 5*time.Minute)
	return r, nil
}

func TouchView(id int) {
	model.IncView(id)
}

func Hot(limit int) []model.ListItem {
	if v, ok := cache.Get(keyHot); ok {
		if l, ok := v.([]model.ListItem); ok {
			return l
		}
	}
	l, err := model.ListHot(limit)
	if err != nil {
		return nil
	}
	cache.Set(keyHot, l, 10*time.Minute)
	return l
}

type CategoryBlock struct {
	Category model.Category
	Items    []model.ListItem
}

// HomeBlocks 首页分类分块（每分类最新 N 条），整体缓存 10 分钟
func HomeBlocks(per int) []CategoryBlock {
	if v, ok := cache.Get(keyHome); ok {
		if b, ok := v.([]CategoryBlock); ok {
			return b
		}
	}
	cats, err := CategoriesAll()
	if err != nil {
		return nil
	}
	blocks := make([]CategoryBlock, 0, len(cats))
	for _, c := range cats {
		if c.IsHome != 1 {
			continue // 非首页推荐分类不展示在首页
		}
		items, err := model.LatestByCategory(c.ID, per)
		if err != nil || len(items) == 0 {
			continue
		}
		blocks = append(blocks, CategoryBlock{Category: c, Items: items})
	}
	cache.Set(keyHome, blocks, 10*time.Minute)
	return blocks
}

func Related(catID, excludeID, limit int) []model.ListItem {
	l, _ := model.Related(catID, excludeID, limit)
	return l
}

func ListByCategory(catID, page, size int) ([]model.ListItem, int) {
	l, t, err := model.ListByCategory(catID, page, size)
	if err != nil {
		return nil, 0
	}
	return l, t
}

func ListByTag(tagID, page, size int) ([]model.ListItem, int) {
	l, t, err := model.ListByTag(tagID, page, size)
	if err != nil {
		return nil, 0
	}
	return l, t
}

func Search(q string, f model.SearchFilter, page, size int) ([]model.SearchItem, int) {
	list, total, err := model.Search(q, f, panDomains(f.Pan), page, size)
	if err != nil {
		return nil, 0
	}
	if len(list) == 0 {
		return list, total
	}
	ids := make([]int, 0, len(list))
	for _, it := range list {
		ids = append(ids, it.ID)
	}
	tags := model.SearchTags(ids)
	files := model.SearchFiles(ids)
	for i := range list {
		list[i].Tags = tags[list[i].ID]
		list[i].Files = files[list[i].ID]
	}
	return list, total
}

func ResourceTagNames(id int) []string {
	names, _ := model.ResourceTagNames(id)
	return names
}

// CountStatus1Resources 正常状态资源总数（sitemap 分片数计算）
func CountStatus1Resources() int {
	return model.CountResources()
}

// ListTopTags 热门标签（首页区块/热度排行/sitemap），按 limit 分别缓存 10 分钟
func ListTopTags(limit int) []model.Tag {
	key := fmt.Sprintf("tags_top:%d", limit)
	if v, ok := cache.Get(key); ok {
		if l, ok := v.([]model.Tag); ok {
			return l
		}
	}
	l, _ := model.ListTopTags(limit)
	cache.Set(key, l, 10*time.Minute)
	return l
}

// tagsTotal 有正常资源关联的标签总数（缓存 10 分钟）
func tagsTotal() int {
	if v, ok := cache.Get(keyTagsTotal); ok {
		if n, ok := v.(int); ok {
			return n
		}
	}
	n := model.CountTags()
	cache.Set(keyTagsTotal, n, 10*time.Minute)
	return n
}

// TagsPage 全部标签分页（整页缓存 10 分钟，规避 3 万级 GROUP BY 深分页反复穿透）
func TagsPage(page, size int) ([]model.Tag, int, int) {
	total := tagsTotal()
	totalPages := (total + size - 1) / size
	if page < 1 || page > totalPages {
		return nil, total, totalPages
	}
	key := fmt.Sprintf("tags_page:%d:%d", page, size)
	if v, ok := cache.Get(key); ok {
		if l, ok := v.([]model.Tag); ok {
			return l, total, totalPages
		}
	}
	l, _ := model.ListTagsPage(page, size)
	cache.Set(key, l, 10*time.Minute)
	return l, total, totalPages
}
