import { useEffect, useRef, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { agentApi, chatApi, memoryApi, Agent } from '../api'
import boyImg from '../img/boy.jpg'
import girlImg from '../img/girl.jpg'
import './Home.css'

const ACTIVE_KEY = 'ai_chat_active_agent'

interface Message {
  role: 'user' | 'assistant'
  content: string
}

export default function Home() {
  const navigate = useNavigate()
  const [agent, setAgent] = useState<Agent | null>(null)
  const [loadingAgent, setLoadingAgent] = useState(true)
  const [messages, setMessages] = useState<Message[]>([])
  const [input, setInput] = useState('')
  const [loading, setLoading] = useState(false)
  const messagesEndRef = useRef<HTMLDivElement>(null)

  useEffect(() => {
    loadActiveAgent()
  }, [])

  useEffect(() => {
    messagesEndRef.current?.scrollIntoView({ behavior: 'smooth' })
  }, [messages])

  async function loadActiveAgent() {
    try {
      setLoadingAgent(true)
      const activeId = localStorage.getItem(ACTIVE_KEY)
      if (!activeId) {
        setAgent(null)
        return
      }
      const a = await agentApi.get(activeId)
      setAgent(a)
      // 加载最近4轮对话（8条消息）
      try {
        const res = await memoryApi.messages(activeId, 1, 8)
        if (res.data.length > 0) {
          // API 返回的是倒序，需要反转成正序
          const msgs = res.data.reverse().map(m => ({
            role: m.role as 'user' | 'assistant',
            content: m.content,
          }))
          setMessages(msgs)
        }
      } catch {
        // 没有历史消息，显示诗句
      }
    } catch (e) {
      console.error('load active agent failed:', e)
      setAgent(null)
    } finally {
      setLoadingAgent(false)
    }
  }

  async function handleSend() {
    const text = input.trim()
    if (!text || loading || !agent) return

    setInput('')
    setMessages(prev => [...prev, { role: 'user', content: text }])
    setLoading(true)

    try {
      const res = await chatApi.send(agent.id, text)
      setMessages(prev => [...prev, { role: 'assistant', content: res.reply }])
    } catch (e) {
      console.error('chat failed:', e)
      setMessages(prev => [...prev, { role: 'assistant', content: '抱歉，我遇到了点问题，请稍后再试。' }])
    } finally {
      setLoading(false)
    }
  }

  function handleKeyDown(e: React.KeyboardEvent) {
    if (e.key === 'Enter' && !e.shiftKey) {
      e.preventDefault()
      handleSend()
    }
  }

  // 加载中
  if (loadingAgent) {
    return (
      <div className="home-page">
        <div className="home-status">加载中...</div>
      </div>
    )
  }

  // 没有激活的 Agent
  if (!agent) {
    return (
      <div className="home-page">
        <div className="home-welcome">
          <div className="home-welcome-icon">A</div>
          <h1 className="home-title">初相见</h1>
          <p className="home-subtitle">还没有激活任何 Agent，先去创建一个吧</p>
          <div className="home-welcome-actions">
            <button className="btn btn-primary" onClick={() => navigate('/agent')}>
              管理 Agent
            </button>
            <button className="btn" onClick={() => navigate('/agent/new')}>
              新建 Agent
            </button>
          </div>
        </div>
      </div>
    )
  }

  return (
    <div className="home-page">
      {/* 聊天消息区 */}
      <div className="home-messages">
        {messages.length === 0 && (
          <div className="home-chat-welcome">
            <h3>人生若只如初见，何事秋风悲画扇</h3>
          </div>
        )}

        {messages.map((msg, i) => (
          <div key={i} className={`home-msg ${msg.role === 'user' ? 'msg-user' : 'msg-assistant'}`}>
            {msg.role === 'assistant' && (
              <div className="home-msg-avatar">
                <img src={agent.basic_info?.gender === 'male' ? boyImg : girlImg} alt="" className="home-msg-avatar-img" />
              </div>
            )}
            <div className={`home-msg-bubble ${msg.role === 'user' ? 'bubble-user' : 'bubble-assistant'}`}>
              {msg.content}
            </div>
          </div>
        ))}

        {loading && (
          <div className="home-msg msg-assistant">
            <div className="home-msg-avatar">
              <img src={agent.basic_info?.gender === 'male' ? boyImg : girlImg} alt="" className="home-msg-avatar-img" />
            </div>
            <div className="home-msg-bubble bubble-assistant">
              <span className="typing-dots">...</span>
            </div>
          </div>
        )}

        <div ref={messagesEndRef} />
      </div>

      {/* 输入区 */}
      <div className="home-input-area">
        <div className="home-input-wrapper">
          <textarea
            className="home-input"
            value={input}
            onChange={e => setInput(e.target.value)}
            onKeyDown={handleKeyDown}
            placeholder="输入消息..."
            rows={1}
          />
          <button
            className="btn btn-primary home-send-btn"
            onClick={handleSend}
            disabled={loading || !input.trim()}
          >
            发送
          </button>
        </div>
      </div>
    </div>
  )
}
