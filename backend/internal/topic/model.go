package topic

import "test/internal/entities"

// CreateTopicRequest 创建话题请求
type CreateTopicRequest struct {
	Name        string `json:"name" binding:"required,min=1,max=100"`
	Description string `json:"description" binding:"omitempty,max=500"`
}

// UpdateTopicRequest 更新话题请求
type UpdateTopicRequest struct {
	Name        string `json:"name" binding:"omitempty,min=1,max=100"`
	Description string `json:"description" binding:"omitempty,max=500"`
}

// TopicResponse 话题响应
type TopicResponse struct {
	ID          uint                   `json:"id"`
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	CreatorID   uint                   `json:"creator_id"`
	CreatedAt   string                 `json:"created_at"`
	UpdatedAt   string                 `json:"updated_at"`
	Creator     *entities.User         `json:"creator,omitempty"`
	Posts       []entities.Post        `json:"posts,omitempty"`
	PostCount   int                    `json:"post_count"`
}

// TopicListResponse 话题列表响应
type TopicListResponse struct {
	Topics []TopicResponse `json:"topics"`
	Total  int             `json:"total"`
}

// TopicWithPostsResponse 包含帖子的话题响应
type TopicWithPostsResponse struct {
	TopicResponse
	Posts []entities.Post `json:"posts"`
}