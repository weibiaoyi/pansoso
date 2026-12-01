package service

import (
	"errors"
	"fmt"
	"sync"
	"time"

	"pansoso/model"
)

// ---- AI 批量生成（异步任务 + 进度轮询；单进程内存态，同时只允许一个任务）----

const (
	batchConcurrency = 3  // 并发调用数（兼顾硅基流动限速与吞吐）
	batchMaxErrors   = 20 // 进度里保留的错误明细条数上限
	batchMaxLimit    = 500
)

// batchCatMode 分类应用策略
const (
	catKeep      = 0 // 不修改分类
	catFillOnly  = 1 // 仅未分类资源应用 AI 分类（推荐）
	catOverwrite = 2 // 所有资源应用 AI 分类（覆盖人工设置）
)

// batchState 当前批量任务状态（进程内存态；重启即清零，任务随进程终止）
type batchState struct {
	mu        sync.Mutex
	Running   bool
	Total     int
	Done      int
	OK        int
	Fail      int
	StartedAt time.Time
	Finished  bool
	Errors    []string
}

var batch batchState

// StartBatchAISEO 启动批量生成任务：scope "missing"=仅 SEO 为空 "all"=全部重新生成；
// limit 每次处理条数；catMode 分类应用策略。立即返回，任务在后台 goroutine 执行。
func StartBatchAISEO(scope string, limit, catMode int) error {
	cfg, cats, err := llmReady()
	if err != nil {
		return err
	}
	if limit < 1 || limit > batchMaxLimit {
		return fmt.Errorf("处理数量须在 1-%d 之间", batchMaxLimit)
	}
	regen := scope == "all"

	batch.mu.Lock()
	if batch.Running {
		batch.mu.Unlock()
		return errors.New("已有批量任务正在进行中，请等待完成后再启动")
	}
	batch.mu.Unlock()

	ids, err := model.ListIDsForBatch(regen, limit)
	if err != nil {
		return fmt.Errorf("查询候选资源失败：%v", err)
	}
	if len(ids) == 0 {
		if regen {
			return errors.New("没有符合条件的资源")
		}
		return errors.New("没有 SEO 未生成的资源，全部已生成")
	}

	batch.mu.Lock()
	batch.Running = true
	batch.Total = len(ids)
	batch.Done, batch.OK, batch.Fail = 0, 0, 0
	batch.StartedAt = time.Now()
	batch.Finished = false
	batch.Errors = nil
	batch.mu.Unlock()

	go runBatch(cfg, cats, ids, catMode)
	return nil
}

// StartBatchAISEOWithIDs 按列表页勾选的 ID 启动批量生成；
// 分类策略固定不修改（分类由列表行内下拉单独维护）
func StartBatchAISEOWithIDs(ids []int) error {
	cfg, cats, err := llmReady()
	if err != nil {
		return err
	}
	if len(ids) == 0 {
		return errors.New("请先勾选要生成的资源")
	}
	if len(ids) > batchMaxLimit {
		return fmt.Errorf("一次最多处理 %d 条", batchMaxLimit)
	}

	batch.mu.Lock()
	if batch.Running {
		batch.mu.Unlock()
		return errors.New("已有批量任务正在进行中，请等待完成后再启动")
	}
	batch.Running = true
	batch.Total = len(ids)
	batch.Done, batch.OK, batch.Fail = 0, 0, 0
	batch.StartedAt = time.Now()
	batch.Finished = false
	batch.Errors = nil
	batch.mu.Unlock()

	go runBatch(cfg, cats, ids, catKeep)
	return nil
}

