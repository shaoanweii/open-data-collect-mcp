package main

import (
	"context"
	"fmt"
	"net/http"
	"sync/atomic"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/xpzouying/xiaohongshu-mcp/xiaohongshu"
)

const (
	defaultAnalysisLimit      = 5
	maxAnalysisLimit          = 20
	defaultAnalysisIntervalMs = 1500
	maxAnalysisIntervalMs     = 10000
	defaultCommentLimit       = 20
	defaultReplyLimit         = 10
)

var analysisTaskSeq uint64

// analysisSearchHandler 面向前端分析台的搜索接口
func (s *AppServer) analysisSearchHandler(c *gin.Context) {
	s.searchFeedsHandler(c)
}

// analysisFeedDetailHandler 面向前端分析台的详情接口
func (s *AppServer) analysisFeedDetailHandler(c *gin.Context) {
	s.getFeedDetailHandler(c)
}

// analysisCreateTaskHandler 创建异步采集任务
func (s *AppServer) analysisCreateTaskHandler(c *gin.Context) {
	var req AnalysisCollectRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, "INVALID_REQUEST",
			"请求参数错误", err.Error())
		return
	}

	now := time.Now()
	taskID := newAnalysisTaskID()
	task := &AnalysisTask{
		TaskID:    taskID,
		Status:    "pending",
		Keyword:   req.Keyword,
		Limit:     normalizeAnalysisLimit(req.Limit),
		Message:   "任务已创建，等待执行",
		CreatedAt: now,
		UpdatedAt: now,
		Request:   req,
	}

	s.analysisTasksMu.Lock()
	s.analysisTasks[taskID] = task
	s.analysisTasksMu.Unlock()

	go s.runAnalysisTask(taskID)

	c.Set("account", "ai-report")
	respondSuccess(c, AnalysisTaskCreateResponse{
		TaskID: taskID,
		Status: task.Status,
	}, "采集任务已创建")
}

// analysisTaskStatusHandler 查询异步采集进度
func (s *AppServer) analysisTaskStatusHandler(c *gin.Context) {
	task, ok := s.getAnalysisTask(c.Param("task_id"))
	if !ok {
		respondError(c, http.StatusNotFound, "TASK_NOT_FOUND",
			"采集任务不存在", c.Param("task_id"))
		return
	}

	c.Set("account", "ai-report")
	respondSuccess(c, toAnalysisTaskStatusResponse(task), "获取采集任务进度成功")
}

// analysisTaskResultHandler 查询异步采集结果
func (s *AppServer) analysisTaskResultHandler(c *gin.Context) {
	task, ok := s.getAnalysisTask(c.Param("task_id"))
	if !ok {
		respondError(c, http.StatusNotFound, "TASK_NOT_FOUND",
			"采集任务不存在", c.Param("task_id"))
		return
	}

	if task.Status != "completed" && task.Status != "failed" {
		respondError(c, http.StatusAccepted, "TASK_NOT_FINISHED",
			"采集任务尚未完成", toAnalysisTaskStatusResponse(task))
		return
	}

	c.Set("account", "ai-report")
	respondSuccess(c, task.Result, "获取采集任务结果成功")
}

// analysisCollectHandler 串行采集搜索结果详情，避免并发触发风控
func (s *AppServer) analysisCollectHandler(c *gin.Context) {
	var req AnalysisCollectRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, "INVALID_REQUEST",
			"请求参数错误", err.Error())
		return
	}

	limit := normalizeAnalysisLimit(req.Limit)
	interval := normalizeAnalysisInterval(req.IntervalMs)

	searchResult, err := s.xiaohongshuService.SearchFeeds(c.Request.Context(), req.Keyword, req.Filters)
	if err != nil {
		respondError(c, http.StatusInternalServerError, "SEARCH_FEEDS_FAILED",
			"搜索Feeds失败", err.Error())
		return
	}

	response := AnalysisCollectResponse{
		Keyword:     req.Keyword,
		Filters:     req.Filters,
		SearchCount: len(searchResult.Feeds),
		Items:       make([]AnalysisCollectItem, 0, limit),
	}

	config := buildAnalysisCommentConfig(req)

	for index, feed := range searchResult.Feeds {
		if len(response.Items) >= limit {
			break
		}

		if feed.ModelType != "note" || feed.ID == "" || feed.XsecToken == "" {
			response.SkippedCount++
			continue
		}

		detail, err := s.xiaohongshuService.GetFeedDetailWithConfig(
			c.Request.Context(),
			feed.ID,
			feed.XsecToken,
			req.LoadAllComments,
			config,
		)
		if err != nil {
			response.Errors = append(response.Errors, AnalysisCollectError{
				FeedID: feed.ID,
				Index:  index,
				Error:  err.Error(),
			})
			continue
		}

		response.Items = append(response.Items, AnalysisCollectItem{
			Feed:   feed,
			Detail: detail,
		})
		response.CollectedCount++

		if interval > 0 && len(response.Items) < limit {
			time.Sleep(time.Duration(interval) * time.Millisecond)
		}
	}

	c.Set("account", "ai-report")
	respondSuccess(c, response, "公域数据采集成功")
}

