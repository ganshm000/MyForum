package post

type CreatePostRequest struct {
	Title   string `json:"title,omitempty" binding:"required"`
	Content string `json:"content,omitempty" binding:"required"`
	TopicID uint   `json:"topic_id,omitempty" binding:"required"`
}

type UpdatePostRequest struct {
	Title   string `json:"title,omitempty" binding:"omitempty,min=1,max=1024"`
	Content string `json:"content,omitempty" binding:"omitempty,max=1024"`
}

type PostListRequest struct {
	Page     int    `form:"page,default=1" binding:"min=1"`
	PageSize int    `form:"page_size,default=10" binding:"min=1,max=100"`
	TopicID  uint   `form:"topic_id,omitempty"`
	SortBy   string `form:"sort_by,omitempty" binding:"omitempty,oneof=time hot"`
	AuthorID uint   `form:"author_id,omitempty"`
}
