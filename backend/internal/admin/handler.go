package admin

import (
	"net/http"
	"test/pkg/response"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	service Service
}

func NewHandler(service Service) *Handler {
	return &Handler{service: service}
}

// SyncPostStatsHandler 数据同步处理器
func (h *Handler) SyncPostStatsHandler(c *gin.Context) {
	err := h.service.SyncPostStats()
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "数据同步失败: "+err.Error())
		return
	}
	response.Success(c, "数据同步成功", nil)
}