package service

import (
	"ai-chat-agent/internal/model"
	"ai-chat-agent/internal/repository"
	"fmt"
	"log"
	"strings"
	"time"
)

type MemoryService struct {
	memRepo  *repository.MemoryRepo
	promptB  *PromptBuilder
	llm      *LLMService
}

func NewMemoryService(memRepo *repository.MemoryRepo, promptB *PromptBuilder, llm *LLMService) *MemoryService {
	return &MemoryService{
		memRepo: memRepo,
		promptB: promptB,
		llm:     llm,
	}
}

// OnNewMessage 新消息到达时的处理逻辑
// 1. 保存消息
// 2. 检查是否需要触发短期记忆总结（每50条）
// 3. 检查是否需要触发日记忆总结（满4条短期记忆或定时触发）
func (s *MemoryService) OnNewMessage(agentID, userID, sessionID, role, content string) (int64, error) {
	msgID, err := s.memRepo.SaveMessage(agentID, userID, sessionID, role, content)
	if err != nil {
		return 0, err
	}

	// 只对用户消息做计数和总结
	if role != "user" {
		return msgID, nil
	}

	count, _ := s.memRepo.GetMessageCount(agentID, userID)
	if count > 0 && count%50 == 0 {
		go s.triggerShortTermSummary(agentID, userID, count)
	}

	return msgID, nil
}

// triggerShortTermSummary 触发短期记忆总结
func (s *MemoryService) triggerShortTermSummary(agentID, userID string, msgCount int) {
	// 取最近50条消息
	msgs, err := s.memRepo.GetRecentMessages(agentID, userID, 50)
	if err != nil || len(msgs) == 0 {
		return
	}

	prompt := s.promptB.BuildSummaryPrompt(msgs)
	summary, err := s.llm.SimpleChat(prompt)
	if err != nil {
		log.Printf("short term summary failed: %v", err)
		return
	}

	firstID := msgs[0].ID
	lastID := msgs[len(msgs)-1].ID

	_, err = s.memRepo.CreateShortTerm(agentID, userID, summary, firstID, lastID, 50)
	if err != nil {
		log.Printf("save short term memory failed: %v", err)
		return
	}

	log.Printf("short term memory created for agent=%s user=%s count=%d", agentID, userID, msgCount)

	// 检查是否触发日记忆
	today := time.Now().Format("2006-01-02")
	todayCount, _ := s.memRepo.GetTodayShortTermCount(agentID, userID, today)
	if todayCount >= 4 {
		s.triggerDailySummary(agentID, userID, today)
	}
}

// triggerDailySummary 触发日记忆总结
func (s *MemoryService) triggerDailySummary(agentID, userID, date string) {
	mems, err := s.memRepo.GetTodayShortTerms(agentID, userID, date)
	if err != nil || len(mems) == 0 {
		return
	}

	// 短期记忆条数 < 2（不到100条消息）时用短总结
	short := len(mems) < 2
	prompt := s.promptB.BuildDailySummaryPrompt(mems, short)
	summary, err := s.llm.SimpleChat(prompt)
	if err != nil {
		log.Printf("daily summary failed: %v", err)
		return
	}

	var memIDs []int64
	for _, m := range mems {
		memIDs = append(memIDs, m.ID)
	}

	_, err = s.memRepo.CreateDailyMemory(agentID, userID, date, summary, memIDs)
	if err != nil {
		log.Printf("save daily memory failed: %v", err)
		return
	}

	log.Printf("daily memory created for agent=%s user=%s date=%s", agentID, userID, date)
}

// TriggerDailyCron 定时任务：每天23:00检查并强制生成日记忆
func (s *MemoryService) TriggerDailyCron(agentID, userID string) {
	today := time.Now().Format("2006-01-02")

	// 检查是否已有日记忆
	_, err := s.memRepo.GetDailyMemory(agentID, userID, today)
	if err == nil {
		return // 已有日记忆，跳过
	}

	// 获取今天的短期记忆
	mems, err := s.memRepo.GetTodayShortTerms(agentID, userID, today)
	if err != nil || len(mems) == 0 {
		// 今天没有短期记忆，不生成
		return
	}

	s.triggerDailySummary(agentID, userID, today)
}

// GetLatestShortTermMemory 获取最近一次短期记忆
func (s *MemoryService) GetLatestShortTermMemory(agentID, userID string) string {
	mem, err := s.memRepo.GetLatestShortTerm(agentID, userID)
	if err != nil {
		return ""
	}
	return mem.Summary
}

// QueryDailyMemory 查询日记忆（工具调用入口）
func (s *MemoryService) QueryDailyMemory(agentID, userID, date string) (string, error) {
	// 先尝试精确格式
	if !strings.Contains(date, "-") {
		return "", fmt.Errorf("invalid date format, expected YYYY-MM-DD, got: %s", date)
	}

	mem, err := s.memRepo.GetDailyMemory(agentID, userID, date)
	if err != nil {
		return fmt.Sprintf("没有找到 %s 的聊天记录。", date), nil
	}
	return fmt.Sprintf("日期：%s\n记忆总结：%s", mem.Date, mem.Summary), nil
}

