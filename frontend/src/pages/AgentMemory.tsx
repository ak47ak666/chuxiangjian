import { useEffect, useState } from 'react'
import { useNavigate, useParams } from 'react-router-dom'
import { agentApi, memoryApi, Agent, DailyMemory, ChatMessage } from '../api'
import './AgentMemory.css'

type ViewTab = 'daily' | 'messages'

export default function AgentMemory() {
  const { id } = useParams()
  const navigate = useNavigate()
  const [agent, setAgent] = useState<Agent | null>(null)
  const [activeView, setActiveView] = useState<ViewTab>('daily')

  // Daily memories
  const [dailyMemories, setDailyMemories] = useState<DailyMemory[]>([])
  const [dailyTotal, setDailyTotal] = useState(0)
  const [dailyPage, setDailyPage] = useState(1)
  const pageSize = 10

  // Messages
  const [messages, setMessages] = useState<ChatMessage[]>([])
  const [msgTotal, setMsgTotal] = useState(0)
  const [msgPage, setMsgPage] = useState(1)

  // Search
  const [searchDate, setSearchDate] = useState('')

  useEffect(() => {
    if (id) {
      loadAgent()
      loadDailyMemories()
    }
  }, [id])

  async function loadAgent() {
    try {
      const a = await agentApi.get(id!)
      setAgent(a)
    } catch (e) {
      console.error('load agent failed:', e)
    }
  }

  async function loadDailyMemories(page = 1) {
    if (!id) return
    try {
      const res = await memoryApi.dailyList(id, page, pageSize)
      setDailyMemories(res.data)
      setDailyTotal(res.total)
      setDailyPage(res.page)
    } catch (e) {
      console.error('load daily memories failed:', e)
    }
  }

  async function loadMessages(page = 1) {
    if (!id) return
    try {
      const res = await memoryApi.messages(id, page, 20)
      setMessages(res.data)
      setMsgTotal(res.total)
      setMsgPage(res.page)
    } catch (e) {
      console.error('load messages failed:', e)
    }
  }

  function switchView(tab: ViewTab) {
    setActiveView(tab)
    if (tab === 'messages' && messages.length === 0) {
      loadMessages()
    }
  }

  async function handleSearch() {
    if (!searchDate.trim() || !id) return
    try {
      const res = await memoryApi.query(id, searchDate.trim())
      alert(res.result)
    } catch (e) {
      alert('查询失败')
    }
  }

  const totalPages = Math.ceil(dailyTotal / pageSize)
  const msgTotalPages = Math.ceil(msgTotal / 20)

  return (
    <div className="page-container">
      <div className="memory-header">
        <button className="btn btn-text" onClick={() => navigate('/agent')}>
          &lt; Agent 列表
        </button>
        <h1 className="page-title">
          {agent ? `${agent.basic_info?.name || agent.name} - 记忆档案` : '记忆档案'}
        </h1>
      </div>

      {/* 搜索 */}
      <div className="memory-search">
        <input
          className="input"
          placeholder="搜索日期 (YYYY-MM-DD)"
          value={searchDate}
          onChange={e => setSearchDate(e.target.value)}
        />
        <button className="btn btn-primary" onClick={handleSearch}>搜索</button>
      </div>

      {/* 视图切换 */}
      <div className="memory-tabs">
        <button
          className={`memory-tab ${activeView === 'daily' ? 'active' : ''}`}
          onClick={() => switchView('daily')}
        >
          日记忆
        </button>
        <button
          className={`memory-tab ${activeView === 'messages' ? 'active' : ''}`}
          onClick={() => switchView('messages')}
        >
          聊天记录
        </button>
      </div>

      {activeView === 'daily' && (
        <div className="memory-list">
          {dailyMemories.map(mem => (
            <div key={mem.id} className="card memory-card">
              <div className="memory-card-date">{mem.date}</div>
              <div className="memory-card-divider" />
              <div className="memory-card-summary">{mem.summary}</div>
              <div className="memory-card-meta">
                基于 {mem.mem_ids?.length || 0} 条短期记忆生成
              </div>
            </div>
          ))}

          {dailyMemories.length === 0 && (
            <div className="empty-state">
              <p>暂无日记忆</p>
            </div>
          )}

          {totalPages > 1 && (
            <div className="pagination">
              <button className="btn btn-sm" disabled={dailyPage <= 1} onClick={() => loadDailyMemories(dailyPage - 1)}>
                上一页
              </button>
              <span className="page-info">第 {dailyPage} / {totalPages} 页</span>
              <button className="btn btn-sm" disabled={dailyPage >= totalPages} onClick={() => loadDailyMemories(dailyPage + 1)}>
                下一页
              </button>
            </div>
          )}
        </div>
      )}

      {activeView === 'messages' && (
        <div className="memory-list">
          {messages.map(msg => (
            <div key={msg.id} className="card memory-msg-card">
              <div className="memory-msg-header">
                <span className={`memory-msg-role ${msg.role === 'user' ? 'role-user' : 'role-assistant'}`}>
                  {msg.role === 'user' ? '用户' : '助手'}
                </span>
                <span className="memory-msg-time">
                  {new Date(msg.created_at).toLocaleString('zh-CN')}
                </span>
              </div>
              <div className="memory-msg-content">{msg.content}</div>
            </div>
          ))}

          {messages.length === 0 && (
            <div className="empty-state">
              <p>暂无聊天记录</p>
            </div>
          )}

          {msgTotalPages > 1 && (
            <div className="pagination">
              <button className="btn btn-sm" disabled={msgPage <= 1} onClick={() => { loadMessages(msgPage - 1) }}>
                上一页
              </button>
              <span className="page-info">第 {msgPage} / {msgTotalPages} 页</span>
              <button className="btn btn-sm" disabled={msgPage >= msgTotalPages} onClick={() => { loadMessages(msgPage + 1) }}>
                下一页
              </button>
            </div>
          )}
        </div>
      )}
    </div>
  )
}
