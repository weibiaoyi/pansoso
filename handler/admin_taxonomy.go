package handler

import (
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"pansoso/model"
	"pansoso/service"
)

// catListURL 分类列表页地址（可带 msg/ok 提示，保留页码）
func catListURL(key, msg string, page int) string {
	v := url.Values{}
	if key != "" {
		v.Set(key, msg)
	}
	if page > 1 {
		v.Set("page", strconv.Itoa(page))
	}
	if len(v) == 0 {
		return "/admin/categories"
	}
	return "/admin/categories?" + v.Encode()
}

// ---- 分类管理 ----

func (a *App) AdminCategories(c *gin.Context) {
	page := adminPage(c)
	cats, total, err := service.AdminCategoriesPage(page, adminPageSize)
	if err != nil {
		c.String(http.StatusInternalServerError, "加载分类失败")
		return
	}
	data := AdminCategoriesData{
		AdminBase:  a.adminBase("categories"),
		Cats:       cats,
		Total:      total,
		Page:       page,
		TotalPages: (total + adminPageSize - 1) / adminPageSize,
		PageURL:    "/admin/categories",
	}
	if c.Query("ok") == "1" {
		data.Msg = "操作成功"
	}
	if m := c.Query("msg"); m != "" {
		data.Err = m
	}
	a.r.RenderAdmin(c, http.StatusOK, "admin_categories", data)
}

// AdminCategorySave id=0 新建，否则更新；name/slug 必填，slug 全站唯一
func (a *App) AdminCategorySave(c *gin.Context) {
	page, _ := strconv.Atoi(c.PostForm("page"))
	if page < 1 {
		page = 1
	}
	back := func(msg string) {
		c.Redirect(http.StatusFound, catListURL("msg", msg, page))
	}
	id, _ := strconv.Atoi(c.PostForm("id"))
	name := strings.TrimSpace(c.PostForm("name"))
	slug := strings.TrimSpace(c.PostForm("slug"))
	if name == "" || slug == "" {
		back("名称和 slug 不能为空")
		return
	}
	sortN, _ := strconv.Atoi(c.PostForm("sort"))
	isHome := 0
	if c.PostForm("is_home") != "" {
		isHome = 1
	}
	cat := model.Category{
		ID:             id,
		Name:           name,
		Slug:           slug,
		Sort:           sortN,
		SeoTitle:       strings.TrimSpace(c.PostForm("seo_title")),
		SeoDescription: strings.TrimSpace(c.PostForm("seo_description")),
		SeoKeywords:    strings.TrimSpace(c.PostForm("seo_keywords")),
		IsHome:         isHome,
	}
	if dup, err := model.CategorySlugExists(slug, id); err == nil && dup {
		back("slug 已存在：" + slug)
		return
	}
	if err := service.AdminSaveCategory(cat); err != nil {
		back("保存失败，请稍后再试")
		return
	}
	c.Redirect(http.StatusFound, catListURL("ok", "1", page))
}

// AdminCategoryToggleHome 表格行内切换首页推荐（非推荐分类不出现在首页）
func (a *App) AdminCategoryToggleHome(c *gin.Context) {
	page, _ := strconv.Atoi(c.PostForm("page"))
	if page < 1 {
		page = 1
	}
	back := func(msg string) {
		c.Redirect(http.StatusFound, catListURL("msg", msg, page))
	}
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		back("无效的分类 ID")
		return
	}
	if _, err := service.AdminToggleCategoryHome(id); err != nil {
		back("操作失败，请稍后再试")
		return
	}
	c.Redirect(http.StatusFound, catListURL("ok", "1", page))
}

func (a *App) AdminCategoryDelete(c *gin.Context) {
	page, _ := strconv.Atoi(c.PostForm("page"))
	if page < 1 {
		page = 1
	}
	back := func(msg string) {
		c.Redirect(http.StatusFound, catListURL("msg", msg, page))
	}
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		back("无效的分类 ID")
		return
	}
	if err := service.AdminDeleteCategory(id); err != nil {
		back(err.Error())
		return
	}
	c.Redirect(http.StatusFound, catListURL("ok", "1", page))
}

// ---- 标签管理 ----

// tagCtx 从行内表单隐藏域取列表上下文（搜索词/孤儿筛选/页码），操作后原样带回
func tagCtx(c *gin.Context) (string, bool, int) {
	q := c.PostForm("q")
	orphan := c.PostForm("orphan") == "1"
	page, _ := strconv.Atoi(c.PostForm("page"))
	if page < 1 {
		page = 1
	}
	return q, orphan, page
}

// tagListURL 标签列表页地址（保留搜索/筛选/页码上下文）
func tagListURL(q string, orphan bool, page int) string {
	v := url.Values{}
	if q != "" {
		v.Set("q", q)
	}
	if orphan {
		v.Set("orphan", "1")
	}
	if page > 1 {
		v.Set("page", strconv.Itoa(page))
	}
	if len(v) == 0 {
		return "/admin/tags"
	}
	return "/admin/tags?" + v.Encode()
}

// tagRedirect 带 err 或 msg 提示回跳列表（上下文不丢）
func tagRedirect(c *gin.Context, q string, orphan bool, page int, key, msg string) {
	v := url.Values{}
	if q != "" {
		v.Set("q", q)
	}
	if orphan {
		v.Set("orphan", "1")
	}
	if page > 1 {
		v.Set("page", strconv.Itoa(page))
	}
	v.Set(key, msg)
	c.Redirect(http.StatusFound, "/admin/tags?"+v.Encode())
}

