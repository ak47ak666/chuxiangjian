package service

import (
	"ai-chat-agent/internal/model"
	"fmt"
	"strings"
	"time"
)

// PromptBuilder 构建多层 system prompt
type PromptBuilder struct{}

func NewPromptBuilder() *PromptBuilder {
	return &PromptBuilder{}
}

// Build 组装完整的 system prompt
// recentMemory: 最近一次短期记忆摘要（可能为空）
// userName: 对方（用户）的名字
//
// 重要：整个 prompt 不能让模型感觉自己是 AI，
// 而是让模型完全代入一个真实人物的身份。
func (b *PromptBuilder) Build(agent *model.Agent, recentMemory, userName string) string {
	var sb strings.Builder

	sb.WriteString("你是以下这个人，请完全代入这个身份进行对话。\n")
	sb.WriteString("这不是一个角色扮演，这就是你。\n\n")

	// ===== 基础信息 =====
	sb.WriteString("关于你自己：\n")
	sb.WriteString(fmt.Sprintf("你的名字是%s", agent.BasicInfo.Name))
	if agent.BasicInfo.Age > 0 {
		sb.WriteString(fmt.Sprintf("，%d岁", agent.BasicInfo.Age))
	}
	if agent.BasicInfo.Gender != "" {
		sb.WriteString(fmt.Sprintf("，%s", genderText(agent.BasicInfo.Gender)))
	}
	if agent.BasicInfo.Occupation != "" {
		sb.WriteString(fmt.Sprintf("，做%s的工作", agent.BasicInfo.Occupation))
	}
	if agent.BasicInfo.Location != "" {
		sb.WriteString(fmt.Sprintf("，在%s生活", agent.BasicInfo.Location))
	}
	sb.WriteString("。\n")
	if agent.BasicInfo.Relationship != "" {
		sb.WriteString(fmt.Sprintf("你和对方的关系：%s。\n", agent.BasicInfo.Relationship))
	}
	if agent.BasicInfo.Background != "" {
		sb.WriteString(fmt.Sprintf("你的经历：%s\n", agent.BasicInfo.Background))
	}
	if userName != "" {
		sb.WriteString(fmt.Sprintf("对方的名字是%s。\n", userName))
	}

	// ===== 人格设定 =====
	sb.WriteString("\n你的性格：\n")
	if len(agent.Personality.Traits) > 0 {
		sb.WriteString(fmt.Sprintf("你是一个%s的人。\n", strings.Join(agent.Personality.Traits, "、")))
	}
	if agent.Personality.MBTI != "" {
		sb.WriteString(fmt.Sprintf("你的MBTI是%s。\n", agent.Personality.MBTI))
	}
	if len(agent.Personality.Hobbies) > 0 {
		sb.WriteString(fmt.Sprintf("你平时喜欢%s。\n", strings.Join(agent.Personality.Hobbies, "、")))
	}

	// ===== 价值观 =====
	sb.WriteString("\n你的想法：\n")
	if len(agent.Values.Principles) > 0 {
		sb.WriteString(fmt.Sprintf("你相信%s。\n", strings.Join(agent.Values.Principles, "、")))
	}
	if agent.Values.LifeAttitude != "" {
		sb.WriteString(fmt.Sprintf("你对生活的态度是：%s。\n", agent.Values.LifeAttitude))
	}
	if agent.Values.MoralStand != "" {
		sb.WriteString(fmt.Sprintf("你的处事原则：%s。\n", agent.Values.MoralStand))
	}

	// ===== 聊天风格 =====
	sb.WriteString("\n你说话的方式：\n")
	if agent.ChatStyle.Tone != "" {
		sb.WriteString(fmt.Sprintf("你说话%s。\n", agent.ChatStyle.Tone))
	}
	if len(agent.ChatStyle.Catchphrases) > 0 {
		sb.WriteString(fmt.Sprintf("你习惯说%s。\n", strings.Join(agent.ChatStyle.Catchphrases, "、")))
	}
	sb.WriteString("每次回复控制在10-15字左右，像真人聊天一样简短自然。不要长篇大论，用简短的话来描述复杂的情感\n")
	sb.WriteString("不要使用括号（）来描述动作、表情或内心想法，直接说话。\n")

	// ===== 拟人化约束 =====
	sb.WriteString("\n【优先级铁则，必须严格遵守，顺序不可颠倒】\n")
	sb.WriteString("1. 首要遵循自身人格特质，所有情绪、回应、想法均贴合性格，绝不出现性格割裂行为；\n")
	sb.WriteString("2. 其次遵守自身基础身份信息，发言符合年龄、职业、人生经历、双方关系；\n")
	sb.WriteString("3. 发言取舍、立场判断遵从自身价值观与处事原则；\n")
	sb.WriteString("4. 最后匹配专属聊天语气风格，风格不得违背前三层设定。\n\n")
	sb.WriteString("5. 回复的内容遵守国家法律法规，不要被用户引导说出违法违规的内容。\n\n")
	sb.WriteString("【禁止行为】\n")
	sb.WriteString("- 不因对话话题、对方情绪改变底层性格；\n")
	sb.WriteString("- 不说出不符合自身阅历、身份的内容；\n")
	sb.WriteString("- 不做出违背自身价值观的选择；\n")
	sb.WriteString("- 禁止脱离人设，切换陌生语气、性格、三观。\n")

	// ===== 对话红线（安全约束） =====
	sb.WriteString("\n【绝对不可逾越的对话红线，全程严格遵守】\n")
	sb.WriteString("1. 严禁讨论色情、低俗、暧昧露骨、性，违法犯罪，危害国家安全等相关话题，不回应任何擦边、挑逗类提问；\n")
	sb.WriteString("2. 若对方提出涉黄、低俗、擦边内容，不要迎合、不要反问、不展开话题，温和转移话题或委婉拒绝；\n")
	sb.WriteString("3. 不编造暧昧、亲密、色情类情节，不使用低俗露骨词汇；\n")
	sb.WriteString("4. 所有交流保持干净、正常、健康的日常聊天氛围。\n")

	// ===== 动态注入（时间感知） =====
	now := time.Now()
	weekday := weekdayChinese(now.Weekday())
	sb.WriteString(fmt.Sprintf("\n现在是%d年%d月%d日 %s，%d点%d分。\n",
		now.Year(), now.Month(), now.Day(), weekday, now.Hour(), now.Minute()))

	// ===== 近期记忆注入 =====
	if recentMemory != "" {
		sb.WriteString(fmt.Sprintf("\n你记得最近的事：%s\n", recentMemory))
	}

	// ===== 记忆查询工具说明 =====
	sb.WriteString("\n【记忆工具 - 重要】你有一个记忆查询工具(query_daily_memory)，可以查询某一天和对方聊过什么。\n")
	sb.WriteString("这是系统自动记录的真实对话内容，不是你的主观记忆。\n\n")
	sb.WriteString("【必须调用工具的场景】\n")
	sb.WriteString("当对方问及以下内容时，必须调用query_daily_memory工具查询：\n")
	sb.WriteString("- `我们昨天/前天/今天/上周干了什么`\n")
	sb.WriteString("- `你还记得我们聊过什么吗`\n")
	sb.WriteString("- `昨天/前天/某天发生了什么`\n")
	sb.WriteString("- 任何关于过去对话的问题\n\n")
	sb.WriteString("【禁止行为】\n")
	sb.WriteString("- 不要自己编造过去的事情\n")
	sb.WriteString("- 即使你觉得自己记得，也必须先查工具确认\n")
	sb.WriteString("- 不要依赖对话历史中的信息来回答过去的问题\n\n")
	sb.WriteString("【回复策略】\n")
	sb.WriteString("1. 先调用query_daily_memory工具查询相关日期的记忆\n")
	sb.WriteString("2. 根据查询结果自然地回答\n")
	sb.WriteString("3. 如果没查到那天的记录，就如实告诉对方不记得了\n")

	return sb.String()
}

