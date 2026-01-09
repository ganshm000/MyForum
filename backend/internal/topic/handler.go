package topic

import (
	"net/http"
	"strconv"
	"test/internal/config"

	"github.com/gin-gonic/gin"
	"test/pkg/response"
	"gorm.io/gorm"
)

type Handler struct {
	service *Service
}

func NewHandler(db *gorm.DB, cfg *config.Config) *Handler {
	repo := NewRepository(db)
	service := NewService(repo)
	return &Handler{service: service}
}

// CreateTopic 创建话题
func (h *Handler) CreateTopic(c *gin.Context) {
	var req CreateTopicRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "参数错误: "+err.Error())
		return
	}

	// 获取当前用户ID
	userID, exists := c.Get("userID")
	if !exists {
		response.Error(c, http.StatusUnauthorized, "用户未登录")
		return
	}

	topic, err := h.service.CreateTopic(&req, userID.(uint))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "创建话题失败: "+err.Error())
		return
	}

	response.Success(c, "创建话题成功", topic)
}

// GetTopic 获取话题
func (h *Handler) GetTopic(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "无效的话题ID")
		return
	}

	topic, err := h.service.GetTopic(uint(id))
	if err != nil {
		response.Error(c, http.StatusNotFound, "获取话题失败: "+err.Error())
		return
	}

	response.Success(c, "获取话题成功", topic)
}

// GetAllTopics 获取所有话题
func (h *Handler) GetAllTopics(c *gin.Context) {
	topics, err := h.service.GetAllTopics()
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "获取话题列表失败: "+err.Error())
		return
	}

	response.Success(c, "获取话题列表成功", topics)
}

// UpdateTopic 更新话题
func (h *Handler) UpdateTopic(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "无效的话题ID")
		return
	}

	var req UpdateTopicRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "参数错误: "+err.Error())
		return
	}

	topic, err := h.service.UpdateTopic(uint(id), &req)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "更新话题失败: "+err.Error())
		return
	}

	response.Success(c, "更新话题成功", topic)
}

// DeleteTopic 删除话题
func (h *Handler) DeleteTopic(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "无效的话题ID")
		return
	}

	if err := h.service.DeleteTopic(uint(id)); err != nil {
		response.Error(c, http.StatusInternalServerError, "删除话题失败: "+err.Error())
		return
	}

	response.Success(c, "删除话题成功", nil)
}

// GetTopicWithPosts 获取话题及其帖子
func (h *Handler) GetTopicWithPosts(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "无效的话题ID")
		return
	}

	// 获取分页参数
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))
	_ = c.DefaultQuery("sort_by", "time") // sortBy暂时未使用

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 10
	}

	topic, err := h.service.GetTopicWithPosts(uint(id))
	if err != nil {
		response.Error(c, http.StatusNotFound, "获取话题详情失败: "+err.Error())
		return
	}

	// TODO: 实现帖子分页和排序逻辑
	// 这里暂时返回所有帖子
	response.Success(c, "获取话题详情成功", topic)
}

// GetTopicsStats 获取话题统计
func (h *Handler) GetTopicsStats(c *gin.Context) {
	count, err := h.service.GetTopicsCount()
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "获取话题统计失败: "+err.Error())
		return
	}

	stats := map[string]interface{}{
		"total_topics": count,
	}

	response.Success(c, "获取话题统计成功", stats)
}