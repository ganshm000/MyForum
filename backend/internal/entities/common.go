package entities

import (
	"time"
	"gorm.io/gorm"
)

// VoteType 投票类型常量
const (
	VoteTypeUp   = "up"
	VoteTypeDown = "down"
)

// TargetType 目标类型常量
const (
	TargetTypePost  = "post"
	TargetTypeUser  = "user"
	TargetTypeReply = "reply"
)

// SortBy 排序类型常量
const (
	SortByTime = "time"
	SortByHot  = "hot"
)

// PaginationRequest 分页请求结构
type PaginationRequest struct {
	Page     int `form:"page,default=1" binding:"min=1"`
	PageSize int `form:"page_size,default=10" binding:"min=1,max=100"`
}

// PaginationResponse 分页响应结构
type PaginationResponse struct {
	Page       int `json:"page"`
	PageSize   int `json:"page_size"`
	Total      int64 `json:"total"`
	TotalPages int  `json:"total_pages"`
}

// CalculateTotalPages 计算总页数
func CalculateTotalPages(total int64, pageSize int) int {
	if pageSize <= 0 {
		return 0
	}
	return int((total + int64(pageSize) - 1) / int64(pageSize))
}

// BaseModel 基础模型结构
type BaseModel struct {
	ID        uint           `gorm:"primarykey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

// Timestamp 时间戳结构
type Timestamp struct {
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// SoftDelete 软删除结构
type SoftDelete struct {
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

// VoteStats 投票统计结构
type VoteStats struct {
	UpVotes   int `json:"up_votes"`
	DownVotes int `json:"down_votes"`
}

// GetVoteScore 获取投票分数
func (vs VoteStats) GetVoteScore() int {
	return vs.UpVotes - vs.DownVotes
}

// ContentStats 内容统计结构
type ContentStats struct {
	VoteStats
	ReplyCount int `json:"reply_count,omitempty"`
}