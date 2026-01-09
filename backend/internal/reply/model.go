package reply

import "test/internal/entities"

// CreateReplyRequest 创建回复请求
type CreateReplyRequest struct {
	Content  string `json:"content" binding:"required,min=1,max=1024"`
	PostID   uint   `json:"post_id" binding:"required"`
	ParentID *uint  `json:"parent_id,omitempty"` // 用于嵌套回复，null表示顶级回复
}

// UpdateReplyRequest 更新回复请求
type UpdateReplyRequest struct {
	Content string `json:"content" binding:"required,min=1,max=1024"`
}

// ReplyResponse 回复响应
type ReplyResponse struct {
	ID        uint              `json:"id"`
	Content   string            `json:"content"`
	PostID    uint              `json:"post_id"`
	ParentID  *uint             `json:"parent_id"`
	AuthorID  uint              `json:"author_id"`
	CreatedAt string            `json:"created_at"`
	UpdatedAt string            `json:"updated_at"`
	Author    *entities.User    `json:"author,omitempty"`
	Replies   []ReplyResponse   `json:"replies,omitempty"` // 嵌套回复
	UpVotes   int               `json:"up_votes"`
	DownVotes int               `json:"down_votes"`
}

// ReplyListResponse 回复列表响应
type ReplyListResponse struct {
	Replies []ReplyResponse `json:"replies"`
	Total   int             `json:"total"`
}

// PostRepliesResponse 帖子回复响应（包含嵌套结构）
type PostRepliesResponse struct {
	PostID  uint           `json:"post_id"`
	Replies []ReplyResponse `json:"replies"`
	Total   int            `json:"total"`
}