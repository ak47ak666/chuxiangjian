package main

import (
	"ai-chat-agent/internal/api"
	"ai-chat-agent/internal/repository"
	"ai-chat-agent/internal/service"
	"ai-chat-agent/internal/wechat"
	"bufio"
	"embed"
	"io/fs"
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

//go:embed all:frontend-dist
var frontendFS embed.FS

func init() {
	f, err := os.Open(".env")
	if err != nil {
		return
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.SplitN(line, "=", 2)
		if len(parts) == 2 {
			key := strings.TrimSpace(parts[0])
			val := strings.TrimSpace(parts[1])
			if os.Getenv(key) == "" {
				os.Setenv(key, val)
			}
		}
	}
}

func main() {
	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = "./data/chat.db"
	}

	if err := repository.InitDB(dbPath); err != nil {
		log.Fatalf("failed to init db: %v", err)
	}
	defer repository.CloseDB()

	agentRepo := repository.NewAgentRepo()
	memRepo := repository.NewMemoryRepo()
	llm := service.NewLLMService()
	promptB := service.NewPromptBuilder()
	memSvc := service.NewMemoryService(memRepo, promptB, llm)
	chatSvc := service.NewChatService(agentRepo, memRepo, promptB, memSvc, llm)

	wechat.SetChatService(chatSvc)
	wechat.SetBackfillTrigger(memSvc)

	wechatClient := wechat.NewClient(wechat.DefaultBaseURL, "")
	wechatHandler := wechat.NewWeChatHandler(wechatClient)

	if err := wechat.RestoreConnection(); err != nil {
		log.Printf("[wechat] restore connection warning: %v", err)
	}

	r := gin.Default()

	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization", "X-User-ID"},
		AllowCredentials: true,
	}))

	// API 路由
	apiV1 := r.Group("/api/v1")
	{
		agentHandler := api.NewAgentHandler(agentRepo, chatSvc)
		chatHandler := api.NewChatHandler(chatSvc)
		memoryHandler := api.NewMemoryHandler(memSvc)

		apiV1.GET("/agents", agentHandler.List)
		apiV1.GET("/agents/:id", agentHandler.GetByID)
		apiV1.POST("/agents", agentHandler.Create)
		apiV1.PUT("/agents/:id", agentHandler.Update)
		apiV1.DELETE("/agents/:id", agentHandler.Delete)
		apiV1.GET("/agents/:id/preview", agentHandler.PreviewPrompt)
		apiV1.POST("/chat", chatHandler.Chat)
		apiV1.GET("/agents/:id/memories/daily", memoryHandler.ListDailyMemories)
		apiV1.GET("/agents/:id/memories/messages", memoryHandler.ListMessages)
		apiV1.POST("/memory/query", memoryHandler.QueryDailyMemory)

		wechatHandler.RegisterRoutes(apiV1)
		apiV1.POST("/agents/active", wechat.SetActiveAgent)
		apiV1.GET("/health", func(c *gin.Context) {
			c.JSON(200, gin.H{"status": "ok"})
		})
	}

	// 嵌入前端静态文件
	frontendSub, _ := fs.Sub(frontendFS, "frontend-dist")
	assetsSub, _ := fs.Sub(frontendSub, "assets")
	r.StaticFS("/assets", http.FS(assetsSub))

	// SPA 回退：所有非 /api 的请求返回 index.html
	r.NoRoute(func(c *gin.Context) {
		if strings.HasPrefix(c.Request.URL.Path, "/api") {
			c.Status(http.StatusNotFound)
			return
		}
		indexHTML, err := frontendFS.ReadFile("frontend-dist/index.html")
		if err != nil {
			c.Status(http.StatusNotFound)
			return
		}
		c.Data(http.StatusOK, "text/html; charset=utf-8", indexHTML)
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("server starting on :%s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatalf("failed to start server: %v", err)
	}
}
