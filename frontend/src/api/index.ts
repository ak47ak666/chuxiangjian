const BASE_URL = '/api/v1';

// 微信 user_id（内存变量，不从 localStorage 读）
let wechatUserId = ''

// 从后端数据库读取已连接的微信 user_id
export async function fetchWechatUserId(): Promise<string> {
  try {
    const res = await fetch(`${BASE_URL}/wechat/status`)
    if (res.ok) {
      const data = await res.json()
      if (data.connected && data.user_id) {
        wechatUserId = 'wechat:' + data.user_id
        return wechatUserId
      }
    }
  } catch {}
  wechatUserId = ''
  return ''
}

export function setWechatUserId(id: string) {
  wechatUserId = id
}

export function clearWechatUserId() {
  wechatUserId = ''
}

function getWechatUserId(): string {
  return wechatUserId
}

async function request<T>(url: string, options?: RequestInit): Promise<T> {
  const res = await fetch(`${BASE_URL}${url}`, {
    headers: { 'Content-Type': 'application/json' },
    ...options,
  });
  if (!res.ok) {
    const err = await res.json().catch(() => ({ error: res.statusText }));
    throw new Error(err.error || `HTTP ${res.status}`);
  }
  if (res.status === 204) return undefined as T;
  return res.json();
}

// ===== Agent =====

export interface BasicInfoLayer {
  name: string;
  age: number;
  gender: string;
  occupation: string;
  location: string;
  relationship: string;
  background: string;
}

export interface PersonalityLayer {
  traits: string[];
  mbti: string;
  hobbies: string[];
}

export interface ValuesLayer {
  principles: string[];
  life_attitude: string;
  moral_stand: string;
}

export interface ChatStyleLayer {
  tone: string;
  formality: number;
  response_len: number;
  emoji_freq: number;
  language: string;
  catchphrases: string[];
}

export interface Agent {
  id: string;
  name: string;
  basic_info: BasicInfoLayer;
  personality: PersonalityLayer;
  values: ValuesLayer;
  chat_style: ChatStyleLayer;
  created_at: string;
  updated_at: string;
}

export const agentApi = {
  list: () => request<Agent[]>('/agents'),
  get: (id: string) => request<Agent>(`/agents/${id}`),
  create: (data: Partial<Agent>) =>
    request<Agent>('/agents', { method: 'POST', body: JSON.stringify(data) }),
  update: (id: string, data: Partial<Agent>) =>
    request<Agent>(`/agents/${id}`, { method: 'PUT', body: JSON.stringify(data) }),
  delete: (id: string) =>
    request<void>(`/agents/${id}`, { method: 'DELETE' }),
  preview: (id: string) =>
    request<{ prompt: string }>(`/agents/${id}/preview`),
  activate: (id: string) =>
    request<void>(`/agents/${id}/activate`, { method: 'POST' }),
};

// ===== Chat =====

export interface ChatResponse {
  reply: string;
  session_id: string;
}

export const chatApi = {
  send: (agentId: string, message: string, userId?: string) => {
    const uid = userId || getWechatUserId()
    const headers: Record<string, string> = { 'Content-Type': 'application/json' };
    if (uid) headers['X-User-ID'] = uid;
    return request<ChatResponse>('/chat', {
      method: 'POST',
      headers,
      body: JSON.stringify({ agent_id: agentId, message, stream: false }),
    });
  },
};

// ===== Memory =====

export interface DailyMemory {
  id: number;
  agent_id: string;
  user_id: string;
  date: string;
  summary: string;
  mem_ids: number[];
  created_at: string;
}

export interface ChatMessage {
  id: number;
  agent_id: string;
  user_id: string;
  session_id: string;
  role: string;
  content: string;
  created_at: string;
}

export interface PaginatedResponse<T> {
  data: T[];
  total: number;
  page: number;
}

export const memoryApi = {
  dailyList: (agentId: string, page = 1, pageSize = 10, userId?: string) => {
    const uid = userId || getWechatUserId()
    const params = new URLSearchParams({ page: String(page), page_size: String(pageSize) });
    if (uid) params.set('user_id', uid);
    return request<PaginatedResponse<DailyMemory>>(`/agents/${agentId}/memories/daily?${params}`);
  },
  messages: (agentId: string, page = 1, pageSize = 20, userId?: string) => {
    const uid = userId || getWechatUserId()
    const params = new URLSearchParams({ page: String(page), page_size: String(pageSize) });
    if (uid) params.set('user_id', uid);
    return request<PaginatedResponse<ChatMessage>>(`/agents/${agentId}/memories/messages?${params}`);
  },
  query: (agentId: string, date: string, userId?: string) => {
    const uid = userId || getWechatUserId() || 'default'
    return request<{ result: string }>('/memory/query', {
      method: 'POST',
      body: JSON.stringify({ agent_id: agentId, user_id: uid, date }),
    });
  },
};

// ===== WeChat =====

export interface WeChatQRCode {
  qrcode_url: string
  qrcode_image: string
}

export interface WeChatStatus {
  connected: boolean
  status?: string
  ilink_user_id?: string
  listening?: boolean
}

export const wechatApi = {
  getQRCode: () => request<WeChatQRCode>('/wechat/qrcode'),
  getStatus: () => request<WeChatStatus>('/wechat/status'),
  connect: () => request<WeChatStatus>('/wechat/connect', { method: 'POST' }),
  disconnect: () => request<{ connected: boolean }>('/wechat/disconnect', { method: 'POST' }),
};
