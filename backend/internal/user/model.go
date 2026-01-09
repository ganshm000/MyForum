package user

import "test/internal/entities"

// RegisterRequest 注册请求
type RegisterRequest struct {
	Username string `json:"username" binding:"required,min=3,max=50"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
}

// LoginRequest 登录请求
type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// LoginResponse 登录响应
type LoginResponse struct {
	User  *entities.User `json:"user"`
	Token string         `json:"token"`
}

// UpdateProfileRequest 更新资料请求
type UpdateProfileRequest struct {
	Avatar string `json:"avatar" binding:"omitempty"`
	Bio    string `json:"bio" binding:"omitempty,max=500"`
}

// UserResponse 用户响应（不包含敏感信息）
type UserResponse struct {
	ID        uint   `json:"id"`
	Username  string `json:"username"`
	Email     string `json:"email"`
	Avatar    string `json:"avatar"`
	Bio       string `json:"bio"`
	UpVotes   int    `json:"up_votes"`
	DownVotes int    `json:"down_votes"`
	CreatedAt string `json:"created_at"`
}

// UserStatsResponse 用户统计响应
type UserStatsResponse struct {
	ID           uint `json:"id"`
	Username     string `json:"username"`
	PostCount    int   `json:"post_count"`
	ReplyCount   int   `json:"reply_count"`
	UpVotes      int   `json:"up_votes"`
	DownVotes    int   `json:"down_votes"`
	ReceivedUp   int   `json:"received_up"`   // 收到的赞成票
	ReceivedDown int   `json:"received_down"` // 收到的反对票
}
