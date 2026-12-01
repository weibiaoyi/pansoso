package handler

import (
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"pansoso/model"
	"pansoso/service"
)

var dictTypeKeyRe = regexp.MustCompile(`^[a-z][a-z0-9_]{0,49}$`)

// AdminDictData 字典类型管理页数据
type AdminDictData struct {
	AdminBase
	Types      []model.DictType
	Total      int
	Page       int
	TotalPages int
	PageURL    string
	PageQuery  string
}

// AdminDictItemData 字典项管理页数据（某个字典类型下）
type AdminDictItemData struct {
	AdminBase
	T          *model.DictType // 当前字典类型
	Items      []model.DictItem
	Total      int
	Page       int
	TotalPages int
	PageURL    string
	PageQuery  string
}

// dictListURL 字典类型列表页地址（可带 err/ok 提示，保留页码）
func dictListURL(key, msg string, page int) string {
	v := url.Values{}
	if key != "" {
		v.Set(key, msg)
	}
	if page > 1 {
		v.Set("page", strconv.Itoa(page))
	}
	if len(v) == 0 {
		return "/admin/dict"
	}
	return "/admin/dict?" + v.Encode()
}

// dictItemURL 字典项列表页地址（可带 err/ok 提示，保留页码）
func dictItemURL(typ, key, msg string, page int) string {
	v := url.Values{}
	if key != "" {
		v.Set(key, msg)
	}
	if page > 1 {
		v.Set("page", strconv.Itoa(page))
	}
	if len(v) == 0 {
		return "/admin/dict/data/" + typ
	}
	return "/admin/dict/data/" + typ + "?" + v.Encode()
}

// AdminDict 字典类型列表页
func (a *App) AdminDict(c *gin.Context) {
	page := adminPage(c)
	types, total, err := service.AdminDictTypesPage(page, adminPageSize)
	if err != nil {
		c.String(http.StatusInternalServerError, "加载字典失败")
		return
	}
	data := AdminDictData{
		AdminBase:  a.adminBase("dict"),
		Types:      types,
		Total:      total,
		Page:       page,
		TotalPages: (total + adminPageSize - 1) / adminPageSize,
		PageURL:    "/admin/dict",
	}
	if c.Query("ok") == "1" {
		data.Msg = "操作成功"
	}
	if m := c.Query("err"); m != "" {
		data.Err = m
	}
	a.r.RenderAdmin(c, http.StatusOK, "admin_dict", data)
}

// AdminDictSave 字典类型新建/更新（id=0 新建）；类型键全站唯一
func (a *App) AdminDictSave(c *gin.Context) {
	page, _ := strconv.Atoi(c.PostForm("page"))
	if page < 1 {
		page = 1
	}
	back := func(msg string) {
		c.Redirect(http.StatusFound, dictListURL("err", msg, page))
	}
	id, _ := strconv.Atoi(c.PostForm("id"))
	name := strings.TrimSpace(c.PostForm("name"))
	typ := strings.TrimSpace(c.PostForm("type"))
	remark := strings.TrimSpace(c.PostForm("remark"))
	status := 0
	if c.PostForm("status") == "1" {
		status = 1
	}
	if name == "" {
		back("字典名称不能为空")
		return
	}
	if len([]rune(name)) > 50 {
		back("字典名称不能超过 50 字")
		return
	}
	if !dictTypeKeyRe.MatchString(typ) {
		back("字典类型键须为小写字母开头，可含数字与下划线，最长 50 位")
		return
	}
	if len(remark) > 200 {
		back("备注不能超过 200 字")
		return
	}
	if dup, err := model.DictTypeExists(typ, id); err == nil && dup {
		back("字典类型键已存在：" + typ)
		return
	}
	oldType := typ
	if id > 0 {
		old, err := model.GetDictTypeByID(id)
		if err != nil {
			back("字典类型不存在")
			return
		}
		oldType = old.Type
	}
	if err := service.AdminSaveDictType(id, name, typ, status, remark, oldType); err != nil {
		back("保存失败，请稍后再试")
		return
	}
	c.Redirect(http.StatusFound, dictListURL("ok", "1", page))
}

