package wechat

import (
	"bytes"
	"crypto/rand"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// ILINK 常量
const (
	DefaultBaseURL  = "https://ilinkai.weixin.qq.com"
	ILinkAppID      = "bot"
	ILinkAppVersion = "2.4.3"
	LongPollTimeout = 35 * time.Second
)

// Client WeChat iLink API 客户端
type Client struct {
	baseURL string
	token   string
	http    *http.Client
}

// NewClient 创建客户端
func NewClient(baseURL, token string) *Client {
	return &Client{
		baseURL: strings.TrimRight(baseURL, "/") + "/",
		token:   token,
		http: &http.Client{
			Timeout: 40 * time.Second,
		},
	}
}

// NewClientWithTimeout 创建带自定义超时的客户端
func NewClientWithTimeout(baseURL, token string, timeout time.Duration) *Client {
	return &Client{
		baseURL: strings.TrimRight(baseURL, "/") + "/",
		token:   token,
		http: &http.Client{
			Timeout: timeout,
		},
	}
}

// buildHeaders 构建请求头
func (c *Client) buildHeaders() http.Header {
	h := http.Header{}
	h.Set("Content-Type", "application/json")
	h.Set("AuthorizationType", "ilink_bot_token")
	h.Set("X-WECHAT-UIN", randomWechatUin())
	h.Set("iLink-App-Id", ILinkAppID)
	h.Set("iLink-App-ClientVersion", strconv.Itoa(buildClientVersion(ILinkAppVersion)))
	if c.token != "" {
		h.Set("Authorization", "Bearer "+c.token)
	}
	return h
}

// buildBaseInfo 构建基础信息
func buildBaseInfo() BaseInfo {
	return BaseInfo{
		ChannelVersion: ILinkAppVersion,
		BotAgent:       "AIChatAgent/1.0",
	}
}

// randomWechatUin 生成 X-WECHAT-UIN 头
func randomWechatUin() string {
	var buf [4]byte
	rand.Read(buf[:])
	uin := binary.BigEndian.Uint32(buf[:])
	return base64.StdEncoding.EncodeToString([]byte(strconv.FormatUint(uint64(uin), 10)))
}

// buildClientVersion 构建版本号编码 0x00MMNNPP
func buildClientVersion(version string) int {
	parts := strings.Split(version, ".")
	major, _ := strconv.Atoi(parts[0])
	minor, _ := strconv.Atoi(parts[1])
	patch, _ := strconv.Atoi(parts[2])
	return ((major & 0xff) << 16) | ((minor & 0xff) << 8) | (patch & 0xff)
}

// resolveURL 正确拼接 baseURL + endpoint（支持 endpoint 带查询参数）
func resolveURL(baseURL, endpoint string) (string, error) {
	base := strings.TrimRight(baseURL, "/") + "/"
	u, err := url.Parse(base)
	if err != nil {
		return "", err
	}

	// 分离 endpoint 的路径和查询参数
	parts := strings.SplitN(endpoint, "?", 2)
	u = u.JoinPath(parts[0])
	if len(parts) > 1 {
		u.RawQuery = parts[1]
	}
	return u.String(), nil
}

// apiPost POST 请求
func (c *Client) apiPost(endpoint string, body any) ([]byte, error) {
	var bodyBytes []byte
	var err error
	if body != nil {
		bodyBytes, err = json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("marshal body: %w", err)
		}
	}

	u, err := resolveURL(c.baseURL, endpoint)
	if err != nil {
		return nil, fmt.Errorf("resolve url: %w", err)
	}
	req, err := http.NewRequest("POST", u, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	req.Header = c.buildHeaders()

	log.Printf("[wechat] POST %s -> %s", endpoint, u)
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	log.Printf("[wechat] response status=%d body=%s", resp.StatusCode, string(data))

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("api error status=%d body=%s", resp.StatusCode, string(data))
	}

	return data, nil
}

