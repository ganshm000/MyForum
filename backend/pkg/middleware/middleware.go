package middleware

import (
	"log"
	"net/http"
	"strings"

	"test/pkg/response"
	"test/pkg/utils"

	"github.com/gin-gonic/gin"
)

// AuthMiddleware 基于JWT的认证中间件
func AuthMiddleware(secret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		token := c.GetHeader("Authorization")
		if token == "" || !strings.HasPrefix(token, "Bearer ") {
			response.Error(c, 401, "未提供有效的Token")
			c.Abort()
			return
		}
		token = strings.TrimPrefix(token, "Bearer ")
		claims, err := utils.ValidateJWT(token)
		if err != nil {
			response.Error(c, 401, "Token无效或已过期")
			log.Printf("Token validation failed: %v", err)
			c.Abort()
			return
		}
		// 将用户信息存入上下文，供后续handler使用
		c.Set("userID", claims.UserID)
		c.Set("isAdmin", claims.IsAdmin)
		c.Next()
	}
}

func Cors() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "http://localhost:5173") // 前端开发服务器地址
		c.Header("Access-Control-Allow-Methods", "POST, GET, OPTIONS, PUT, DELETE")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Requested-With")
		c.Header("Access-Control-Allow-Credentials", "true")
		c.Header("Access-Control-Max-Age", "86400") // 预检请求缓存 24 小时

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent) // 对预检请求快速返回
			return
		}
		c.Next()
	}
}

// AdminMiddleware 管理员权限检查中间件
func AdminMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		isAdmin, exists := c.Get("isAdmin")
		if !exists || !isAdmin.(bool) {
			response.Error(c, 403, "需要管理员权限")
			c.Abort()
			return
		}
		c.Next()
	}
}
