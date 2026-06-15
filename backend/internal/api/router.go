package api

import (
	"ai-chat-agent/internal/repository"
	"ai-chat-agent/internal/service"
	"ai-chat-agent/internal/wechat"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func SetupRouter(
	agentRepo *repository.AgentRepo,
	memRepo *repository.MemoryRepo,
	promptB *service.PromptBuilder,
	memSvc *service.MemoryService,
	chatSvc *service.ChatService,
	llm *service.LLMService,
	wechatHandler *wechat.WeChatHandler,
) *gin.Engine {
	r := gin.Default()

	// CORS
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization", "X-User-ID"},
		AllowCredentials: true,
	}))

	// 初始化 handlers
	agentHandler := NewAgentHandler(agentRepo, chatSvc)
	chatHandler := NewChatHandler(chatSvc)
	memoryHandler := NewMemoryHandler(memSvc)

	api := r.Group("/api/v1")
	{
		// Agent CRUD
		api.GET("/agents", agentHandler.List)
		api.GET("/agents/:id", agentHandler.GetByID)
		api.POST("/agents", agentHandler.Create)
		api.PUT("/agents/:id", agentHandler.Update)
		api.DELETE("/agents/:id", agentHandler.Delete)
		api.GET("/agents/:id/preview", agentHandler.PreviewPrompt)

		// 聊天
		api.POST("/chat", chatHandler.Chat)

		// 记忆
		api.GET("/agents/:id/memories/daily", memoryHandler.ListDailyMemories)
		api.GET("/agents/:id/memories/messages", memoryHandler.ListMessages)
		api.POST("/memory/query", memoryHandler.QueryDailyMemory)

		// 微信
		wechatHandler.RegisterRoutes(api)

		// 设置后端激活的 Agent
		api.POST("/agents/active", wechat.SetActiveAgent)
	}

	// 健康检查
	r.GET("/api/v1/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	return r
}
