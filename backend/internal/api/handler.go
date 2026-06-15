package api

import (
	"ai-chat-agent/internal/model"
	"ai-chat-agent/internal/service"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type AgentHandler struct {
	agentRepo interface {
		Create(req model.CreateAgentRequest) (*model.Agent, error)
		Update(id string, req model.UpdateAgentRequest) (*model.Agent, error)
		Delete(id string) error
		GetByID(id string) (*model.Agent, error)
		List() ([]*model.Agent, error)
	}
	chatSvc *service.ChatService
}

func NewAgentHandler(agentRepo interface {
	Create(req model.CreateAgentRequest) (*model.Agent, error)
	Update(id string, req model.UpdateAgentRequest) (*model.Agent, error)
	Delete(id string) error
	GetByID(id string) (*model.Agent, error)
	List() ([]*model.Agent, error)
}, chatSvc *service.ChatService) *AgentHandler {
	return &AgentHandler{agentRepo: agentRepo, chatSvc: chatSvc}
}

func (h *AgentHandler) List(c *gin.Context) {
	agents, err := h.agentRepo.List()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if agents == nil {
		agents = []*model.Agent{}
	}
	c.JSON(http.StatusOK, agents)
}

func (h *AgentHandler) GetByID(c *gin.Context) {
	id := c.Param("id")
	agent, err := h.agentRepo.GetByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "agent not found"})
		return
	}
	c.JSON(http.StatusOK, agent)
}

func (h *AgentHandler) Create(c *gin.Context) {
	var req model.CreateAgentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	agent, err := h.agentRepo.Create(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, agent)
}

func (h *AgentHandler) Update(c *gin.Context) {
	id := c.Param("id")
	var req model.UpdateAgentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	agent, err := h.agentRepo.Update(id, req)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "agent not found"})
		return
	}
	c.JSON(http.StatusOK, agent)
}

func (h *AgentHandler) Delete(c *gin.Context) {
	id := c.Param("id")
	if err := h.agentRepo.Delete(id); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "agent not found"})
		return
	}
	c.JSON(http.StatusNoContent, nil)
}

func (h *AgentHandler) PreviewPrompt(c *gin.Context) {
	id := c.Param("id")
	prompt, err := h.chatSvc.BuildSystemPromptPreview(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "agent not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"prompt": prompt})
}

type ChatHandler struct {
	chatSvc *service.ChatService
}

func NewChatHandler(chatSvc *service.ChatService) *ChatHandler {
	return &ChatHandler{chatSvc: chatSvc}
}

func (h *ChatHandler) Chat(c *gin.Context) {
	var req model.ChatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 从 header 或 query 获取 userID，简化处理
	userID := c.GetHeader("X-User-ID")
	if userID == "" {
		userID = c.Query("user_id")
	}
	if userID == "" {
		userID = "default"
	}

	resp, err := h.chatSvc.Chat(req.AgentID, userID, req.Message)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, resp)
}

type MemoryHandler struct {
	memSvc *service.MemoryService
}

func NewMemoryHandler(memSvc *service.MemoryService) *MemoryHandler {
	return &MemoryHandler{memSvc: memSvc}
}

func (h *MemoryHandler) ListDailyMemories(c *gin.Context) {
	agentID := c.Param("id")
	userID := c.DefaultQuery("user_id", "default")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 50 {
		pageSize = 10
	}

	mems, total, err := h.memSvc.ListDailyMemories(agentID, userID, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if mems == nil {
		mems = []*model.DailyMemory{}
	}
	c.JSON(http.StatusOK, gin.H{
		"data":  mems,
		"total": total,
		"page":  page,
	})
}

func (h *MemoryHandler) ListMessages(c *gin.Context) {
	agentID := c.Param("id")
	userID := c.DefaultQuery("user_id", "default")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	msgs, total, err := h.memSvc.ListMessages(agentID, userID, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if msgs == nil {
		msgs = []*model.ChatMessage{}
	}
	c.JSON(http.StatusOK, gin.H{
		"data":  msgs,
		"total": total,
		"page":  page,
	})
}

func (h *MemoryHandler) QueryDailyMemory(c *gin.Context) {
	var req model.MemoryQueryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	result, err := h.memSvc.QueryDailyMemory(req.AgentID, req.UserID, req.Date)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"result": result})
}
