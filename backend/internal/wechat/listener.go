package wechat

import (
	"fmt"
	"log"
	"strings"
	"time"

	"ai-chat-agent/internal/model"
)

// ChatService 接口，避免循环依赖
type ChatService interface {
	Chat(agentID, userID, message string) (*model.ChatResponse, error)
}

// BackfillTrigger 回填触发器接口
type BackfillTrigger interface {
	TriggerBackfill(agentID, userID string)
}

// startMessageListener 启动消息监听循环
func startMessageListener(client *Client, session *WeChatSession, stop chan struct{}) {
	log.Println("[wechat] message listener started")

	var buf string // get_updates_buf 游标

	// 获取 chat service（从全局变量）
	chatSvc := getChatService()

	// bot 自己的 ID（从回包中提取 @im.bot 的 ID）
	botUserID := session.ILinkBotID
	if !strings.Contains(botUserID, "@") {
		botUserID = botUserID + "@im.bot"
	}

	for {
		select {
		case <-stop:
			log.Println("[wechat] message listener stopped")
			return
		default:
		}

		// 长轮询获取消息（35s 超时）
		resp, err := client.GetUpdates(buf, LongPollTimeout)
		if err != nil {
			// 检查是否已停止
			select {
			case <-stop:
				return
			default:
			}

			// 会话过期 → 暂停 1 小时再重试
			if strings.Contains(err.Error(), "session expired") {
				log.Printf("[wechat] session expired, pausing for 1 hour...")
				SetListenerStatus(ListenerStatusPaused)
				select {
				case <-stop:
					return
				case <-time.After(SessionPauseDuration):
					log.Printf("[wechat] session pause ended, retrying...")
					SetListenerStatus(ListenerStatusRunning)
				}
				continue
			}

			log.Printf("[wechat] getUpdates error: %v, retrying...", err)
			time.Sleep(3 * time.Second)
			continue
		}

		// 更新游标
		if resp.GetUpdatesBuf != "" {
			buf = resp.GetUpdatesBuf
		}

		// 处理消息
		for _, msg := range resp.Msgs {
			// 只处理用户发送的消息
			if msg.MessageType != MessageTypeUser {
				continue
			}

			// 提取文本内容
			textContent := extractText(msg)
			if textContent == "" {
				continue
			}

			log.Printf("[wechat] received from=%s text=%s", msg.FromUserID, textContent)

			// 获取当前激活的 Agent
			agentID := GetActiveAgentID()
			if agentID == "" {
				log.Println("[wechat] no active agent, skipping")
				cid := fmt.Sprintf("ac-%d", time.Now().UnixNano())
				client.SendTextMessage(botUserID, msg.FromUserID, "还没有激活任何 Agent，请先在网页上激活一个 Agent。", cid, msg.ContextToken)
				continue
			}

			log.Printf("[wechat] using agent=%s", agentID)

			// 调用 ChatService 处理
			if chatSvc == nil {
				log.Println("[wechat] chat service not available")
				continue
			}

			// 用微信用户 ID 作为 userID
			userID := "wechat:" + msg.FromUserID

			// 发送"正在输入"状态
			go func() {
				config, err := client.GetConfig(msg.FromUserID, msg.ContextToken)
				if err == nil && config.TypingTicket != "" {
					_ = config
				}
			}()

			log.Printf("[wechat] calling chat service...")
			reply, err := chatSvc.Chat(agentID, userID, textContent)
			if err != nil {
				log.Printf("[wechat] chat error: %v", err)
				cid := fmt.Sprintf("ac-%d", time.Now().UnixNano())
				client.SendTextMessage(botUserID, msg.FromUserID, "抱歉，处理消息时出了点问题。", cid, msg.ContextToken)
				continue
			}

			log.Printf("[wechat] got reply len=%d text=%q", len(reply.Reply), reply.Reply)

			// 后台回填日记忆（不阻塞）
			if bt := getBackfillTrigger(); bt != nil {
				bt.TriggerBackfill(agentID, userID)
			}

			// 回复消息 — 每次生成新的 client_id，官方包就是这样做的
			cid := fmt.Sprintf("ac-%d", time.Now().UnixNano())
			if err := client.SendTextMessage(botUserID, msg.FromUserID, reply.Reply, cid, msg.ContextToken); err != nil {
				log.Printf("[wechat] send message error: %v", err)
			} else {
				log.Printf("[wechat] replied to=%s", msg.FromUserID)
			}
		}
	}
}

