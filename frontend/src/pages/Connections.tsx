import { useEffect, useRef, useState } from 'react'
import QRCode from 'qrcode'
import { setWechatUserId, clearWechatUserId, fetchWechatUserId } from '../api'
import './Connections.css'

const API = '/api/v1/wechat'

interface QRCodeData {
  session_id: string
  qrcode_url: string
  status: string
}

interface ConnectStatus {
  connected: boolean
  bot_id?: string
  user_id?: string
  created_at?: string
  listener_status?: string
}

export default function Connections() {
  const [status, setStatus] = useState<ConnectStatus | null>(null)
  const [qrData, setQrData] = useState<QRCodeData | null>(null)
  const [qrDataUrl, setQrDataUrl] = useState<string>('')
  const [polling, setPolling] = useState(false)
  const [loading, setLoading] = useState(true)
  const [connecting, setConnecting] = useState(false)
  const pollingRef = useRef(false)

  useEffect(() => {
    fetchStatus()
    fetchWechatUserId() // 从数据库加载已连接的微信 user_id
  }, [])

  async function fetchStatus() {
    try {
      const res = await fetch(`${API}/status`)
      if (res.ok) {
        const data = await res.json()
        setStatus(data)
      }
    } catch (e) {
      console.error('fetch status failed:', e)
    } finally {
      setLoading(false)
    }
  }

  async function handleConnect() {
    setConnecting(true)
    try {
      const res = await fetch(`${API}/qrcode`)
      const data = await res.json()

      if (!res.ok) {
        alert('获取二维码失败: ' + (data.error || '未知错误'))
        return
      }

      if (!data.session_id) {
        alert('获取二维码失败: 缺少 session_id')
        return
      }

      setQrData(data)

      // 用 qrcode_url 生成二维码图片
      if (data.qrcode_url) {
        const url = await QRCode.toDataURL(data.qrcode_url, {
          width: 240,
          margin: 2,
          color: { dark: '#111827', light: '#FFFFFF' },
        })
        setQrDataUrl(url)
      }

      setPolling(true)
      pollingRef.current = true
      startPolling(data.session_id)
    } catch (e) {
      console.error('get qrcode failed:', e)
      alert('获取二维码失败，请确认后端已启动')
    } finally {
      setConnecting(false)
    }
  }

  function startPolling(sessionId: string) {
    let cancelled = false

    const poll = async () => {
      while (!cancelled && pollingRef.current) {
        try {
          const res = await fetch(`${API}/qrcode/status?session_id=${sessionId}`)
          const data = await res.json()

          if (!res.ok) {
            await new Promise(r => setTimeout(r, 2000))
            continue
          }

          if (data.status === 'confirmed') {
            cancelled = true
            pollingRef.current = false
            setPolling(false)

            const connRes = await fetch(`${API}/connect`, {
              method: 'POST',
              headers: { 'Content-Type': 'application/json' },
              body: JSON.stringify({ session_id: sessionId }),
            })

            if (connRes.ok) {
              const connData = await connRes.json()
              // 存储微信 user_id，后续所有 API 自动带上
              if (connData?.session?.ilink_user_id) {
                setWechatUserId('wechat:' + connData.session.ilink_user_id)
              }
              setQrData(null)
              setQrDataUrl('')
              fetchStatus()
            }
            return
          }

          if (data.status === 'expired') {
            cancelled = true
            pollingRef.current = false
            setPolling(false)
            setQrData(null)
            setQrDataUrl('')
            alert('二维码已过期，请重新获取')
            return
          }

          await new Promise(r => setTimeout(r, 2000))
        } catch (e) {
          console.error('poll status failed:', e)
          await new Promise(r => setTimeout(r, 3000))
        }
      }
    }

    poll()
  }

  function handleCancel() {
    pollingRef.current = false
    setPolling(false)
    setQrData(null)
    setQrDataUrl('')
  }

  async function handleDisconnect() {
    try {
      await fetch(`${API}/disconnect`, { method: 'POST' })
      clearWechatUserId()
      setStatus({ connected: false })
    } catch (e) {
      console.error('disconnect failed:', e)
    }
  }

  if (loading) {
    return (
      <div className="page-container">
        <h1 className="page-title">连接</h1>
        <div className="conn-loading">加载中...</div>
      </div>
    )
  }

  return (
    <div className="page-container">
      <h1 className="page-title">连接</h1>

      <div className="conn-card card">

        {/* ---- 已连接 ---- */}
        {status?.connected ? (
          <div className="conn-connected">
            <h2 className="conn-title">已连接到微信</h2>
            <p className="conn-poem">我们总在茫茫人海寻找能共情自己的人，尝尽无人懂的孤独。<br/>众里寻他千百度，蓦然回首，那人却在，灯火阑珊处。<br/>初相见，予你长久温暖陪伴。</p>
            <button className="btn btn-danger conn-btn" onClick={handleDisconnect}>
              断开连接
            </button>
            {status?.listener_status === 'paused' && (
              <div className="conn-session-expired">
                会话已过期，请断开后重新扫码连接
              </div>
            )}
            <p className="conn-hint">
              在微信上给机器人发消息，会自动使用当前激活的 Agent 回复
            </p>
          </div>
        ) : qrData ? (
          /* ---- 显示二维码 ---- */
          <div className="conn-qr">
            <h2 className="conn-title">扫码连接微信</h2>

            {qrDataUrl ? (
              <div className="conn-qr-image-filled">
                <img src={qrDataUrl} alt="微信二维码" className="conn-qr-img" />
              </div>
            ) : qrData.qrcode_url ? (
              <div className="conn-qr-fallback">
                <p>生成二维码中...</p>
              </div>
            ) : (
              <div className="conn-qr-loading">
                <p>正在获取二维码...</p>
              </div>
            )}

            {polling && (
              <p className="conn-polling-text">请使用微信扫描二维码</p>
            )}

            <button className="btn" onClick={handleCancel} disabled={connecting}>
              取消
            </button>
          </div>
        ) : (
          /* ---- 未连接 ---- */
          <div className="conn-disconnected">
            <h2 className="conn-title">连接微信</h2>
            <p className="conn-desc">
              我们总在茫茫人海寻找能共情自己的人，尝尽无人懂的孤独。<br/>
              众里寻他千百度，蓦然回首，那人却在，灯火阑珊处。<br/>
              初相见，予你长久温暖陪伴。
            </p>
            <button
              className="btn btn-primary conn-btn"
              onClick={handleConnect}
              disabled={connecting}
            >
              {connecting ? '获取中...' : '连接微信'}
            </button>
          </div>
        )}

      </div>
    </div>
  )
}