func (a *App) AdminTags(c *gin.Context) {
	page := adminPage(c)
	q := c.Query("q")
	orphan := c.Query("orphan") == "1"
	tags, total := service.AdminTagsPage(q, orphan, page, adminPageSize)
	data := AdminTagsData{
		AdminBase:   a.adminBase("tags"),
		Tags:        tags,
		Q:           q,
		Orphan:      orphan,
		OrphanCount: service.AdminOrphanTagCount(),
		Total:       total,
		Page:        page,
		TotalPages:  (total + adminPageSize - 1) / adminPageSize,
		PageURL:     "/admin/tags",
		PageQuery:   pageQuery(c, "q", "orphan"),
	}
	if m := c.Query("msg"); m != "" {
		data.Msg = m
	}
	if m := c.Query("err"); m != "" {
		data.Err = m
	}
	a.r.RenderAdmin(c, http.StatusOK, "admin_tags", data)
}

// tagNameValid 标签名合法性（创建/重命名/合并目标共用）
func tagNameValid(name string) (string, bool) {
	n := len([]rune(name))
	switch {
	case n == 0:
		return "标签名不能为空", false
	case n > 30:
		return "标签名不能超过 30 个字", false
	}
	return "", true
}

// AdminTagCreate 新建标签
func (a *App) AdminTagCreate(c *gin.Context) {
	q, orphan, page := tagCtx(c)
	name := strings.TrimSpace(c.PostForm("name"))
	if msg, ok := tagNameValid(name); !ok {
		tagRedirect(c, q, orphan, page, "err", msg)
		return
	}
	if dup, err := model.TagNameExists(name, 0); err == nil && dup {
		tagRedirect(c, q, orphan, page, "err", "标签已存在："+name)
		return
	}
	if err := service.AdminCreateTag(name); err != nil {
		tagRedirect(c, q, orphan, page, "err", "创建失败，请稍后再试")
		return
	}
	c.Redirect(http.StatusFound, tagListURL(q, orphan, page))
}

func (a *App) AdminTagRename(c *gin.Context) {
	q, orphan, page := tagCtx(c)
	id, err := strconv.Atoi(c.Param("id"))
	name := strings.TrimSpace(c.PostForm("name"))
	if err != nil {
		tagRedirect(c, q, orphan, page, "err", "无效的标签 ID")
		return
	}
	if msg, ok := tagNameValid(name); !ok {
		tagRedirect(c, q, orphan, page, "err", msg)
		return
	}
	if dup, err := model.TagNameExists(name, id); err == nil && dup {
		tagRedirect(c, q, orphan, page, "err", "标签已存在："+name+"，如需合并请用本行的“合并到”操作")
		return
	}
	if err := service.AdminRenameTag(id, name); err != nil {
		tagRedirect(c, q, orphan, page, "err", "重命名失败，请稍后再试")
		return
	}
	c.Redirect(http.StatusFound, tagListURL(q, orphan, page))
}

func (a *App) AdminTagDelete(c *gin.Context) {
	q, orphan, page := tagCtx(c)
	if id, err := strconv.Atoi(c.Param("id")); err == nil {
		if err := service.AdminDeleteTag(id); err != nil {
			tagRedirect(c, q, orphan, page, "err", "删除失败，请稍后再试")
			return
		}
	}
	c.Redirect(http.StatusFound, tagListURL(q, orphan, page))
}

// AdminTagMerge 把该标签的资源关联全部转移给已存在的目标标签，然后删除该标签
func (a *App) AdminTagMerge(c *gin.Context) {
	q, orphan, page := tagCtx(c)
	srcID, err := strconv.Atoi(c.Param("id"))
	target := strings.TrimSpace(c.PostForm("target"))
	if err != nil {
		tagRedirect(c, q, orphan, page, "err", "无效的标签 ID")
		return
	}
	if msg, ok := tagNameValid(target); !ok {
		tagRedirect(c, q, orphan, page, "err", "目标"+msg)
		return
	}
	if err := service.AdminMergeTag(srcID, target); err != nil {
		tagRedirect(c, q, orphan, page, "err", err.Error())
		return
	}
	c.Redirect(http.StatusFound, tagListURL(q, orphan, page))
}

// AdminTagBatchDelete 批量删除所选标签（关联同时解除）
func (a *App) AdminTagBatchDelete(c *gin.Context) {
	q, orphan, page := tagCtx(c)
	ids := make([]int, 0, len(c.PostFormArray("ids")))
	for _, s := range c.PostFormArray("ids") {
		if n, e := strconv.Atoi(s); e == nil {
			ids = append(ids, n)
		}
	}
	if len(ids) == 0 {
		tagRedirect(c, q, orphan, page, "err", "请先勾选要删除的标签")
		return
	}
	if err := service.AdminDeleteTags(ids); err != nil {
		tagRedirect(c, q, orphan, page, "err", "批量删除失败，请稍后再试")
		return
	}
	c.Redirect(http.StatusFound, tagListURL(q, orphan, page))
}

// AdminTagsCleanOrphans 一键清理无任何资源关联的孤儿标签
func (a *App) AdminTagsCleanOrphans(c *gin.Context) {
	q, orphan, page := tagCtx(c)
	n, err := service.AdminCleanOrphanTags()
	if err != nil {
		tagRedirect(c, q, orphan, page, "err", "清理失败，请稍后再试")
		return
	}
	tagRedirect(c, q, orphan, page, "msg", fmt.Sprintf("已清理 %d 个无关联标签", n))
}

// AdminTagsSuggest 标签输入提示（新增/编辑资源表单的自动补全，JSON）
func (a *App) AdminTagsSuggest(c *gin.Context) {
	q := strings.TrimSpace(c.Query("q"))
	if q == "" || len([]rune(q)) > 30 {
		c.JSON(http.StatusOK, []string{})
		return
	}
	c.JSON(http.StatusOK, service.AdminSuggestTags(q))
}
