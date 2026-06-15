import { useEffect } from 'react'
import { Routes, Route } from 'react-router-dom'
import Layout from './components/Layout'
import Home from './pages/Home'
import AgentList from './pages/AgentList'
import AgentEdit from './pages/AgentEdit'
import AgentChat from './pages/AgentChat'
import AgentMemory from './pages/AgentMemory'
import Connections from './pages/Connections'
import Data from './pages/Data'
import { fetchWechatUserId } from './api'

const ACTIVE_KEY = 'ai_chat_active_agent'

export default function App() {
  // 每次页面加载时，把前端 localStorage 里的激活 Agent 同步到后端
  useEffect(() => {
    const activeId = localStorage.getItem(ACTIVE_KEY)
    if (activeId) {
      fetch('/api/v1/agents/active', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ agent_id: activeId }),
      }).catch(e => console.error('sync active agent on load failed:', e))
    }
    // 从数据库加载已连接的微信 user_id
    fetchWechatUserId()
  }, [])

  return (
    <Layout>
      <Routes>
        <Route path="/" element={<Home />} />
        <Route path="/agent" element={<AgentList />} />
        <Route path="/agent/new" element={<AgentEdit />} />
        <Route path="/agent/:id/edit" element={<AgentEdit />} />
        <Route path="/agent/:id/chat" element={<AgentChat />} />
        <Route path="/agent/:id/memory" element={<AgentMemory />} />
        <Route path="/data" element={<Data />} />
        <Route path="/connections" element={<Connections />} />
      </Routes>
    </Layout>
  )
}