// ListDailyMemories 列出日记忆
func (s *MemoryService) ListDailyMemories(agentID, userID string, page, pageSize int) ([]*model.DailyMemory, int, error) {
	return s.memRepo.ListDailyMemories(agentID, userID, page, pageSize)
}

// ListMessages 列出消息
func (s *MemoryService) ListMessages(agentID, userID string, page, pageSize int) ([]*model.ChatMessage, int, error) {
	return s.memRepo.ListMessages(agentID, userID, page, pageSize)
}

// ===== 日记忆回填（独立于主进程的后台任务） =====

// backfillPromptLong 回填用的长 prompt（消息量 >= 50 条）
const backfillPromptLong = `你是一个日记忆总结助手。请根据以下某天你与对方的聊天记录，生成一份当天的日记忆总结（300字左右）。

【总结要求】
- 记录当天你和对方的核心事件、主线话题
- 对方当天主动倾诉、关心、纠结、反复提到的内容，代表对方在意的事
- 倾诉的烦恼、担忧、目标
- 提出的问题、需求、期待
- 反复提及的人/事/物
- 特殊习惯和行为细节（轻量记录，可选）：如熬夜、早起、午休；当天提到的喜好、忌口、习惯；一直在忙、断断续续聊天等

【禁止内容】
- 不要逐句复述对话
- 不要记录重复碎碎念、无意义表情包、语气词
- 不要记通用客套话（哈哈、晚安、在吗）
- 不要记录过于细碎的时间点
- 过滤无意义闲聊、客套话
- 只记有辨识度、后续能用的细节，不记流水账

对话内容：
%s`

// backfillPromptShort 回填用的短 prompt（消息量 < 50 条）
const backfillPromptShort = `请根据以下对话内容，生成一段简短总结（50字以内），概括对方今天的状态和主要话题。

对话内容：
%s`

// TriggerBackfill 触发日记忆回填（异步，不阻塞主流程）
func (s *MemoryService) TriggerBackfill(agentID, userID string) {
	wr := repository.NewWeChatRepo()
	lastDate, err := wr.GetAgentBackfillDate(agentID)
	if err != nil {
		lastDate = ""
	}

	yesterday := time.Now().AddDate(0, 0, -1).Format("2006-01-02")

	if lastDate != "" && lastDate >= yesterday {
		log.Printf("[backfill] skipped for agent=%s, last backfill date=%s >= yesterday=%s", agentID[:12], lastDate, yesterday)
		return
	}

	log.Printf("[backfill] triggered for agent=%s, last backfill date=%s", agentID[:12], lastDate)
	go s.backfill(agentID, userID)
}

func (s *MemoryService) backfill(agentID, userID string) {
	wr := repository.NewWeChatRepo()
	log.Printf("[backfill] started for agent=%s", agentID[:12])

	for day := 1; day <= 30; day++ {
		date := time.Now().AddDate(0, 0, -day).Format("2006-01-02")

		// 如果这天已经有日总结，说明前面的肯定都有，停止
		_, err := s.memRepo.GetDailyMemory(agentID, userID, date)
		if err == nil {
			log.Printf("[backfill] %s already has daily memory, stop", date)
			break
		}

		// 没日总结但有聊天记录 → 生成
		has, err := s.memRepo.HasMessagesOnDate(agentID, userID, date)
		if err != nil {
			continue
		}
		if !has {
			continue // 没聊天记录就跳过，继续往前
		}

		msgs, err := s.memRepo.GetMessagesByDate(agentID, userID, date)
		if err != nil || len(msgs) == 0 {
			continue
		}

		// 拼消息文本
		var sb strings.Builder
		for _, m := range msgs {
			role := "对方"
			if m.Role == "assistant" {
				role = "我"
			}
			sb.WriteString(fmt.Sprintf("[%s] %s\n", role, m.Content))
		}

		// 根据消息量选择长/短 prompt
		msgCount := len(msgs)
		var prompt string
		if msgCount < 50 {
			prompt = fmt.Sprintf(backfillPromptShort, sb.String())
		} else {
			prompt = fmt.Sprintf(backfillPromptLong, sb.String())
		}
		summary, err := s.llm.SimpleChat(prompt)
		if err != nil {
			log.Printf("[backfill] generate summary for %s failed: %v", date, err)
			continue
		}

		s.memRepo.CreateDailyMemory(agentID, userID, date, summary, nil)
		log.Printf("[backfill] created daily memory for %s", date)
	}

	// 记录本次补到的日期
	today := time.Now().Format("2006-01-02")
	wr.UpdateAgentBackfillDate(agentID, today)
	log.Printf("[backfill] done for agent=%s, date=%s", agentID[:12], today)
}
