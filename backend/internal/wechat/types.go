package wechat

import "time"

// ===== iLink API 请求/响应类型 =====

// QRCodeResponse 获取二维码的响应
type QRCodeResponse struct {
	QRCode        string `json:"qrcode"`          // 二维码 URL（用于生成图片）
	QRCodeImg     string `json:"qrcode_img_content"` // 二维码 base64 图片内容
}

// QRStatusResponse 扫码状态轮询响应
type QRStatusResponse struct {
	Status     string `json:"status"`      // wait / scaned / confirmed / expired
	BotToken   string `json:"bot_token,omitempty"`
	ILinkBotID string `json:"ilink_bot_id,omitempty"`
	BaseURL    string `json:"baseurl,omitempty"`
	ILinkUserID string `json:"ilink_user_id,omitempty"`
	RedirectHost string `json:"redirect_host,omitempty"`
}

// GetUpdatesReq 获取消息请求
type GetUpdatesReq struct {
	GetUpdatesBuf string `json:"get_updates_buf"`
	BaseInfo      any    `json:"base_info,omitempty"`
}

// WeixinMessage 微信消息
type WeixinMessage struct {
	Seq         int64        `json:"seq,omitempty"`
	MessageID   int64        `json:"message_id,omitempty"`
	FromUserID  string       `json:"from_user_id,omitempty"`
	ToUserID    string       `json:"to_user_id,omitempty"`
	ClientID    string       `json:"client_id,omitempty"`
	CreateTimeMs int64       `json:"create_time_ms,omitempty"`
	SessionID   string       `json:"session_id,omitempty"`
	MessageType int          `json:"message_type,omitempty"`
	MessageState int         `json:"message_state,omitempty"`
	ItemList    []MessageItem `json:"item_list,omitempty"`
	ContextToken string      `json:"context_token,omitempty"`
}

// MessageItem 消息内容项
type MessageItem struct {
	Type      int        `json:"type,omitempty"` // 1=text, 2=image, 3=voice...
	TextItem  *TextItem  `json:"text_item,omitempty"`
	VoiceItem *VoiceItem `json:"voice_item,omitempty"`
}

// TextItem 文本消息
type TextItem struct {
	Text string `json:"text,omitempty"`
}

// VoiceItem 语音消息（微信已自动转文字）
type VoiceItem struct {
	Text       string `json:"text,omitempty"`
	EncodeType int    `json:"encode_type,omitempty"`
	Playtime   int    `json:"playtime,omitempty"`
}

// GetUpdatesResp 获取消息响应
type GetUpdatesResp struct {
	Ret              int             `json:"ret"`
	ErrCode          int             `json:"errcode,omitempty"`
	ErrMsg           string          `json:"errmsg,omitempty"`
	Msgs             []WeixinMessage `json:"msgs,omitempty"`
	GetUpdatesBuf    string          `json:"get_updates_buf"`
	LongPollTimeoutMs int           `json:"longpolling_timeout_ms,omitempty"`
}

// SendMessageReq 发送消息请求
type SendMessageReq struct {
	Msg *SendMessage `json:"msg,omitempty"`
}

// SendMessage 发送的消息
type SendMessage struct {
	FromUserID   string       `json:"from_user_id"`
	ToUserID     string       `json:"to_user_id"`
	ClientID     string       `json:"client_id"`
	MessageType  int          `json:"message_type"` // 2=BOT
	MessageState int          `json:"message_state"` // 2=FINISH
	ItemList     []MessageItem `json:"item_list,omitempty"`
	ContextToken string       `json:"context_token,omitempty"`
}

// GetConfigResp 获取配置响应
type GetConfigResp struct {
	Ret         int    `json:"ret"`
	ErrMsg      string `json:"errmsg,omitempty"`
	TypingTicket string `json:"typing_ticket,omitempty"`
}

// NotifyResp 通知响应
type NotifyResp struct {
	Ret    int    `json:"ret"`
	ErrMsg string `json:"errmsg,omitempty"`
}

// BaseInfo 基础信息
type BaseInfo struct {
	ChannelVersion string `json:"channel_version,omitempty"`
	BotAgent       string `json:"bot_agent,omitempty"`
}

// ===== 服务端状态类型 =====

// WeChatSession 微信连接会话
type WeChatSession struct {
	BotToken    string `json:"bot_token"`
	ILinkBotID  string `json:"ilink_bot_id"`
	BaseURL     string `json:"base_url"`
	ILinkUserID string `json:"ilink_user_id"`
	Connected   bool   `json:"connected"`
	CreatedAt   string `json:"created_at"`
}

// QRCodeSession 二维码会话（存内存）
type QRCodeSession struct {
	QRCode     string `json:"qrcode"`
	QRCodeImg  string `json:"qrcode_img"`
	Status     string `json:"status"`
	BotToken   string `json:"bot_token,omitempty"`
	ILinkBotID string `json:"ilink_bot_id,omitempty"`
	BaseURL    string `json:"baseurl,omitempty"`
	ILinkUserID string `json:"ilink_user_id,omitempty"`
}

// 消息类型常量
const (
	MessageTypeUser = 1
	MessageTypeBot  = 2
)

const (
	MessageItemTypeText  = 1
	MessageItemTypeImage = 2
	MessageItemTypeVoice = 3
	MessageItemTypeFile  = 4
	MessageItemTypeVideo = 5
)

const (
	MessageStateNew       = 0
	MessageStateGenerating = 1
	MessageStateFinish    = 2
)

// SessionExpiredErrCode 微信 session 过期错误码
const SessionExpiredErrCode = -14

// SessionPauseDuration 会话过期后暂停时间（1小时）
const SessionPauseDuration = 1 * time.Hour

// QR 状态
const (
	QRStatusWait      = "wait"
	QRStatusScaned    = "scaned"
	QRStatusConfirmed = "confirmed"
	QRStatusExpired   = "expired"
)
