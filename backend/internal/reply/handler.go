package reply

import (
	"net/http"
	"strconv"
	"test/internal/config"
	"test/internal/post"
	"test/pkg/response"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type Handler struct {
	service Service
}

func NewHandler(db *gorm.DB, cfg *config.Config) *Handler {
	replyRepo := NewRepository(db)
	postRepo := post.NewRepository(db)
	service := NewService(replyRepo, postRepo)
	return &Handler{service: service}
}

// CreateReply 创建回复
func (h *Handler) CreateReply(c *gin.Context) {
	var req CreateReplyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "请求参数错误: "+err.Error())
		return
	}

	userID, exists := c.Get("userID")
	if !exists {
		response.Error(c, http.StatusUnauthorized, "未授权访问")
		return
	}

	reply, err := h.service.CreateReply(&req, userID.(uint))
	if err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	response.Success(c, "回复创建成功", reply)
}

// GetRepliesByPostID 获取帖子的所有回复
func (h *Handler) GetRepliesByPostID(c *gin.Context) {
	postIDStr := c.Param("id")
	postID, err := strconv.ParseUint(postIDStr, 10, 32)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "无效的帖子ID")
		return
	}

	replies, err := h.service.GetPostReplies(uint(postID))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, "获取回复成功", replies)
}

// UpdateReply 更新回复
func (h *Handler) UpdateReply(c *gin.Context) {
	replyIDStr := c.Param("id")
	replyID, err := strconv.ParseUint(replyIDStr, 10, 32)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "无效的回复ID")
		return
	}

	var req UpdateReplyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "请求参数错误: "+err.Error())
		return
	}

	userID, exists := c.Get("userID")
	if !exists {
		response.Error(c, http.StatusUnauthorized, "未授权访问")
		return
	}

	reply, err := h.service.UpdateReply(uint(replyID), userID.(uint), &req)
	if err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	response.Success(c, "回复更新成功", reply)
}

// DeleteReply 删除回复
func (h *Handler) DeleteReply(c *gin.Context) {
	replyIDStr := c.Param("id")
	replyID, err := strconv.ParseUint(replyIDStr, 10, 32)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "无效的回复ID")
		return
	}

	userID, exists := c.Get("userID")
	if !exists {
		response.Error(c, http.StatusUnauthorized, "未授权访问")
		return
	}

	err = h.service.DeleteReply(uint(replyID), userID.(uint))
	if err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	response.Success(c, "回复删除成功", nil)
}

// CreateNestedReply 创建嵌套回复
func (h *Handler) CreateNestedReply(c *gin.Context) {
	parentIDStr := c.Param("id")
	parentID, err := strconv.ParseUint(parentIDStr, 10, 32)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "无效的父回复ID")
		return
	}

	var req struct {
		Content string `json:"content" binding:"required,min=1,max=1024"`
		PostID  uint   `json:"post_id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "请求参数错误: "+err.Error())
		return
	}

	userID, exists := c.Get("userID")
	if !exists {
		response.Error(c, http.StatusUnauthorized, "未授权访问")
		return
	}

	// 构造创建回复请求
	createReq := &CreateReplyRequest{
		Content:  req.Content,
		PostID:   req.PostID,
		ParentID: &[]uint{uint(parentID)}[0], // 转换为指针
	}

	reply, err := h.service.CreateReply(createReq, userID.(uint))
	if err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	response.Success(c, "嵌套回复创建成功", reply)
}