// GenerateAndApplyAISEO 为单条资源同步生成并落库 SEO（列表页行内「AI」按钮）；
// 不修改分类（由行内下拉单独维护），标签与批量任务一样合并
func GenerateAndApplyAISEO(id int) (*AISeoResult, error) {
	cfg, cats, err := llmReady()
	if err != nil {
		return nil, err
	}
	r, err := model.AdminGetResource(id)
	if err != nil {
		return nil, err
	}
	var fileNames []string
	if files, err := model.FilesByResource(id); err == nil {
		for i, f := range files {
			if i >= 30 {
				break
			}
			fileNames = append(fileNames, f.Name)
		}
	}
	res, err := generateAISEO(cfg, cats, r.Title, r.Summary, r.Content, fileNames)
	if err != nil {
		return nil, err
	}
	if err := model.ApplyAIFields(id, res.SeoTitle, res.SeoDescription, res.SeoKeywords, res.Summary, catKeep); err != nil {
		return nil, err
	}
	if len(res.Tags) > 0 {
		_ = model.MergeResourceTags(id, res.Tags)
	}
	invalidateResource(id)
	return res, nil
}

// runBatch 并发执行批量生成（worker 池），逐条落库并更新进度
func runBatch(cfg *model.LLMConfig, cats []model.Category, ids []int, catMode int) {
	sem := make(chan struct{}, batchConcurrency)
	var wg sync.WaitGroup
	for _, id := range ids {
		wg.Add(1)
		sem <- struct{}{}
		go func(id int) {
			defer wg.Done()
			defer func() { <-sem }()
			processOneAISEO(cfg, cats, id, catMode)
		}(id)
	}
	wg.Wait()
	batch.mu.Lock()
	batch.Running = false
	batch.Finished = true
	batch.mu.Unlock()
}

// processOneAISEO 处理单条资源：生成 → 落库 → 更新进度；失败记录并继续
func processOneAISEO(cfg *model.LLMConfig, cats []model.Category, id int, catMode int) {
	fail := func(format string, args ...any) {
		batch.mu.Lock()
		batch.Fail++
		batch.Done++
		if len(batch.Errors) < batchMaxErrors {
			batch.Errors = append(batch.Errors, fmt.Sprintf(format, args...))
		}
		batch.mu.Unlock()
	}

	r, err := model.AdminGetResource(id)
	if err != nil {
		fail("#%d 读取资源失败：%v", id, err)
		return
	}
	var fileNames []string
	if files, err := model.FilesByResource(id); err == nil {
		for i, f := range files {
			if i >= 30 {
				break
			}
			fileNames = append(fileNames, f.Name)
		}
	}
	res, err := generateAISEO(cfg, cats, r.Title, r.Summary, r.Content, fileNames)
	if err != nil {
		fail("#%d %s 生成失败：%v", id, cutRunes(r.Title, 20), err)
		return
	}

	// 分类应用策略：AI 未选出（0）一律不改
	newCat := 0
	if res.CategoryID > 0 {
		switch catMode {
		case catOverwrite:
			newCat = res.CategoryID
		case catFillOnly:
			if r.CategoryID == 0 {
				newCat = res.CategoryID
			}
		}
	}
	if err := model.ApplyAIFields(id, res.SeoTitle, res.SeoDescription, res.SeoKeywords, res.Summary, newCat); err != nil {
		fail("#%d 落库失败：%v", id, err)
		return
	}
	if len(res.Tags) > 0 {
		if err := model.MergeResourceTags(id, res.Tags); err != nil {
			fail("#%d 标签合并失败：%v", id, err)
			return
		}
	}
	invalidateResource(id)

	batch.mu.Lock()
	batch.OK++
	batch.Done++
	batch.mu.Unlock()
}

// BatchStatus 当前任务进度（前端轮询）
func BatchStatus() map[string]any {
	batch.mu.Lock()
	defer batch.mu.Unlock()
	m := map[string]any{
		"running": batch.Running,
		"total":   batch.Total,
		"done":    batch.Done,
		"ok":      batch.OK,
		"fail":    batch.Fail,
		"errors":  batch.Errors,
	}
	if !batch.StartedAt.IsZero() {
		m["started_at"] = batch.StartedAt.Format("15:04:05")
		if batch.Finished {
			m["finished_at"] = time.Since(batch.StartedAt).Round(time.Second).String()
		}
	}
	return m
}
