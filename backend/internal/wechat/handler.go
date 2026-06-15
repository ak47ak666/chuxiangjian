package wechat

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type WeChatHandler struct {
	qrService *QRService
}

func NewWeChatHandler(client *Client) *WeChatHandler {
	return &WeChatHandler{
		qrService: NewQRService(client),
	}
}

// RegisterRoutes 注册微信相关路由
func (h *WeChatHandler) RegisterRoutes(rg *gin.RouterGroup) {
	wechat := rg.Group("/wechat")
	{
		wechat.GET("/qrcode", h.GetQRCode)
		wechat.GET("/qrcode/status", h.PollQRStatus)
		wechat.POST("/connect", h.Connect)
		wechat.POST("/disconnect", h.Disconnect)
		wechat.GET("/status", h.Status)
	}
}

// SetActiveAgent 设置后端激活的 Agent ID
// POST /api/v1/agents/active
func SetActiveAgent(c *gin.Context) {
	var req struct {
		AgentID string `json:"agent_id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "agent_id required"})
		return
	}
	SetActiveAgentID(req.AgentID)
	c.JSON(http.StatusOK, gin.H{"message": "ok", "agent_id": req.AgentID})
}

// GetQRCode 获取二维码
// GET /api/v1/wechat/qrcode
func (h *WeChatHandler) GetQRCode(c *gin.Context) {
	sessionID := uuid.New().String()
	sess, err := h.qrService.GenerateQR(sessionID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"session_id": sessionID,
		"qrcode_url": sess.QRCodeImg, // qrcode_img_content 是二维码链接/内容
		"status":     sess.Status,
	})
}

// PollQRStatus 轮询扫码状态
// GET /api/v1/wechat/qrcode/status?session_id=xxx
func (h *WeChatHandler) PollQRStatus(c *gin.Context) {
	sessionID := c.Query("session_id")
	if sessionID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "session_id required"})
		return
	}

	sess, err := h.qrService.PollStatus(sessionID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"session_id": sessionID,
		"status":     sess.Status,
		"bot_token":  sess.BotToken,
		"user_id":    sess.ILinkUserID,
		"bot_id":     sess.ILinkBotID,
	})
}

// Connect 确认连接
// POST /api/v1/wechat/connect
func (h *WeChatHandler) Connect(c *gin.Context) {
	var req struct {
		SessionID string `json:"session_id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "session_id required"})
		return
	}

	session, err := Connect(req.SessionID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":  "connected",
		"session":  session,
	})
}

// Disconnect 断开连接
// POST /api/v1/wechat/disconnect
func (h *WeChatHandler) Disconnect(c *gin.Context) {
	if err := Disconnect(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "disconnected"})
}

// Status 获取连接状态
// GET /api/v1/wechat/status
func (h *WeChatHandler) Status(c *gin.Context) {
	sess := GetActiveSession()
	if sess == nil {
		c.JSON(http.StatusOK, gin.H{
			"connected": false,
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"connected":       true,
		"bot_id":          sess.ILinkBotID,
		"user_id":         sess.ILinkUserID,
		"created_at":      sess.CreatedAt,
		"listener_status": GetListenerStatus(),
	})
}
