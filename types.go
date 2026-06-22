package main

import (
	"time"

	"github.com/xpzouying/xiaohongshu-mcp/xiaohongshu"
)

// HTTP API 响应类型

// ErrorResponse 错误响应
type ErrorResponse struct {
	Error   string `json:"error"`
	Code    string `json:"code"`
	Details any    `json:"details,omitempty"`
}

// SuccessResponse 成功响应
type SuccessResponse struct {
	Success bool   `json:"success"`
	Data    any    `json:"data"`
	Message string `json:"message,omitempty"`
}

// MCP 相关类型（用于内部转换）

// MCPToolResult MCP 工具结果（内部使用）
type MCPToolResult struct {
	Content []MCPContent `json:"content"`
	IsError bool         `json:"isError,omitempty"`
}

// MCPContent MCP 内容（内部使用）
type MCPContent struct {
	Type     string `json:"type"`
	Text     string `json:"text"`
	MimeType string `json:"mimeType"`
	Data     string `json:"data"`
}

// CommentLoadConfig 评论加载配置
type CommentLoadConfig struct {
	// 是否点击"更多回复"按钮
	ClickMoreReplies bool `json:"click_more_replies,omitempty"`
	// 回复数量阈值，超过这个数量的"更多"按钮将被跳过（0表示不跳过任何）
	MaxRepliesThreshold int `json:"max_replies_threshold,omitempty"`
	// 最大加载评论数（.parent-comment数量），0表示加载所有
	MaxCommentItems int `json:"max_comment_items,omitempty"`
	// 滚动速度等级: slow(慢速), normal(正常), fast(快速)
	ScrollSpeed string `json:"scroll_speed,omitempty"`
}

// FeedDetailRequest Feed详情请求
type FeedDetailRequest struct {
	FeedID          string             `json:"feed_id" binding:"required"`
	XsecToken       string             `json:"xsec_token" binding:"required"`
	LoadAllComments bool               `json:"load_all_comments,omitempty"`
	CommentConfig   *CommentLoadConfig `json:"comment_config,omitempty"`
}

type SearchFeedsRequest struct {
	Keyword string                   `json:"keyword" binding:"required"`
	Filters xiaohongshu.FilterOption `json:"filters,omitempty"`
	Limit   int                      `json:"limit,omitempty"`
}

// AnalysisCollectRequest 公域数据采集请求
type AnalysisCollectRequest struct {
	Keyword          string                   `json:"keyword" binding:"required"`
	Filters          xiaohongshu.FilterOption `json:"filters,omitempty"`
	Limit            int                      `json:"limit,omitempty"`
	LoadAllComments  bool                     `json:"load_all_comments,omitempty"`
	CommentLimit     int                      `json:"comment_limit,omitempty"`
	ClickMoreReplies bool                     `json:"click_more_replies,omitempty"`
	ReplyLimit       int                      `json:"reply_limit,omitempty"`
	ScrollSpeed      string                   `json:"scroll_speed,omitempty"`
	IntervalMs       int                      `json:"interval_ms,omitempty"`
}

// AnalysisCollectItem 单条采集结果
type AnalysisCollectItem struct {
	Feed   xiaohongshu.Feed    `json:"feed"`
	Detail *FeedDetailResponse `json:"detail,omitempty"`
}

// AnalysisCollectError 单条采集错误
type AnalysisCollectError struct {
	FeedID string `json:"feed_id,omitempty"`
	Index  int    `json:"index"`
	Error  string `json:"error"`
}

// AnalysisCollectResponse 公域数据采集响应
type AnalysisCollectResponse struct {
	Keyword        string                   `json:"keyword"`
	Filters        xiaohongshu.FilterOption `json:"filters,omitempty"`
	SearchCount    int                      `json:"search_count"`
	CollectedCount int                      `json:"collected_count"`
	SkippedCount   int                      `json:"skipped_count"`
	Errors         []AnalysisCollectError   `json:"errors,omitempty"`
	Items          []AnalysisCollectItem    `json:"items"`
}

