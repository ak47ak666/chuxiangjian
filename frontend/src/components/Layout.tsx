import { NavLink, Outlet } from 'react-router-dom'
import { ReactNode } from 'react'
import './Layout.css'

interface LayoutProps {
  children?: ReactNode
}

export default function Layout({ children }: LayoutProps) {
  return (
    <div className="layout">
      <header className="header">
        <div className="header-inner">
          <div className="header-left">
            <NavLink to="/" className="logo">
              初相见
            </NavLink>
          </div>
          <nav className="nav">
            <NavLink to="/" end className={({ isActive }) => `nav-link ${isActive ? 'active' : ''}`}>
              首页
            </NavLink>
            <NavLink to="/agent" className={({ isActive }) => `nav-link ${isActive ? 'active' : ''}`}>
              Agent
            </NavLink>
            <NavLink to="/data" className={({ isActive }) => `nav-link ${isActive ? 'active' : ''}`}>
              数据
            </NavLink>
            <NavLink to="/connections" className={({ isActive }) => `nav-link ${isActive ? 'active' : ''}`}>
              连接
            </NavLink>
          </nav>
        </div>
      </header>
      <main className="main">
        {children || <Outlet />}
      </main>
    </div>
  )
}