// startMessageListenerWithBuf 带 buf 游标启动（用于启动恢复）
func startMessageListenerWithBuf(client *Client, session *WeChatSession, stop chan struct{}, initialBuf string) {
	log.Println("[wechat] message listener started (with buf restore)")

	chatSvc := getChatService()

	botUserID := session.ILinkBotID
	if !strings.Contains(botUserID, "@") {
		botUserID = botUserID + "@im.bot"
	}

	var buf = initialBuf

	for {
		select {
		case <-stop:
			log.Println("[wechat] message listener stopped")
			return
		default:
		}

		resp, err := client.GetUpdates(buf, LongPollTimeout)
		if err != nil {
			select {
			case <-stop:
				return
			default:
			}

			// 会话过期 → 暂停 1 小时再重试
			if strings.Contains(err.Error(), "session expired") {
				log.Printf("[wechat] session expired, pausing for 1 hour...")
				SetListenerStatus(ListenerStatusPaused)
				select {
				case <-stop:
					return
				case <-time.After(SessionPauseDuration):
					log.Printf("[wechat] session pause ended, retrying...")
					SetListenerStatus(ListenerStatusRunning)
				}
				continue
			}

			log.Printf("[wechat] getUpdates error: %v, retrying...", err)
			time.Sleep(3 * time.Second)
			continue
		}

		if resp.GetUpdatesBuf != "" {
			buf = resp.GetUpdatesBuf
			// 持久化 buf，重启后可恢复
			wechatRepo.UpdateBuf(buf)
		}

		for _, msg := range resp.Msgs {
			if msg.MessageType != MessageTypeUser {
				continue
			}
			textContent := extractText(msg)
			if textContent == "" {
				continue
			}
			log.Printf("[wechat] received from=%s text=%s", msg.FromUserID, textContent)

			agentID := GetActiveAgentID()
			if agentID == "" {
				log.Println("[wechat] no active agent, skipping")
				cid := fmt.Sprintf("ac-%d", time.Now().UnixNano())
				client.SendTextMessage(botUserID, msg.FromUserID, "还没有激活任何 Agent，请先在网页上激活一个 Agent。", cid, msg.ContextToken)
				continue
			}
			log.Printf("[wechat] using agent=%s", agentID)

			if chatSvc == nil {
				log.Println("[wechat] chat service not available")
				continue
			}

			userID := "wechat:" + msg.FromUserID

			log.Printf("[wechat] calling chat service...")
			reply, err := chatSvc.Chat(agentID, userID, textContent)
			if err != nil {
				log.Printf("[wechat] chat error: %v", err)
				cid := fmt.Sprintf("ac-%d", time.Now().UnixNano())
				client.SendTextMessage(botUserID, msg.FromUserID, "抱歉，处理消息时出了点问题。", cid, msg.ContextToken)
				continue
			}
			log.Printf("[wechat] got reply len=%d text=%q", len(reply.Reply), reply.Reply)

			// 后台回填日记忆（不阻塞）
			if bt := getBackfillTrigger(); bt != nil {
				bt.TriggerBackfill(agentID, userID)
			}

			cid := fmt.Sprintf("ac-%d", time.Now().UnixNano())
			if err := client.SendTextMessage(botUserID, msg.FromUserID, reply.Reply, cid, msg.ContextToken); err != nil {
				log.Printf("[wechat] send message error: %v", err)
			} else {
				log.Printf("[wechat] replied to=%s", msg.FromUserID)
			}
		}
	}
}

// extractText 从消息中提取文本（支持文字和语音转文字）
func extractText(msg WeixinMessage) string {
	for _, item := range msg.ItemList {
		if item.Type == MessageItemTypeText && item.TextItem != nil {
			return strings.TrimSpace(item.TextItem.Text)
		}
		// 语音消息：微信已自动转文字，直接取 voice_item.text
		if item.Type == MessageItemTypeVoice && item.VoiceItem != nil && item.VoiceItem.Text != "" {
			return strings.TrimSpace(item.VoiceItem.Text)
		}
	}
	return ""
}

// ===== 全局 ChatService 注入 =====

var (
	globalChatService   ChatService
	globalBackfill      BackfillTrigger
)

func SetChatService(svc ChatService) {
	globalChatService = svc
}

func getChatService() ChatService {
	return globalChatService
}

func SetBackfillTrigger(bt BackfillTrigger) {
	globalBackfill = bt
}

func getBackfillTrigger() BackfillTrigger {
	return globalBackfill
}

// runListener 带自动重启的监听器包装
// 如果 goroutine panic 或意外退出，等 5 秒后自动重启
func runListener(client *Client, session *WeChatSession, stop chan struct{}, buf string) {
	go func() {
		for {
			log.Println("[wechat] listener goroutine starting...")

			// 带 recover 保护执行
			done := make(chan struct{})
			go func() {
				defer func() {
					if r := recover(); r != nil {
						log.Printf("[wechat] listener panicked: %v, will restart", r)
					}
					close(done)
				}()

				if buf == "" {
					startMessageListener(client, session, stop)
				} else {
					startMessageListenerWithBuf(client, session, stop, buf)
				}
			}()

			<-done // 等待 goroutine 结束

			// 检查是否是被主动停止的
			select {
			case <-stop:
				log.Println("[wechat] listener goroutine exited (stopped)")
				return
			default:
			}

			log.Println("[wechat] listener goroutine crashed, restarting in 5s...")
			time.Sleep(5 * time.Second)
		}
	}()
}