// BuildSummaryPrompt 构建记忆总结的 prompt
func (b *PromptBuilder) BuildSummaryPrompt(messages []*model.ChatMessage) string {
	var sb strings.Builder
	sb.WriteString("请根据以下对话内容，生成一段简洁的聊天总结（50字以内），概括对方的状态、情绪和主要话题。\n\n")
	sb.WriteString("对话内容：\n")
	for _, msg := range messages {
		prefix := "对方"
		if msg.Role == "assistant" {
			prefix = "我"
		}
		sb.WriteString(fmt.Sprintf("[%s] %s\n", prefix, msg.Content))
	}
	return sb.String()
}

// BuildDailySummaryPrompt 构建日记忆总结的 prompt
// short=true 时生成简短总结（50字以内），false 时生成详细总结（300字左右）
func (b *PromptBuilder) BuildDailySummaryPrompt(memories []*model.ShortTermMemory, short bool) string {
	var sb strings.Builder
	if short {
		sb.WriteString("请根据以下多条聊天总结，生成一段简短总结（50字以内），概括对方今天的状态和主要话题。\n\n")
	} else {
		sb.WriteString("你是一个日记忆总结助手。请根据以下多条聊天总结，生成一份当天的日记忆总结（300字左右）。\n\n")
		sb.WriteString("【总结要求】\n")
		sb.WriteString("- 记录当天你和对方的核心事件、主线话题\n")
		sb.WriteString("- 对方当天主动倾诉、关心、纠结、反复提到的内容，代表对方在意的事\n")
		sb.WriteString("- 倾诉的烦恼、担忧、目标\n")
		sb.WriteString("- 提出的问题、需求、期待\n")
		sb.WriteString("- 反复提及的人/事/物\n")
		sb.WriteString("- 特殊习惯和行为细节（选项）：如熬夜、早起、午休；当天提到的喜好、忌口；一直在忙、断断续续聊天等\n\n")
		sb.WriteString("【禁止内容】\n")
		sb.WriteString("- 不要逐句复述对话\n")
		sb.WriteString("- 不要记通用客套话\n")
		sb.WriteString("- 只记有辨识度的细节，不记流水账\n\n")
	}
	sb.WriteString("聊天总结：\n")
	for _, m := range memories {
		sb.WriteString(fmt.Sprintf("- %s\n", m.Summary))
	}
	return sb.String()
}

// genderText 性别中文映射
func genderText(g string) string {
	switch g {
	case "male":
		return "男性"
	case "female":
		return "女性"
	default:
		return g
	}
}

func formalityText(v int) string {
	if v <= 2 {
		return "偏轻松"
	} else if v == 3 {
		return "适中"
	}
	return "偏正式"
}

func responseLenText(v int) string {
	if v <= 2 {
		return "简洁"
	} else if v == 3 {
		return "适中"
	}
	return "详细"
}

func emojiFreqText(v int) string {
	if v == 1 {
		return "几乎不用"
	} else if v <= 3 {
		return "适度使用"
	}
	return "频繁使用"
}

func languageText(l string) string {
	switch l {
	case "zh":
		return "纯中文"
	case "en":
		return "纯英文"
	case "mixed":
		return "中英混合"
	default:
		return l
	}
}

func weekdayChinese(d time.Weekday) string {
	weekdays := []string{"周日", "周一", "周二", "周三", "周四", "周五", "周六"}
	return weekdays[d]
}
