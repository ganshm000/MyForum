package post

import (
	"net/http"
	"strconv"
	"test/internal/config"
	"test/pkg/response"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type Handler struct {
	service Service
}

func NewHandler(db *gorm.DB, cfg *config.Config) *Handler {
	repo := NewRepository(db)
	svc := NewService(repo)
	return &Handler{service: svc}
}

// GetPost 按 ID 获取帖子
func (h *Handler) GetPost(c *gin.Context) {
	idStr := c.Param("id")
	id64, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "无效的帖子 ID")
		return
	}

	post, err := h.service.GetByID(uint(id64))
	if err != nil {
		response.Error(c, http.StatusNotFound, "帖子未找到")
		return
	}

	response.Success(c, "获取成功", post)
}

// ListByUser 按用户获取帖子，支持分页 query: page, size
func (h *Handler) ListByUser(c *gin.Context) {
	idStr := c.Param("id")
	id64, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil || !h.service.UserExistsByID(uint(id64)) {
		response.Error(c, http.StatusBadRequest, "无效的用户 ID")
		return
	}

	pageStr := c.DefaultQuery("page", "1")
	sizeStr := c.DefaultQuery("size", "10")
	page, _ := strconv.Atoi(pageStr)
	size, _ := strconv.Atoi(sizeStr)

	posts, err := h.service.ListByOwner(uint(id64), page, size)
	if err != nil {
		response.Error(c, http.StatusNotFound, err.Error())
		return
	}

	response.Success(c, "获取成功", posts)
}

func (h *Handler) CreatePost(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists || !h.service.UserExistsByID(userID.(uint)) {
		response.Error(c, http.StatusBadRequest, "用户不存在")
		return
	}
	
	var req CreatePostRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "请求参数错误: "+err.Error())
		return
	}

	post, err := h.service.CreatePost(&req, userID.(uint))
	if err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	
	response.Success(c, "创建帖子成功", post)
}

// UpdatePost 更新帖子
func (h *Handler) UpdatePost(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "无效的帖子ID")
		return
	}

	var req UpdatePostRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "请求参数错误: "+err.Error())
		return
	}

	post, err := h.service.UpdatePost(uint(id), &req)
	if err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	response.Success(c, "更新帖子成功", post)
}

// DeletePost 删除帖子
func (h *Handler) DeletePost(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "无效的帖子ID")
		return
	}

	if err := h.service.DeletePost(uint(id)); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	response.Success(c, "删除帖子成功", nil)
}

// ListPosts 获取帖子列表（支持分页和筛选）
func (h *Handler) ListPosts(c *gin.Context) {
	var req PostListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "请求参数错误: "+err.Error())
		return
	}

	posts, total, err := h.service.ListPosts(&req)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	result := map[string]interface{}{
		"posts":       posts,
		"total":       total,
		"page":        req.Page,
		"page_size":   req.PageSize,
		"total_pages": (total + int64(req.PageSize) - 1) / int64(req.PageSize),
	}

	response.Success(c, "获取帖子列表成功", result)
}
