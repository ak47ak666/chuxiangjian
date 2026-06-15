import { useEffect, useRef, useState } from 'react'
import { useNavigate, useParams } from 'react-router-dom'
import { agentApi, chatApi, Agent } from '../api'
import './AgentChat.css'

interface Message {
  role: 'user' | 'assistant'
  content: string
}

export default function AgentChat() {
  const { id } = useParams()
  const navigate = useNavigate()
  const [agent, setAgent] = useState<Agent | null>(null)
  const [messages, setMessages] = useState<Message[]>([])
  const [input, setInput] = useState('')
  const [loading, setLoading] = useState(false)
  const [loadingAgent, setLoadingAgent] = useState(true)
  const messagesEndRef = useRef<HTMLDivElement>(null)

  useEffect(() => {
    if (id) {
      loadAgent()
    }
  }, [id])

  useEffect(() => {
    messagesEndRef.current?.scrollIntoView({ behavior: 'smooth' })
  }, [messages])

  async function loadAgent() {
    try {
      setLoadingAgent(true)
      const a = await agentApi.get(id!)
      setAgent(a)
    } catch (e) {
      console.error('load agent failed:', e)
    } finally {
      setLoadingAgent(false)
    }
  }

  async function handleSend() {
    const text = input.trim()
    if (!text || loading || !id) return

    setInput('')
    setMessages(prev => [...prev, { role: 'user', content: text }])
    setLoading(true)

    try {
      const res = await chatApi.send(id, text)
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

  if (loadingAgent) {
    return <div className="page-container"><div className="loading">加载中...</div></div>
  }

  if (!agent) {
    return <div className="page-container"><div className="loading">Agent 不存在</div></div>
  }

  return (
    <div className="chat-page">
      <div className="chat-header">
        <button className="btn btn-text" onClick={() => navigate('/agent')}>
          &lt; Agent 列表
        </button>
        <div className="chat-agent-info">
          <div className="chat-avatar">{agent.name.charAt(0).toUpperCase()}</div>
          <div>
            <div className="chat-agent-name">{agent.name}</div>
            <div className="chat-agent-sub">
              {agent.personality?.traits?.slice(0, 3).join(' · ') || ''}
            </div>
          </div>
        </div>
        <div className="chat-header-actions">
          <button className="btn btn-sm" onClick={() => navigate(`/agent/${id}/edit`)}>设置</button>
          <button className="btn btn-sm" onClick={() => navigate(`/agent/${id}/memory`)}>记忆</button>
        </div>
      </div>

      <div className="chat-messages">
        {messages.length === 0 && (
          <div className="chat-welcome">
            <div className="chat-welcome-icon">{agent.name.charAt(0).toUpperCase()}</div>
            <h3>开始和 {agent.name} 聊天</h3>
            <p className="chat-welcome-desc">输入消息开始对话</p>
          </div>
        )}

        {messages.map((msg, i) => (
          <div key={i} className={`chat-message ${msg.role === 'user' ? 'msg-user' : 'msg-assistant'}`}>
            {msg.role === 'assistant' && (
              <div className="msg-avatar">{agent.name.charAt(0).toUpperCase()}</div>
            )}
            <div className={`msg-bubble ${msg.role === 'user' ? 'bubble-user' : 'bubble-assistant'}`}>
              {msg.content}
            </div>
          </div>
        ))}

        {loading && (
          <div className="chat-message msg-assistant">
            <div className="msg-avatar">{agent.name.charAt(0).toUpperCase()}</div>
            <div className="msg-bubble bubble-assistant">
              <span className="typing-dots">...</span>
            </div>
          </div>
        )}

        <div ref={messagesEndRef} />
      </div>

      <div className="chat-input-area">
        <div className="chat-input-wrapper">
          <textarea
            className="chat-input"
            value={input}
            onChange={e => setInput(e.target.value)}
            onKeyDown={handleKeyDown}
            placeholder="输入消息..."
            rows={1}
          />
          <button className="btn btn-primary chat-send-btn" onClick={handleSend} disabled={loading || !input.trim()}>
            发送
          </button>
        </div>
      </div>
    </div>
  )
}
