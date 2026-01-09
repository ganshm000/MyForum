package main

import (
	"fmt"
	"log"
	"test/internal/admin"
	"test/internal/config"
	"test/internal/entities"
	"test/internal/post"
	"test/internal/reply"
	"test/internal/topic"
	"test/internal/user"
	"test/internal/vote"
	"test/pkg/database"
	"test/pkg/middleware"
	"test/pkg/response"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func main() {
	// 加载配置
	cfg := config.LoadConfig()
	fmt.Printf("%v", cfg)

	// 初始化数据库
	db, err := database.InitDB(cfg.Database)
	if err != nil {
		log.Fatalf("数据库初始化失败: %v", err)
	}

	// 自动创建所有数据表
	if err := database.AutoCreateTables(db, 
		&entities.User{}, 
		&entities.Post{}, 
		&entities.Topic{}, 
		&entities.Reply{}, 
		&entities.Vote{}); err != nil {
		log.Fatalf("数据表创建失败: %v", err)
	}
	// 设置Gin路由
	r := setupRouter(db, cfg)

	// 启动服务器
	log.Printf("服务器启动在端口 %s", cfg.Server.Port)
	if err := r.Run(":" + cfg.Server.Port); err != nil {
		log.Fatalf("服务器启动失败: %v", err)
	}
}

func setupRouter(db *gorm.DB, cfg *config.Config) *gin.Engine {
	r := gin.Default()
	r.Use(middleware.Cors())

	// 静态文件服务 - 提供上传的文件访问
	r.Static(cfg.Upload.BaseURL, "./uploads")

	// 初始化用户模块
	userHandler := user.NewHandler(db, cfg)

	// 初始化帖子模块
	postHandler := post.NewHandler(db, cfg)

	// 初始化话题模块
	topicHandler := topic.NewHandler(db, cfg)

	// 初始化回复模块
	replyHandler := reply.NewHandler(db, cfg)

	// 初始化投票模块
	voteHandler := vote.NewHandler(db, cfg)

	// 初始化管理员模块
	adminHandler := admin.NewHandler(admin.NewService(db))

	// 路由分组
	api := r.Group("/api/v1")
	{
		// 认证相关路由
		auth := api.Group("/auth")
		{
			auth.POST("/register", userHandler.Register)
			auth.POST("/login", userHandler.Login)
		}

		// 话题相关路由（公开）
		topics := api.Group("/topics")
		{
			topics.GET("", topicHandler.GetAllTopics)
			topics.GET("/:id", topicHandler.GetTopic)
			topics.GET("/:id/posts", topicHandler.GetTopicWithPosts)
		}

		// 需要认证的路由
		authenticated := api.Group("/")
		authenticated.Use(middleware.AuthMiddleware(cfg.JWT.Secret))
		{
			// 用户相关路由
			authenticated.GET("/users/profile", userHandler.GetProfile)
			authenticated.PUT("/users/profile", userHandler.UpdateProfile)
			authenticated.POST("/users/avatar", userHandler.UploadAvatar)
			authenticated.GET("/users/:id", userHandler.GetUserByID)

			// 帖子相关路由
			authenticated.POST("/posts", postHandler.CreatePost)
			authenticated.PUT("/posts/:id", postHandler.UpdatePost)
			authenticated.DELETE("/posts/:id", postHandler.DeletePost)

			// 话题相关路由（需要认证）
			authenticated.POST("/topics", topicHandler.CreateTopic)
			authenticated.PUT("/topics/:id", topicHandler.UpdateTopic)
			authenticated.DELETE("/topics/:id", topicHandler.DeleteTopic)

			// 回复相关路由（需要认证）
			authenticated.POST("/replies", replyHandler.CreateReply)
			authenticated.PUT("/replies/:id", replyHandler.UpdateReply)
			authenticated.DELETE("/replies/:id", replyHandler.DeleteReply)
			authenticated.POST("/replies/:id", replyHandler.CreateNestedReply)

			// 投票相关路由（需要认证）
			authenticated.POST("/votes", voteHandler.CreateVote)
			authenticated.DELETE("/votes/:targetId", voteHandler.CancelVote)
		}

		// 公开路由（无需认证）
		// 按 ID 获取帖子
		api.GET("/posts/:id", postHandler.GetPost)
		// 按用户获取帖子（支持分页 query: page, size）
		api.GET("/users/:id/posts", postHandler.ListByUser)
		// 获取用户统计信息
		api.GET("/users/:id/stats", userHandler.GetUserStats)
		// 获取所有帖子（支持分页和筛选）
		api.GET("/posts", postHandler.ListPosts)
		
		// 公开回复路由
		api.GET("/posts/:id/replies", replyHandler.GetRepliesByPostID)
		
		// 公开投票路由
		api.GET("/votes/:targetId", voteHandler.GetVoteStats)
	}

	// 管理员路由（需要认证和管理员权限）
	adminGroup := api.Group("/admin")
	adminGroup.Use(middleware.AuthMiddleware(cfg.JWT.Secret))
	adminGroup.Use(middleware.AdminMiddleware())
	{
		adminGroup.POST("/sync-posts", adminHandler.SyncPostStatsHandler)
	}

	// 健康检查
	r.GET("/health", func(c *gin.Context) {
		response.Success(c, "服务运行正常", nil)
	})

	return r
}
