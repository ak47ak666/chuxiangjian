package wechat

import (
	"fmt"
	"log"
	"sync"
	"time"

	"ai-chat-agent/internal/repository"
)

var wechatRepo = repository.NewWeChatRepo()

// 二维码会话超时
const qrSessionTTL = 5 * time.Minute

// QRStore 二维码会话存储（内存）
type QRStore struct {
	mu       sync.RWMutex
	sessions map[string]*QRCodeSession
}

var globalQRStore = &QRStore{
	sessions: make(map[string]*QRCodeSession),
}

// CreateQR 创建二维码会话
func (s *QRStore) CreateQR(id string, resp *QRCodeResponse) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.sessions[id] = &QRCodeSession{
		QRCode:    resp.QRCode,
		QRCodeImg: resp.QRCodeImg,
		Status:    QRStatusWait,
	}
}

// GetQR 获取二维码会话
func (s *QRStore) GetQR(id string) *QRCodeSession {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.sessions[id]
}

// UpdateStatus 更新状态
func (s *QRStore) UpdateStatus(id, status string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if sess, ok := s.sessions[id]; ok {
		sess.Status = status
	}
}

// UpdateFull 更新完整信息（扫码确认后）
func (s *QRStore) UpdateFull(id string, statusResp *QRStatusResponse) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if sess, ok := s.sessions[id]; ok {
		sess.Status = statusResp.Status
		sess.BotToken = statusResp.BotToken
		sess.ILinkBotID = statusResp.ILinkBotID
		sess.BaseURL = statusResp.BaseURL
		sess.ILinkUserID = statusResp.ILinkUserID
	}
}

// Cleanup 清理过期会话
func (s *QRStore) Cleanup() {
	s.mu.Lock()
	defer s.mu.Unlock()
	for id, sess := range s.sessions {
		if sess.Status == QRStatusConfirmed || sess.Status == QRStatusExpired {
			delete(s.sessions, id)
		}
	}
}

// QRService 二维码服务
type QRService struct {
	client *Client
	store  *QRStore
}

func NewQRService(client *Client) *QRService {
	return &QRService{
		client: client,
		store:  globalQRStore,
	}
}

// GenerateQR 生成二维码
func (s *QRService) GenerateQR(sessionID string) (*QRCodeSession, error) {
	// 获取本地已有 token 列表（一定要初始化为空数组，不能是 nil）
	localTokens := make([]string, 0)
	if activeSession := GetActiveSession(); activeSession != nil {
		localTokens = append(localTokens, activeSession.BotToken)
	}

	// bot_type 固定为 "3"，见官方包 DEFAULT_ILINK_BOT_TYPE
	resp, err := s.client.FetchQRCode("3", localTokens)
	if err != nil {
		return nil, fmt.Errorf("fetch qrcode: %w", err)
	}

	s.store.CreateQR(sessionID, resp)
	return s.store.GetQR(sessionID), nil
}

// PollStatus 轮询扫码状态（单次）
func (s *QRService) PollStatus(sessionID string) (*QRCodeSession, error) {
	sess := s.store.GetQR(sessionID)
	if sess == nil {
		return nil, fmt.Errorf("session not found")
	}

	statusResp, err := s.client.PollQRStatus(sess.QRCode, "")
	if err != nil {
		return nil, err
	}

	if statusResp.Status == QRStatusConfirmed {
		s.store.UpdateFull(sessionID, statusResp)
	} else {
		s.store.UpdateStatus(sessionID, statusResp.Status)
	}

	return s.store.GetQR(sessionID), nil
}

// ===== 全局连接状态 =====

// 监听器状态
const (
	ListenerStatusRunning = "running"
	ListenerStatusPaused  = "paused"  // session 过期，暂停中
	ListenerStatusStopped = "stopped"
)

var (
	activeMu       sync.RWMutex
	activeSession  *WeChatSession
	activeAgentID  string
	listenerStop   chan struct{}
	listenerStatus string
)

func GetActiveSession() *WeChatSession {
	activeMu.RLock()
	defer activeMu.RUnlock()
	return activeSession
}

func SetActiveSession(s *WeChatSession) {
	activeMu.Lock()
	defer activeMu.Unlock()
	activeSession = s
}

func ClearActiveSession() {
	activeMu.Lock()
	defer activeMu.Unlock()
	activeSession = nil
}

// SetListenerStatus 设置监听器状态
func SetListenerStatus(status string) {
	activeMu.Lock()
	defer activeMu.Unlock()
	listenerStatus = status
}

// GetListenerStatus 获取监听器状态
func GetListenerStatus() string {
	activeMu.RLock()
	defer activeMu.RUnlock()
	return listenerStatus
}

