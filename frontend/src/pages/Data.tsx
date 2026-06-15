import { useEffect, useState } from 'react'
import { useSearchParams } from 'react-router-dom'
import { agentApi, memoryApi, Agent, DailyMemory, ChatMessage } from '../api'
import './Data.css'

type ViewTab = 'daily' | 'messages'

export default function Data() {
  const [searchParams] = useSearchParams()
  const [agents, setAgents] = useState<Agent[]>([])
  const [activeAgent, setActiveAgent] = useState<Agent | null>(null)
  const [activeView, setActiveView] = useState<ViewTab>('messages')

  // Daily memories
  const [dailyMemories, setDailyMemories] = useState<DailyMemory[]>([])
  const [dailyTotal, setDailyTotal] = useState(0)
  const [dailyPage, setDailyPage] = useState(1)

  // Messages
  const [messages, setMessages] = useState<ChatMessage[]>([])
  const [msgTotal, setMsgTotal] = useState(0)
  const [msgPage, setMsgPage] = useState(1)

  const pageSize = 10

  useEffect(() => {
    loadAgents()
  }, [])

  async function loadAgents() {
    try {
      const list = await agentApi.list()
      setAgents(list)
      if (list.length > 0) {
        // 优先选中 URL 参数 ?agent=xxx 指定的 agent
        const agentIdFromUrl = searchParams.get('agent')
        if (agentIdFromUrl) {
          const target = list.find(a => a.id === agentIdFromUrl)
          if (target) setActiveAgent(target)
          else setActiveAgent(list[0])
        } else {
          // 没有 URL 参数，选中当前激活的 agent
          const activeId = localStorage.getItem('ai_chat_active_agent')
          const target = activeId ? list.find(a => a.id === activeId) : null
          setActiveAgent(target || list[0])
        }
      }
    } catch (e) {
      console.error('load agents failed:', e)
    }
  }

  useEffect(() => {
    if (activeAgent) {
      if (activeView === 'daily') loadDailyMemories(1)
      else loadMessages(1)
    }
  }, [activeAgent, activeView])

  async function loadDailyMemories(page = 1) {
    if (!activeAgent) return
    try {
      const res = await memoryApi.dailyList(activeAgent.id, page, pageSize)
      setDailyMemories(res.data)
      setDailyTotal(res.total)
      setDailyPage(res.page)
    } catch (e) {
      console.error(e)
    }
  }

  async function loadMessages(page = 1) {
    if (!activeAgent) return
    try {
      const res = await memoryApi.messages(activeAgent.id, page, 20)
      setMessages(res.data)
      setMsgTotal(res.total)
      setMsgPage(res.page)
    } catch (e) {
      console.error(e)
    }
  }

  const dailyPages = Math.ceil(dailyTotal / pageSize)
  const msgPages = Math.ceil(msgTotal / 20)

  return (
    <div className="page-container">
      <h1 className="page-title">数据</h1>

      {/* Agent 选择 */}
      {agents.length === 0 ? (
        <div className="card data-empty">
          <p>还没有创建 Agent</p>
        </div>
      ) : (
        <>
          <div className="data-agent-bar">
            <select
              className="select data-select"
              value={activeAgent?.id || ''}
              onChange={e => {
                const a = agents.find(ag => ag.id === e.target.value)
                if (a) setActiveAgent(a)
              }}
            >
              {agents.map(a => (
                <option key={a.id} value={a.id}>{a.basic_info?.name || a.name}</option>
              ))}
            </select>
          </div>

          {/* 视图切换 */}
          <div className="data-tabs">
            <button
              className={`data-tab ${activeView === 'messages' ? 'active' : ''}`}
              onClick={() => setActiveView('messages')}
            >
              聊天记录
            </button>
            <button
              className={`data-tab ${activeView === 'daily' ? 'active' : ''}`}
              onClick={() => setActiveView('daily')}
            >
              日记忆
            </button>
          </div>

          {/* 聊天记录 */}
          {activeView === 'messages' && (
            <div className="data-list">
              {messages.length === 0 && (
                <div className="card data-empty"><p>暂无聊天记录</p></div>
              )}
              {messages.map(msg => (
                <div key={msg.id} className="card data-msg-card">
                  <div className="data-msg-header">
                    <span className={`data-msg-role ${msg.role === 'user' ? 'role-user' : 'role-assistant'}`}>
                      {msg.role === 'user' ? '用户' : activeAgent?.basic_info?.name || '助手'}
                    </span>
                    <span className="data-msg-time">{new Date(msg.created_at).toLocaleString('zh-CN')}</span>
                  </div>
                  <div className="data-msg-content">{msg.content}</div>
                </div>
              ))}
              {msgPages > 1 && (
                <div className="pagination">
                  <button className="btn btn-sm" disabled={msgPage <= 1} onClick={() => { setMsgPage(msgPage - 1); loadMessages(msgPage - 1) }}>上一页</button>
                  <span className="page-info">{msgPage} / {msgPages}</span>
                  <button className="btn btn-sm" disabled={msgPage >= msgPages} onClick={() => { setMsgPage(msgPage + 1); loadMessages(msgPage + 1) }}>下一页</button>
                </div>
              )}
            </div>
          )}

          {/* 日记忆 */}
          {activeView === 'daily' && (
            <div className="data-list">
              {dailyMemories.length === 0 && (
                <div className="card data-empty"><p>暂无日记忆</p></div>
              )}
              {dailyMemories.map(mem => (
                <div key={mem.id} className="card data-card">
                  <div className="data-card-date">{mem.date}</div>
                  <div className="data-card-divider" />
                  <div className="data-card-summary">{mem.summary}</div>
                  <div className="data-card-meta">基于 {mem.mem_ids?.length || 0} 条短期记忆</div>
                </div>
              ))}
              {dailyPages > 1 && (
                <div className="pagination">
                  <button className="btn btn-sm" disabled={dailyPage <= 1} onClick={() => loadDailyMemories(dailyPage - 1)}>上一页</button>
                  <span className="page-info">{dailyPage} / {dailyPages}</span>
                  <button className="btn btn-sm" disabled={dailyPage >= dailyPages} onClick={() => loadDailyMemories(dailyPage + 1)}>下一页</button>
                </div>
              )}
            </div>
          )}
        </>
      )}
    </div>
  )
}