// apiGet GET 请求（用于长时间轮询）
func (c *Client) apiGet(endpoint string, timeout time.Duration) ([]byte, error) {
	client := c.http
	if timeout > 0 {
		client = &http.Client{Timeout: timeout + 5*time.Second}
	}

	u, err := resolveURL(c.baseURL, endpoint)
	if err != nil {
		return nil, fmt.Errorf("resolve url: %w", err)
	}

	// GET 请求只需要通用头
	h := http.Header{}
	h.Set("iLink-App-Id", ILinkAppID)
	h.Set("iLink-App-ClientVersion", strconv.Itoa(buildClientVersion(ILinkAppVersion)))

	req, err := http.NewRequest("GET", u, nil)
	if err != nil {
		return nil, fmt.Errorf("create get request: %w", err)
	}
	req.Header = h

	log.Printf("[wechat] GET %s", endpoint)
	resp, err := client.Do(req)
	if err != nil {
		// 超时是正常的（长轮询）
		return nil, err
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("api error status=%d body=%s", resp.StatusCode, string(data))
	}

	return data, nil
}

// ===== 业务 API =====

// FetchQRCode 获取二维码
func (c *Client) FetchQRCode(botType string, localTokens []string) (*QRCodeResponse, error) {
	body := map[string]any{
		"local_token_list": localTokens,
	}
	endpoint := fmt.Sprintf("ilink/bot/get_bot_qrcode?bot_type=%s", url.QueryEscape(botType))
	data, err := c.apiPost(endpoint, body)
	if err != nil {
		return nil, err
	}

	var resp QRCodeResponse
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("parse qrcode response: %w, raw=%s", err, string(data))
	}

	return &resp, nil
}

// PollQRStatus 轮询二维码状态（长轮询）
func (c *Client) PollQRStatus(qrcode, verifyCode string) (*QRStatusResponse, error) {
	endpoint := fmt.Sprintf("ilink/bot/get_qrcode_status?qrcode=%s", url.QueryEscape(qrcode))
	if verifyCode != "" {
		endpoint += fmt.Sprintf("&verify_code=%s", url.QueryEscape(verifyCode))
	}

	data, err := c.apiGet(endpoint, LongPollTimeout)
	if err != nil {
		return &QRStatusResponse{Status: QRStatusWait}, nil // 超时返回 wait
	}
	var resp QRStatusResponse
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("parse status response: %w", err)
	}
	return &resp, nil
}

// GetUpdates 长轮询获取消息
func (c *Client) GetUpdates(buf string, timeout time.Duration) (*GetUpdatesResp, error) {
	body := GetUpdatesReq{
		GetUpdatesBuf: buf,
		BaseInfo:      buildBaseInfo(),
	}

	data, err := c.apiPost("ilink/bot/getupdates", body)
	if err != nil {
		return nil, err
	}
	var resp GetUpdatesResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("parse getupdates: %w", err)
	}

	// 检测会话过期
	if resp.ErrCode == SessionExpiredErrCode || resp.Ret == SessionExpiredErrCode {
		return &resp, fmt.Errorf("session expired (errcode=%d)", resp.ErrCode)
	}

	return &resp, nil
}

// SendTextMessage 发送文本消息
func (c *Client) SendTextMessage(fromUserID, toUserID, text, clientID, contextToken string) error {
	itemList := []MessageItem{
		{
			Type:     MessageItemTypeText,
			TextItem: &TextItem{Text: text},
		},
	}

	msg := SendMessage{
		FromUserID:   fromUserID, // bot 自己的 ID
		ToUserID:     toUserID,
		ClientID:     clientID,
		MessageType:  MessageTypeBot,
		MessageState: MessageStateFinish,
		ItemList:     itemList,
		ContextToken: contextToken,
	}

	body := map[string]any{
		"msg":       msg,
		"base_info": buildBaseInfo(),
	}

	_, err := c.apiPost("ilink/bot/sendmessage", body)
	return err
}

// NotifyStart 通知启动
func (c *Client) NotifyStart() error {
	_, err := c.apiPost("ilink/bot/msg/notifystart", map[string]any{
		"base_info": buildBaseInfo(),
	})
	return err
}

// NotifyStop 通知停止
func (c *Client) NotifyStop() error {
	_, err := c.apiPost("ilink/bot/msg/notifystop", map[string]any{
		"base_info": buildBaseInfo(),
	})
	return err
}

// GetConfig 获取配置（typing_ticket）
func (c *Client) GetConfig(ilinkUserID, contextToken string) (*GetConfigResp, error) {
	body := map[string]any{
		"ilink_user_id": ilinkUserID,
		"context_token": contextToken,
		"base_info":     buildBaseInfo(),
	}
	data, err := c.apiPost("ilink/bot/getconfig", body)
	if err != nil {
		return nil, err
	}
	var resp GetConfigResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("parse getconfig: %w", err)
	}
	return &resp, nil
}
