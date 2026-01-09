package vote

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
	voteRepo := NewRepository(db)
	postRepo := post.NewRepository(db)
	service := NewService(voteRepo, postRepo)
	return &Handler{service: service}
}

// CreateVote 创建投票
func (h *Handler) CreateVote(c *gin.Context) {
	var req CreateVoteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "请求参数错误: "+err.Error())
		return
	}

	userID, exists := c.Get("userID")
	if !exists {
		response.Error(c, http.StatusUnauthorized, "未授权访问")
		return
	}

	vote, err := h.service.CreateVote(&req, userID.(uint))
	if err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	response.Success(c, "投票成功", vote)
}

// GetVotesByTarget 获取目标的投票列表
func (h *Handler) GetVotesByTarget(c *gin.Context) {
	targetIDStr := c.Param("targetId")
	targetID, err := strconv.ParseUint(targetIDStr, 10, 32)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "无效的目标ID")
		return
	}

	targetType := c.Query("type")
	if targetType == "" {
		response.Error(c, http.StatusBadRequest, "缺少目标类型参数")
		return
	}

	votes, err := h.service.GetVotesByTarget(uint(targetID), targetType)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, "获取投票成功", map[string]interface{}{
		"votes": votes,
		"total": len(votes),
	})
}

// CancelVote 取消投票
func (h *Handler) CancelVote(c *gin.Context) {
	targetIDStr := c.Param("targetId")
	targetID, err := strconv.ParseUint(targetIDStr, 10, 32)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "无效的目标ID")
		return
	}

	targetType := c.Query("type")
	if targetType == "" {
		response.Error(c, http.StatusBadRequest, "缺少目标类型参数")
		return
	}

	userID, exists := c.Get("userID")
	if !exists {
		response.Error(c, http.StatusUnauthorized, "未授权访问")
		return
	}

	err = h.service.CancelVote(userID.(uint), uint(targetID), targetType)
	if err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	response.Success(c, "取消投票成功", nil)
}

// GetVoteStats 获取投票统计
func (h *Handler) GetVoteStats(c *gin.Context) {
	targetIDStr := c.Param("targetId")
	targetID, err := strconv.ParseUint(targetIDStr, 10, 32)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "无效的目标ID")
		return
	}

	targetType := c.Query("type")
	if targetType == "" {
		response.Error(c, http.StatusBadRequest, "缺少目标类型参数")
		return
	}

	// 检查用户是否登录（可选）
	var voterID *uint
	if userID, exists := c.Get("userID"); exists {
		id := userID.(uint)
		voterID = &id
	}

	stats, err := h.service.GetVoteStats(uint(targetID), targetType, voterID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, "获取投票统计成功", stats)
}
