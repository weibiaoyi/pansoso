package service

import (
	"strings"
	"time"

	"pansoso/model"
	"pansoso/pkg/cache"
)

// PanTypeDictType 网盘类型字典键
const PanTypeDictType = "pan_type"

// panRule 网盘类型匹配规则（键值 + 显示名 + 域名关键词组）
type panRule struct {
	key     string
	label   string
	domains []string
}

// invalidateDict 字典变化：清掉字典相关缓存（网盘类型识别规则等）
func invalidateDict() {
	cache.DeletePrefix("dict:")
}

// panRules 取网盘类型匹配规则（缓存 10 分钟，后台改字典项后定向失效）
func panRules() []panRule {
	if v, ok := cache.Get("dict:pan_type"); ok {
		if r, ok := v.([]panRule); ok {
			return r
		}
	}
	items, err := model.ActiveDictItems(PanTypeDictType)
	if err != nil {
		return nil
	}
	rules := make([]panRule, 0, len(items))
	for _, it := range items {
		var domains []string
		for _, d := range strings.Split(it.Extra, ",") {
			if d = strings.TrimSpace(strings.ToLower(d)); d != "" {
				domains = append(domains, d)
			}
		}
		if len(domains) == 0 {
			continue
		}
		rules = append(rules, panRule{key: it.Value, label: it.Label, domains: domains})
	}
	cache.Set("dict:pan_type", rules, 10*time.Minute)
	return rules
}

// PanTypeOf 由分享链接域名识别网盘类型（字典驱动，无匹配回退“网盘分享”）
func PanTypeOf(linkURL string) string {
	u := strings.ToLower(linkURL)
	if u == "" {
		return "网盘分享"
	}
	for _, r := range panRules() {
		for _, d := range r.domains {
			if strings.Contains(u, d) {
				return r.label
			}
		}
	}
	return "网盘分享"
}

// PanFilterOptions 搜索页网盘类型筛选下拉（字典 pan_type 驱动）
func PanFilterOptions() []model.PanOption {
	rules := panRules()
	opts := make([]model.PanOption, 0, len(rules))
	for _, r := range rules {
		opts = append(opts, model.PanOption{Key: r.key, Name: r.label})
	}
	return opts
}

// panDomains 按字典键取网盘域名关键词组（搜索过滤用；未知键返回空=不过滤）
func panDomains(key string) []string {
	if key == "" {
		return nil
	}
	for _, r := range panRules() {
		if r.key == key {
			return r.domains
		}
	}
	return nil
}

// ---- 后台字典管理 ----

func AdminDictTypesPage(page, size int) ([]model.DictType, int, error) {
	return model.ListDictTypesPage(page, size)
}

// AdminSaveDictType id=0 新建，否则更新；类型键唯一性校验由 handler 完成，
// oldType 为更新前的类型键（类型键变更时级联更新字典项）
func AdminSaveDictType(id int, name, typ string, status int, remark, oldType string) error {
	var err error
	if id == 0 {
		err = model.CreateDictType(name, typ, status, remark)
	} else {
		err = model.UpdateDictType(id, name, typ, status, remark, oldType)
	}
	if err == nil {
		invalidateDict()
	}
	return err
}

func AdminDeleteDictType(id int) error {
	if err := model.DeleteDictType(id); err != nil {
		return err
	}
	invalidateDict()
	return nil
}

func AdminDictItemsPage(typ string, page, size int) ([]model.DictItem, int, error) {
	return model.ListDictItemsPage(typ, page, size)
}

// AdminSaveDictItem id=0 新建，否则更新；同类型 value 唯一性校验由 handler 完成
func AdminSaveDictItem(id int, typ, label, value string, sort, status int, extra, remark string) error {
	var err error
	if id == 0 {
		err = model.CreateDictItem(typ, label, value, sort, status, extra, remark)
	} else {
		err = model.UpdateDictItem(id, typ, label, value, sort, status, extra, remark)
	}
	if err == nil {
		invalidateDict()
	}
	return err
}

func AdminDeleteDictItem(id int) error {
	if err := model.DeleteDictItem(id); err != nil {
		return err
	}
	invalidateDict()
	return nil
}