// AnalysisTask 采集任务状态
type AnalysisTask struct {
	TaskID         string                   `json:"task_id"`
	Status         string                   `json:"status"`
	Keyword        string                   `json:"keyword"`
	Limit          int                      `json:"limit"`
	Progress       int                      `json:"progress"`
	Total          int                      `json:"total"`
	SearchCount    int                      `json:"search_count"`
	CollectedCount int                      `json:"collected_count"`
	SkippedCount   int                      `json:"skipped_count"`
	Message        string                   `json:"message,omitempty"`
	Errors         []AnalysisCollectError   `json:"errors,omitempty"`
	CreatedAt      time.Time                `json:"created_at"`
	StartedAt      *time.Time               `json:"started_at,omitempty"`
	UpdatedAt      time.Time                `json:"updated_at"`
	FinishedAt     *time.Time               `json:"finished_at,omitempty"`
	Request        AnalysisCollectRequest   `json:"request"`
	Result         *AnalysisCollectResponse `json:"result,omitempty"`
}

// AnalysisTaskCreateResponse 创建任务响应
type AnalysisTaskCreateResponse struct {
	TaskID string `json:"task_id"`
	Status string `json:"status"`
}

// AnalysisTaskStatusResponse 任务进度响应
type AnalysisTaskStatusResponse struct {
	TaskID         string                 `json:"task_id"`
	Status         string                 `json:"status"`
	Keyword        string                 `json:"keyword"`
	Limit          int                    `json:"limit"`
	Progress       int                    `json:"progress"`
	Total          int                    `json:"total"`
	SearchCount    int                    `json:"search_count"`
	CollectedCount int                    `json:"collected_count"`
	SkippedCount   int                    `json:"skipped_count"`
	Message        string                 `json:"message,omitempty"`
	Errors         []AnalysisCollectError `json:"errors,omitempty"`
	CreatedAt      time.Time              `json:"created_at"`
	StartedAt      *time.Time             `json:"started_at,omitempty"`
	UpdatedAt      time.Time              `json:"updated_at"`
	FinishedAt     *time.Time             `json:"finished_at,omitempty"`
}

// FeedDetailResponse Feed详情响应
type FeedDetailResponse struct {
	FeedID string `json:"feed_id"`
	Data   any    `json:"data"`
}

// PostCommentRequest 发表评论请求
type PostCommentRequest struct {
	FeedID    string `json:"feed_id" binding:"required"`
	XsecToken string `json:"xsec_token" binding:"required"`
	Content   string `json:"content" binding:"required"`
}

// PostCommentResponse 发表评论响应
type PostCommentResponse struct {
	FeedID  string `json:"feed_id"`
	Success bool   `json:"success"`
	Message string `json:"message"`
}

// ReplyCommentRequest 回复评论请求
type ReplyCommentRequest struct {
	FeedID    string `json:"feed_id" binding:"required"`
	XsecToken string `json:"xsec_token" binding:"required"`
	CommentID string `json:"comment_id" binding:"required_without=UserID"`
	UserID    string `json:"user_id" binding:"required_without=CommentID"`
	Content   string `json:"content" binding:"required"`
}

// ReplyCommentResponse 回复评论响应
type ReplyCommentResponse struct {
	FeedID          string `json:"feed_id"`
	TargetCommentID string `json:"target_comment_id,omitempty"`
	TargetUserID    string `json:"target_user_id,omitempty"`
	Success         bool   `json:"success"`
	Message         string `json:"message"`
}

// UserProfileRequest 用户主页请求
type UserProfileRequest struct {
	UserID    string `json:"user_id" binding:"required"`
	XsecToken string `json:"xsec_token" binding:"required"`
}

// ActionResult 通用动作响应（点赞/收藏等）
type ActionResult struct {
	FeedID  string `json:"feed_id"`
	Success bool   `json:"success"`
	Message string `json:"message"`
}
