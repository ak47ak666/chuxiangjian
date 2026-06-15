import { useEffect, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { agentApi, Agent } from '../api'
import boyImg from '../img/boy.jpg'
import girlImg from '../img/girl.jpg'
import './AgentList.css'

const ACTIVE_KEY = 'ai_chat_active_agent'

export default function AgentList() {
  const [agents, setAgents] = useState<Agent[]>([])
  const [loading, setLoading] = useState(true)
  const [activeId, setActiveId] = useState(() => localStorage.getItem(ACTIVE_KEY) || '')
  const navigate = useNavigate()

  useEffect(() => {
    loadAgents()
  }, [])

  async function loadAgents() {
    try {
      setLoading(true)
      const list = await agentApi.list()
      setAgents(list)
    } catch (e) {
      console.error('load agents failed:', e)
      setAgents([])
    } finally {
      setLoading(false)
    }
  }

  function activateAgent(id: string) {
    setActiveId(id)
    localStorage.setItem(ACTIVE_KEY, id)
    // 同步到后端，微信模块需要知道哪个 Agent 是激活的
    fetch('/api/v1/agents/active', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ agent_id: id }),
    }).catch(e => console.error('sync active agent failed:', e))
  }

  async function handleDelete(id: string) {
    if (!confirm('确定删除这个 Agent 吗？')) return
    try {
      await agentApi.delete(id)
      setAgents(agents.filter(a => a.id !== id))
      if (activeId === id) {
        setActiveId('')
        localStorage.removeItem(ACTIVE_KEY)
      }
    } catch (e) {
      console.error('delete failed:', e)
    }
  }

  if (loading) {
    return (
      <div className="page-container">
        <div className="loading">加载中...</div>
      </div>
    )
  }

  return (
    <div className="page-container">
      <div className="agent-list-header">
        <h1 className="page-title">Agent 管理</h1>
        <button className="btn btn-primary" onClick={() => navigate('/agent/new')}>
          + 新建 Agent
        </button>
      </div>

      {agents.length === 0 ? (
        <div className="empty-state">
          <p>还没有创建任何 Agent</p>
          <button className="btn btn-primary" onClick={() => navigate('/agent/new')}>
            创建第一个 Agent
          </button>
        </div>
      ) : (
        <div className="agent-grid">
          {agents.map(agent => {
            const isActive = activeId === agent.id
            return (
              <div key={agent.id} className={`card card-hover agent-card ${isActive ? 'card-active' : ''}`}>
                <div className="agent-card-top">
                  <div className="agent-avatar">
                    <img
                      src={agent.basic_info?.gender === 'male' ? boyImg : girlImg}
                      alt={agent.name}
                      className="agent-avatar-img"
                    />
                  </div>
                  <div className="agent-card-info">
                    <h3 className="agent-card-name">
                      {agent.basic_info?.name || agent.name || '未命名'}
                      {isActive && <span className="active-badge">已激活</span>}
                    </h3>
                    <div className="agent-card-tags">
                      {agent.personality?.traits?.slice(0, 3).map((t: string) => (
                        <span key={t} className="tag tag-sm">{t}</span>
                      ))}
                      {agent.personality?.mbti && (
                        <span className="tag tag-sm">{agent.personality.mbti}</span>
                      )}
                    </div>
                  </div>
                </div>
                <div className="agent-card-actions">
                  {!isActive ? (
                    <button className="btn btn-sm btn-primary" onClick={() => activateAgent(agent.id)}>
                      激活
                    </button>
                  ) : (
                    <button className="btn btn-sm" disabled>
                      使用中
                    </button>
                  )}
                  <button className="btn btn-sm" onClick={() => navigate(`/agent/${agent.id}/edit`)}>
                    编辑
                  </button>
                  <button className="btn btn-sm" onClick={() => {
                    navigate('/data?agent=' + agent.id)
                  }}>
                    聊天记录
                  </button>
                  <button className="btn btn-sm btn-danger" onClick={() => handleDelete(agent.id)}>
                    删除
                  </button>
                </div>
              </div>
            )
          })}
        </div>
      )}
    </div>
  )
}