func (s *AppServer) runAnalysisTask(taskID string) {
	s.analysisWorker <- struct{}{}
	defer func() { <-s.analysisWorker }()

	task, ok := s.getAnalysisTask(taskID)
	if !ok {
		return
	}

	now := time.Now()
	s.updateAnalysisTask(taskID, func(t *AnalysisTask) {
		t.Status = "running"
		t.StartedAt = &now
		t.UpdatedAt = now
		t.Message = "正在搜索帖子"
	})

	req := task.Request
	limit := normalizeAnalysisLimit(req.Limit)
	interval := normalizeAnalysisInterval(req.IntervalMs)

	searchResult, err := s.xiaohongshuService.SearchFeeds(context.Background(), req.Keyword, req.Filters)
	if err != nil {
		finishedAt := time.Now()
		result := &AnalysisCollectResponse{
			Keyword: req.Keyword,
			Filters: req.Filters,
			Errors: []AnalysisCollectError{{
				Index: 0,
				Error: err.Error(),
			}},
			Items: []AnalysisCollectItem{},
		}
		s.updateAnalysisTask(taskID, func(t *AnalysisTask) {
			t.Status = "failed"
			t.Message = "搜索帖子失败"
			t.Errors = result.Errors
			t.Result = result
			t.FinishedAt = &finishedAt
			t.UpdatedAt = finishedAt
		})
		return
	}

	result := &AnalysisCollectResponse{
		Keyword:     req.Keyword,
		Filters:     req.Filters,
		SearchCount: len(searchResult.Feeds),
		Items:       make([]AnalysisCollectItem, 0, limit),
	}

	total := countCollectableFeeds(searchResult.Feeds, limit)
	s.updateAnalysisTask(taskID, func(t *AnalysisTask) {
		t.SearchCount = len(searchResult.Feeds)
		t.Total = total
		t.Message = "正在分批获取帖子详情"
		t.UpdatedAt = time.Now()
	})

	config := buildAnalysisCommentConfig(req)

	for index, feed := range searchResult.Feeds {
		if result.CollectedCount >= limit {
			break
		}

		if feed.ModelType != "note" || feed.ID == "" || feed.XsecToken == "" {
			result.SkippedCount++
			s.updateAnalysisTask(taskID, func(t *AnalysisTask) {
				t.SkippedCount = result.SkippedCount
				t.UpdatedAt = time.Now()
			})
			continue
		}

		s.updateAnalysisTask(taskID, func(t *AnalysisTask) {
			t.Message = fmt.Sprintf("正在获取第 %d/%d 条帖子详情", t.Progress+1, maxInt(t.Total, 1))
			t.UpdatedAt = time.Now()
		})

		detail, err := s.xiaohongshuService.GetFeedDetailWithConfig(
			context.Background(),
			feed.ID,
			feed.XsecToken,
			req.LoadAllComments,
			config,
		)
		if err != nil {
			result.Errors = append(result.Errors, AnalysisCollectError{
				FeedID: feed.ID,
				Index:  index,
				Error:  err.Error(),
			})
			s.updateAnalysisTask(taskID, func(t *AnalysisTask) {
				t.Errors = append([]AnalysisCollectError(nil), result.Errors...)
				t.Progress++
				t.UpdatedAt = time.Now()
			})
			continue
		}

		result.Items = append(result.Items, AnalysisCollectItem{
			Feed:   feed,
			Detail: detail,
		})
		result.CollectedCount++

		s.updateAnalysisTask(taskID, func(t *AnalysisTask) {
			t.Progress++
			t.CollectedCount = result.CollectedCount
			t.Errors = append([]AnalysisCollectError(nil), result.Errors...)
			t.UpdatedAt = time.Now()
		})

		if interval > 0 && result.CollectedCount < limit {
			time.Sleep(time.Duration(interval) * time.Millisecond)
		}
	}

	finishedAt := time.Now()
	result.Errors = append([]AnalysisCollectError(nil), result.Errors...)

	s.updateAnalysisTask(taskID, func(t *AnalysisTask) {
		t.Status = "completed"
		t.Message = "采集任务完成"
		t.Result = result
		t.SearchCount = result.SearchCount
		t.CollectedCount = result.CollectedCount
		t.SkippedCount = result.SkippedCount
		t.Errors = result.Errors
		t.FinishedAt = &finishedAt
		t.UpdatedAt = finishedAt
	})
}

