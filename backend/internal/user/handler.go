package user

import (
	"fmt"
	"log"
	"net/http"
	"path/filepath"
	"strconv"
	"test/internal/config"
	"test/pkg/response"
	"test/pkg/utils"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type Handler struct {
	service Service
	cfg     *config.Config
}

func NewHandler(db *gorm.DB, cfg *config.Config) *Handler {
	repo := NewRepository(db)
	service := NewService(repo, cfg.JWT.Secret)
	return &Handler{service: service, cfg: cfg}
}

// Register 用户注册
func (h *Handler) Register(c *gin.Context) {
	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "请求参数错误: "+err.Error())
		return
	}

	if err := h.service.Register(&req); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	response.Success(c, "注册成功", nil)
}

// Login 用户登录
func (h *Handler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "请求参数错误: "+err.Error())
		return
	}

	loginResp, err := h.service.Login(&req)
	if err != nil {
		response.Error(c, http.StatusUnauthorized, err.Error())
		return
	}

	response.Success(c, "登录成功", loginResp)
}

// GetProfile 获取用户信息
func (h *Handler) GetProfile(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		response.Error(c, http.StatusUnauthorized, "未授权访问")
		return
	}

	user, err := h.service.GetUserProfile(userID.(uint))
	if err != nil {
		response.Error(c, http.StatusNotFound, err.Error())
		return
	}

	response.Success(c, "获取成功", user)
}

// UpdateProfile 更新用户资料
func (h *Handler) UpdateProfile(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		response.Error(c, http.StatusUnauthorized, "未授权访问")
		return
	}

	var req UpdateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		log.Print("请求参数错误: " + err.Error())
		response.Error(c, http.StatusBadRequest, "请求参数错误: "+err.Error())
		return
	}

	user, err := h.service.UpdateProfile(userID.(uint), &req)
	if err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	response.Success(c, "更新成功", user)
}

// GetUserByID 根据ID获取用户信息
func (h *Handler) GetUserByID(c *gin.Context) {
	userIDStr := c.Param("id")
	userID, err := strconv.ParseUint(userIDStr, 10, 32)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "无效的用户ID")
		return
	}

	user, err := h.service.GetUserByID(uint(userID))
	if err != nil {
		response.Error(c, http.StatusNotFound, err.Error())
		return
	}

	response.Success(c, "获取成功", user)
}

// UploadAvatar 上传头像
func (h *Handler) UploadAvatar(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		response.Error(c, http.StatusUnauthorized, "未授权访问")
		return
	}

	log.Print("try to UploadAvatar")
	// 获取上传的文件
	file, err := c.FormFile("avatar")
	if err != nil {
		log.Print("未找到")
		response.Error(c, http.StatusBadRequest, "未找到上传文件")
		return
	}

	// 验证文件类型
	if err := utils.ValidateFileType(file, h.cfg.Upload.AllowedTypes); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	// 验证文件大小
	if err := utils.ValidateFileSize(file, h.cfg.Upload.MaxFileSize); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	// 保存文件
	filename, err := utils.SaveFile(file, h.cfg.Upload.UploadDir)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "文件保存失败: "+err.Error())
		return
	}

	// 生成访问 URL
	avatarURL := fmt.Sprintf("%s/avatars/%s", h.cfg.Upload.BaseURL, filename)

	// 更新数据库中的头像 URL
	if err := h.service.UploadAvatar(userID.(uint), avatarURL); err != nil {
		// 如果数据库更新失败，删除已上传的文件
		filePath := filepath.Join(h.cfg.Upload.UploadDir, filename)
		_ = utils.DeleteFile(filePath)
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, "头像上传成功", map[string]string{"avatar": avatarURL})
}

// GetUserStats 获取用户统计信息
func (h *Handler) GetUserStats(c *gin.Context) {
	userIDStr := c.Param("id")
	userID, err := strconv.ParseUint(userIDStr, 10, 32)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "无效的用户ID")
		return
	}

	stats, err := h.service.GetUserStats(uint(userID))
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(c, "获取用户统计成功", stats)
}