// SetActiveAgentID 设置后端激活的 Agent ID（同时持久化到数据库）
func SetActiveAgentID(id string) {
	activeMu.Lock()
	defer activeMu.Unlock()
	activeAgentID = id
	// 同步写入数据库，重启后可恢复
	if err := wechatRepo.UpdateActiveAgent(id); err != nil {
		log.Printf("[wechat] save active agent warning: %v", err)
	}
}

// GetActiveAgentID 获取后端激活的 Agent ID
// 先从内存读，内存为空时从数据库回退读取
func GetActiveAgentID() string {
	activeMu.RLock()
	id := activeAgentID
	activeMu.RUnlock()

	if id != "" {
		return id
	}

	// 内存没有，从数据库读
	conn, err := wechatRepo.Get()
	if err == nil && conn.ActiveAgentID != "" {
		// 回填到内存
		activeMu.Lock()
		activeAgentID = conn.ActiveAgentID
		activeMu.Unlock()
		return conn.ActiveAgentID
	}

	return ""
}

// Connect 确认连接并启动消息监听
func Connect(sessionID string) (*WeChatSession, error) {
	sess := globalQRStore.GetQR(sessionID)
	if sess == nil || sess.Status != QRStatusConfirmed {
		return nil, fmt.Errorf("qr code not confirmed yet")
	}

	baseURL := sess.BaseURL
	if baseURL == "" {
		baseURL = DefaultBaseURL
	}

	wechatSession := &WeChatSession{
		BotToken:    sess.BotToken,
		ILinkBotID:  sess.ILinkBotID,
		BaseURL:     baseURL,
		ILinkUserID: sess.ILinkUserID,
		Connected:   true,
		CreatedAt:   time.Now().Format(time.RFC3339),
	}

	// 创建带 token 的客户端
	client := NewClient(baseURL, sess.BotToken)

	// 通知服务端启动
	if err := client.NotifyStart(); err != nil {
		log.Printf("[wechat] notifyStart warning: %v", err)
	}

	// 保存全局 session
	SetActiveSession(wechatSession)

	// 存入数据库
	dbConn := &repository.WeChatConnection{
		BotToken:    sess.BotToken,
		ILinkBotID:  sess.ILinkBotID,
		ILinkUserID: sess.ILinkUserID,
		BaseURL:     baseURL,
		Connected:   true,
	}
	if err := wechatRepo.Save(dbConn); err != nil {
		log.Printf("[wechat] save connection to db warning: %v", err)
	}

	// 启动消息监听（带自动重启）
	listenerStop = make(chan struct{})
	runListener(client, wechatSession, listenerStop, "")

	log.Printf("[wechat] connected: bot_id=%s user_id=%s", sess.ILinkBotID, sess.ILinkUserID)
	return wechatSession, nil
}

// RestoreConnection 从数据库恢复连接（启动时调用）
func RestoreConnection() error {
	conn, err := wechatRepo.Get()
	if err != nil {
		return nil // 没有历史连接，正常
	}
	if !conn.Connected || conn.BotToken == "" {
		return nil
	}

	log.Printf("[wechat] restoring connection: bot_id=%s", conn.ILinkBotID)

	baseURL := conn.BaseURL
	if baseURL == "" {
		baseURL = DefaultBaseURL
	}

	wechatSession := &WeChatSession{
		BotToken:    conn.BotToken,
		ILinkBotID:  conn.ILinkBotID,
		BaseURL:     baseURL,
		ILinkUserID: conn.ILinkUserID,
		Connected:   true,
		CreatedAt:   conn.CreatedAt.Format(time.RFC3339),
	}

	client := NewClient(baseURL, conn.BotToken)

	if err := client.NotifyStart(); err != nil {
		log.Printf("[wechat] restore notifyStart warning: %v", err)
	}

	SetActiveSession(wechatSession)

	// 恢复激活的 Agent
	if conn.ActiveAgentID != "" {
		SetActiveAgentID(conn.ActiveAgentID)
		log.Printf("[wechat] restored active agent: %s", conn.ActiveAgentID)
	}

	listenerStop = make(chan struct{})
	runListener(client, wechatSession, listenerStop, conn.GetUpdatesBuf)

	log.Println("[wechat] connection restored")
	return nil
}

// Disconnect 断开连接
func Disconnect() error {
	sess := GetActiveSession()
	if sess == nil {
		return nil
	}

	if listenerStop != nil {
		close(listenerStop)
		listenerStop = nil
	}

	client := NewClient(sess.BaseURL, sess.BotToken)
	if err := client.NotifyStop(); err != nil {
		log.Printf("[wechat] notifyStop warning: %v", err)
	}

	ClearActiveSession()
	wechatRepo.Delete()

	log.Println("[wechat] disconnected")
	return nil
}