func newAnalysisTaskID() string {
	seq := atomic.AddUint64(&analysisTaskSeq, 1)
	return fmt.Sprintf("analysis_%d_%d", time.Now().UnixMilli(), seq)
}

func (s *AppServer) getAnalysisTask(taskID string) (*AnalysisTask, bool) {
	s.analysisTasksMu.RLock()
	defer s.analysisTasksMu.RUnlock()

	task, ok := s.analysisTasks[taskID]
	if !ok {
		return nil, false
	}

	copied := *task
	copied.Errors = append([]AnalysisCollectError(nil), task.Errors...)
	return &copied, true
}

func (s *AppServer) updateAnalysisTask(taskID string, update func(*AnalysisTask)) {
	s.analysisTasksMu.Lock()
	defer s.analysisTasksMu.Unlock()

	task, ok := s.analysisTasks[taskID]
	if !ok {
		return
	}
	update(task)
}

func toAnalysisTaskStatusResponse(task *AnalysisTask) AnalysisTaskStatusResponse {
	return AnalysisTaskStatusResponse{
		TaskID:         task.TaskID,
		Status:         task.Status,
		Keyword:        task.Keyword,
		Limit:          task.Limit,
		Progress:       task.Progress,
		Total:          task.Total,
		SearchCount:    task.SearchCount,
		CollectedCount: task.CollectedCount,
		SkippedCount:   task.SkippedCount,
		Message:        task.Message,
		Errors:         task.Errors,
		CreatedAt:      task.CreatedAt,
		StartedAt:      task.StartedAt,
		UpdatedAt:      task.UpdatedAt,
		FinishedAt:     task.FinishedAt,
	}
}

func countCollectableFeeds(feeds []xiaohongshu.Feed, limit int) int {
	total := 0
	for _, feed := range feeds {
		if feed.ModelType == "note" && feed.ID != "" && feed.XsecToken != "" {
			total++
			if total >= limit {
				return total
			}
		}
	}
	return total
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func normalizeAnalysisLimit(limit int) int {
	if limit <= 0 {
		return defaultAnalysisLimit
	}
	if limit > maxAnalysisLimit {
		return maxAnalysisLimit
	}
	return limit
}

func normalizeAnalysisInterval(intervalMs int) int {
	if intervalMs < 0 {
		return defaultAnalysisIntervalMs
	}
	if intervalMs == 0 {
		return defaultAnalysisIntervalMs
	}
	if intervalMs > maxAnalysisIntervalMs {
		return maxAnalysisIntervalMs
	}
	return intervalMs
}

func buildAnalysisCommentConfig(req AnalysisCollectRequest) xiaohongshu.CommentLoadConfig {
	commentLimit := req.CommentLimit
	if commentLimit <= 0 {
		commentLimit = defaultCommentLimit
	}

	replyLimit := req.ReplyLimit
	if replyLimit <= 0 {
		replyLimit = defaultReplyLimit
	}

	scrollSpeed := req.ScrollSpeed
	if scrollSpeed == "" {
		scrollSpeed = "normal"
	}

	return xiaohongshu.CommentLoadConfig{
		ClickMoreReplies:    req.ClickMoreReplies,
		MaxRepliesThreshold: replyLimit,
		MaxCommentItems:     commentLimit,
		ScrollSpeed:         scrollSpeed,
	}
}