// AdminDictDelete 删除字典类型（连同其全部字典项）
func (a *App) AdminDictDelete(c *gin.Context) {
	page, _ := strconv.Atoi(c.PostForm("page"))
	if page < 1 {
		page = 1
	}
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.Redirect(http.StatusFound, dictListURL("err", "无效的字典 ID", page))
		return
	}
	if err := service.AdminDeleteDictType(id); err != nil {
		c.Redirect(http.StatusFound, dictListURL("err", "删除失败，请稍后再试", page))
		return
	}
	c.Redirect(http.StatusFound, dictListURL("ok", "1", page))
}

// AdminDictData 字典项列表页：/admin/dict/data/:type
func (a *App) AdminDictData(c *gin.Context) {
	typ := c.Param("type")
	page := adminPage(c)
	t, err := model.GetDictType(typ)
	if err != nil {
		c.Redirect(http.StatusFound, dictListURL("err", "字典类型不存在："+typ, page))
		return
	}
	items, total, err := service.AdminDictItemsPage(typ, page, adminPageSize)
	if err != nil {
		c.String(http.StatusInternalServerError, "加载字典项失败")
		return
	}
	data := AdminDictItemData{
		AdminBase:  a.adminBase("dict"),
		T:          t,
		Items:      items,
		Total:      total,
		Page:       page,
		TotalPages: (total + adminPageSize - 1) / adminPageSize,
		PageURL:    "/admin/dict/data/" + typ,
	}
	if c.Query("ok") == "1" {
		data.Msg = "操作成功"
	}
	if m := c.Query("err"); m != "" {
		data.Err = m
	}
	a.r.RenderAdmin(c, http.StatusOK, "admin_dict_data", data)
}

// AdminDictDataSave 字典项新建/更新（id=0 新建）；同类型下 value 唯一
func (a *App) AdminDictDataSave(c *gin.Context) {
	typ := c.Param("type")
	page, _ := strconv.Atoi(c.PostForm("page"))
	if page < 1 {
		page = 1
	}
	back := func(msg string) {
		c.Redirect(http.StatusFound, dictItemURL(typ, "err", msg, page))
	}
	id, _ := strconv.Atoi(c.PostForm("id"))
	label := strings.TrimSpace(c.PostForm("label"))
	value := strings.TrimSpace(c.PostForm("value"))
	extra := strings.TrimSpace(c.PostForm("extra"))
	remark := strings.TrimSpace(c.PostForm("remark"))
	sortN, _ := strconv.Atoi(c.PostForm("sort"))
	status := 0
	if c.PostForm("status") == "1" {
		status = 1
	}
	if _, err := model.GetDictType(typ); err != nil {
		back("字典类型不存在：" + typ)
		return
	}
	if label == "" {
		back("标签不能为空")
		return
	}
	if len([]rune(label)) > 50 {
		back("标签不能超过 50 字")
		return
	}
	if value == "" || len([]rune(value)) > 50 {
		back("键值不能为空且不超过 50 字")
		return
	}
	if len(extra) > 255 {
		back("扩展参数不能超过 255 字")
		return
	}
	if len(remark) > 200 {
		back("备注不能超过 200 字")
		return
	}
	if dup, err := model.DictItemValueExists(typ, value, id); err == nil && dup {
		back("该类型下键值已存在：" + value)
		return
	}
	if err := service.AdminSaveDictItem(id, typ, label, value, sortN, status, extra, remark); err != nil {
		back("保存失败，请稍后再试")
		return
	}
	c.Redirect(http.StatusFound, dictItemURL(typ, "ok", "1", page))
}

// AdminDictDataDelete 删除字典项
func (a *App) AdminDictDataDelete(c *gin.Context) {
	typ := c.Param("type")
	page, _ := strconv.Atoi(c.PostForm("page"))
	if page < 1 {
		page = 1
	}
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.Redirect(http.StatusFound, dictItemURL(typ, "err", "无效的字典项 ID", page))
		return
	}
	if err := service.AdminDeleteDictItem(id); err != nil {
		c.Redirect(http.StatusFound, dictItemURL(typ, "err", "删除失败，请稍后再试", page))
		return
	}
	c.Redirect(http.StatusFound, dictItemURL(typ, "ok", "1", page))
}
