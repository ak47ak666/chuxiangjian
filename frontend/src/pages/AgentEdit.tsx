import { useEffect, useState } from 'react'
import { useNavigate, useParams } from 'react-router-dom'
import { agentApi, Agent, BasicInfoLayer, PersonalityLayer, ValuesLayer, ChatStyleLayer } from '../api'
import './AgentEdit.css'

type TabKey = 'basic' | 'personality' | 'values' | 'style'

const tabs: { key: TabKey; label: string }[] = [
  { key: 'basic', label: '基础信息' },
  { key: 'personality', label: '人格' },
  { key: 'values', label: '价值观' },
  { key: 'style', label: '聊天风格' },
]

const MBTI_OPTIONS = [
  { value: '', label: '请选择' },
  { value: 'INTJ', label: 'INTJ - 建筑师' },
  { value: 'INTP', label: 'INTP - 逻辑学家' },
  { value: 'ENTJ', label: 'ENTJ - 指挥官' },
  { value: 'ENTP', label: 'ENTP - 辩论家' },
  { value: 'INFJ', label: 'INFJ - 提倡者' },
  { value: 'INFP', label: 'INFP - 调停者' },
  { value: 'ENFJ', label: 'ENFJ - 主人公' },
  { value: 'ENFP', label: 'ENFP - 竞选者' },
  { value: 'ISTJ', label: 'ISTJ - 物流师' },
  { value: 'ISFJ', label: 'ISFJ - 守卫者' },
  { value: 'ESTJ', label: 'ESTJ - 总经理' },
  { value: 'ESFJ', label: 'ESFJ - 执政官' },
  { value: 'ISTP', label: 'ISTP - 鉴赏家' },
  { value: 'ISFP', label: 'ISFP - 探险家' },
  { value: 'ESTP', label: 'ESTP - 企业家' },
  { value: 'ESFP', label: 'ESFP - 表演者' },
]

const defaultBasic: BasicInfoLayer = {
  name: '', age: 0, gender: 'female', occupation: '', location: '', relationship: '', background: '',
}

const defaultPersonality: PersonalityLayer = {
  traits: [], mbti: '', hobbies: [],
}

const defaultValues: ValuesLayer = {
  principles: [], life_attitude: '', moral_stand: '',
}

const defaultStyle: ChatStyleLayer = {
  tone: '亲切自然', formality: 2, response_len: 3, emoji_freq: 3, language: 'zh', catchphrases: [],
}

const TRAIT_OPTIONS = ['开朗', '幽默', '温柔', '直率', '理性', '敏感', '沉稳', '热情', '果断', '细腻', '乐观', '严谨']

const PRINCIPLE_OPTIONS = ['真诚', '自由', '成长', '同理心', '诚信', '勇气', '正义', '包容', '创新', '感恩', '自律', '平和']

const TONE_OPTIONS = ['亲切自然', '幽默风趣', '温柔体贴', '理性冷静', '毒舌犀利', '正式专业', '活泼可爱', '沉稳内敛']

const LANGUAGE_OPTIONS = [
  { value: 'zh', label: '纯中文' },
  { value: 'mixed', label: '中英混合' },
  { value: 'en', label: '纯英文' },
]

export default function AgentEdit() {
  const { id } = useParams()
  const navigate = useNavigate()
  const isEdit = !!id

  const [activeTab, setActiveTab] = useState<TabKey>('basic')
  const [saving, setSaving] = useState(false)

  const [name, setName] = useState('')
  const [basic, setBasic] = useState<BasicInfoLayer>(defaultBasic)
  const [personality, setPersonality] = useState<PersonalityLayer>(defaultPersonality)
  const [values, setValues] = useState<ValuesLayer>(defaultValues)
  const [style, setStyle] = useState<ChatStyleLayer>(defaultStyle)

  const [newTrait, setNewTrait] = useState('')
  const [newHobby, setNewHobby] = useState('')
  const [newPrinciple, setNewPrinciple] = useState('')
  const [newCatchphrase, setNewCatchphrase] = useState('')

  useEffect(() => {
    if (isEdit) {
      loadAgent()
    }
  }, [id])

  async function loadAgent() {
    try {
      const agent = await agentApi.get(id!)
      setName(agent.name)
      setBasic(agent.basic_info || defaultBasic)
      setPersonality(agent.personality || defaultPersonality)
      setValues(agent.values || defaultValues)
      setStyle(agent.chat_style || defaultStyle)
    } catch (e) {
      console.error('load agent failed:', e)
    }
  }

  async function handleSave() {
    setSaving(true)
    try {
      const data = { name, basic_info: basic, personality, values, chat_style: style }
      if (isEdit) {
        await agentApi.update(id!, data)
      } else {
        const created = await agentApi.create(data)
        navigate('/agent')
      }
    } catch (e) {
      console.error('save failed:', e)
      alert('保存失败')
    } finally {
      setSaving(false)
    }
  }

  // Tag toggle helpers
  function toggleTag(list: string[], item: string, setter: (v: string[]) => void) {
    if (list.includes(item)) {
      setter(list.filter(i => i !== item))
    } else {
      setter([...list, item])
    }
  }

  function addCustomTag(list: string[], input: string, setter: (v: string[]) => void, reset: (v: string) => void) {
    const trimmed = input.trim()
    if (trimmed && !list.includes(trimmed)) {
      setter([...list, trimmed])
    }
    reset('')
  }

  return (
    <div className="page-container">
      <div className="edit-header">
        <button className="btn btn-text" onClick={() => navigate('/agent')}>
          &lt; 返回 Agent 列表
        </button>
        <h1 className="page-title">{isEdit ? '编辑 Agent' : '创建新 Agent'}</h1>
        <button className="btn btn-primary" onClick={handleSave} disabled={saving}>
          {saving ? '保存中...' : '保存'}
        </button>
      </div>

      <div className="edit-layout">
        {/* 左侧导航 */}
        <aside className="edit-sidebar">
          {tabs.map(tab => (
            <button
              key={tab.key}
              className={`sidebar-item ${activeTab === tab.key ? 'active' : ''}`}
              onClick={() => setActiveTab(tab.key)}
            >
              {tab.label}
            </button>
          ))}
        </aside>

        {/* 右侧内容区 */}
        <div className="edit-content">
          <div className="card edit-card">
            {activeTab === 'basic' && (
              <div className="edit-section">
                <h2 className="section-title">基础信息</h2>

                <div className="form-group">
                  <label className="form-label">你的名字</label>
                  <input className="input" value={name} onChange={e => setName(e.target.value)} placeholder="你的称呼" />
                </div>

                <div className="form-group">
                  <label className="form-label">Agent 角色名字</label>
                  <input className="input" value={basic.name} onChange={e => setBasic({ ...basic, name: e.target.value })} placeholder="例如：小暖" />
                </div>

                <div className="form-row">
                  <div className="form-group">
                    <label className="form-label">年龄</label>
                    <input className="input" type="number" value={basic.age || ''} onChange={e => setBasic({ ...basic, age: parseInt(e.target.value) || 0 })} placeholder="24" />
                  </div>
                  <div className="form-group">
                    <label className="form-label">性别</label>
                    <div className="radio-group">
                      <label className="radio-label"><input type="radio" name="gender" checked={basic.gender === 'male'} onChange={() => setBasic({ ...basic, gender: 'male' })} /> 男</label>
                      <label className="radio-label"><input type="radio" name="gender" checked={basic.gender === 'female'} onChange={() => setBasic({ ...basic, gender: 'female' })} /> 女</label>
                      <label className="radio-label"><input type="radio" name="gender" checked={basic.gender === 'other'} onChange={() => setBasic({ ...basic, gender: 'other' })} /> 其他</label>
                    </div>
                  </div>
                </div>

                <div className="form-row">
                  <div className="form-group">
                    <label className="form-label">职业</label>
                    <input className="input" value={basic.occupation} onChange={e => setBasic({ ...basic, occupation: e.target.value })} placeholder="UI设计师" />
                  </div>
                  <div className="form-group">
                    <label className="form-label">所在地</label>
                    <input className="input" value={basic.location} onChange={e => setBasic({ ...basic, location: e.target.value })} placeholder="上海" />
                  </div>
                </div>

                <div className="form-group">
                  <label className="form-label">与用户的关系</label>
                  <input className="input" value={basic.relationship} onChange={e => setBasic({ ...basic, relationship: e.target.value })} placeholder="朋友 / 工作伙伴 / 恋人" />
                </div>

                <div className="form-group">
                  <label className="form-label">背景故事</label>
                  <textarea className="textarea" rows={4} value={basic.background} onChange={e => setBasic({ ...basic, background: e.target.value })} placeholder="给 Agent 一个背景故事，让它更有生命力..." />
                </div>
              </div>
            )}

            {activeTab === 'personality' && (
              <div className="edit-section">
                <h2 className="section-title">人格设定</h2>

                <div className="form-group">
                  <label className="form-label">性格特征（点击选择/取消）</label>
                  <div className="tag-grid">
                    {TRAIT_OPTIONS.map(t => (
                      <span key={t} className={`tag ${personality.traits.includes(t) ? 'tag-active' : ''}`} onClick={() => toggleTag(personality.traits, t, v => setPersonality({ ...personality, traits: v }))}>
                        {t}
                      </span>
                    ))}
                    {personality.traits.filter(t => !TRAIT_OPTIONS.includes(t)).map(t => (
                      <span key={t} className="tag tag-active">
                        {t}
                        <span className="tag-remove" onClick={() => setPersonality({ ...personality, traits: personality.traits.filter(i => i !== t) })}>&times;</span>
                      </span>
                    ))}
                  </div>
                  <div className="custom-add">
                    <input className="input" value={newTrait} onChange={e => setNewTrait(e.target.value)} placeholder="输入自定义特征" onKeyDown={e => { if (e.key === 'Enter') addCustomTag(personality.traits, newTrait, v => setPersonality({ ...personality, traits: v }), setNewTrait) }} />
                    <button className="btn btn-sm" onClick={() => addCustomTag(personality.traits, newTrait, v => setPersonality({ ...personality, traits: v }), setNewTrait)}>添加</button>
                  </div>
                </div>

                <div className="form-group">
                  <label className="form-label">MBTI 人格类型</label>
                  <select className="select" value={personality.mbti} onChange={e => setPersonality({ ...personality, mbti: e.target.value })}>
                    {MBTI_OPTIONS.map(o => <option key={o.value} value={o.value}>{o.label}</option>)}
                  </select>
                </div>

                <div className="form-group">
                  <label className="form-label">兴趣爱好</label>
                  <div className="tag-grid">
                    {personality.hobbies.map(h => (
                      <span key={h} className="tag tag-active">
                        {h}
                        <span className="tag-remove" onClick={() => setPersonality({ ...personality, hobbies: personality.hobbies.filter(i => i !== h) })}>&times;</span>
                      </span>
                    ))}
                  </div>
                  <div className="custom-add">
                    <input className="input" value={newHobby} onChange={e => setNewHobby(e.target.value)} placeholder="输入兴趣爱好" onKeyDown={e => { if (e.key === 'Enter') addCustomTag(personality.hobbies, newHobby, v => setPersonality({ ...personality, hobbies: v }), setNewHobby) }} />
                    <button className="btn btn-sm" onClick={() => addCustomTag(personality.hobbies, newHobby, v => setPersonality({ ...personality, hobbies: v }), setNewHobby)}>添加</button>
                  </div>
                </div>
              </div>
            )}

            {activeTab === 'values' && (
              <div className="edit-section">
                <h2 className="section-title">价值观设定</h2>

                <div className="form-group">
                  <label className="form-label">核心价值观（点击选择/取消）</label>
                  <div className="tag-grid">
                    {PRINCIPLE_OPTIONS.map(p => (
                      <span key={p} className={`tag ${values.principles.includes(p) ? 'tag-active' : ''}`} onClick={() => toggleTag(values.principles, p, v => setValues({ ...values, principles: v }))}>
                        {p}
                      </span>
                    ))}
                    {values.principles.filter(p => !PRINCIPLE_OPTIONS.includes(p)).map(p => (
                      <span key={p} className="tag tag-active">
                        {p}
                        <span className="tag-remove" onClick={() => setValues({ ...values, principles: values.principles.filter(i => i !== p) })}>&times;</span>
                      </span>
                    ))}
                  </div>
                  <div className="custom-add">
                    <input className="input" value={newPrinciple} onChange={e => setNewPrinciple(e.target.value)} placeholder="输入自定义价值观" onKeyDown={e => { if (e.key === 'Enter') addCustomTag(values.principles, newPrinciple, v => setValues({ ...values, principles: v }), setNewPrinciple) }} />
                    <button className="btn btn-sm" onClick={() => addCustomTag(values.principles, newPrinciple, v => setValues({ ...values, principles: v }), setNewPrinciple)}>添加</button>
                  </div>
                </div>

                <div className="form-group">
                  <label className="form-label">人生态度</label>
                  <textarea className="textarea" rows={3} value={values.life_attitude} onChange={e => setValues({ ...values, life_attitude: e.target.value })} placeholder="保持好奇心，享受过程也注重结果..." />
                </div>

                <div className="form-group">
                  <label className="form-label">道德立场</label>
                  <select className="select" value={values.moral_stand} onChange={e => setValues({ ...values, moral_stand: e.target.value })}>
                    <option value="">请选择</option>
                    <option value="温和实用主义">温和实用主义</option>
                    <option value="原则至上">原则至上</option>
                    <option value="结果导向">结果导向</option>
                    <option value="人文关怀">人文关怀</option>
                    <option value="中庸之道">中庸之道</option>
                  </select>
                </div>
              </div>
            )}

            {activeTab === 'style' && (
              <div className="edit-section">
                <h2 className="section-title">聊天风格设定</h2>

                <div className="form-group">
                  <label className="form-label">语气</label>
                  <select className="select" value={style.tone} onChange={e => setStyle({ ...style, tone: e.target.value })}>
                    {TONE_OPTIONS.map(t => <option key={t} value={t}>{t}</option>)}
                  </select>
                </div>

                <div className="form-group">
                  <label className="form-label">正式程度：{style.formality}/5（{['极轻松', '偏轻松', '适中', '偏正式', '极正式'][style.formality - 1] || '适中'}）</label>
                  <input type="range" min={1} max={5} value={style.formality} onChange={e => setStyle({ ...style, formality: parseInt(e.target.value) })} />
                  <div className="range-labels"><span>非正式</span><span>正式</span></div>
                </div>

                <div className="form-group">
                  <label className="form-label">回复长度：{style.response_len}/5（{['极简洁', '偏简洁', '适中', '偏详细', '极详细'][style.response_len - 1] || '适中'}）</label>
                  <input type="range" min={1} max={5} value={style.response_len} onChange={e => setStyle({ ...style, response_len: parseInt(e.target.value) })} />
                  <div className="range-labels"><span>简洁</span><span>详细</span></div>
                </div>

                <div className="form-group">
                  <label className="form-label">Emoji 使用频率：{style.emoji_freq}/5</label>
                  <input type="range" min={1} max={5} value={style.emoji_freq} onChange={e => setStyle({ ...style, emoji_freq: parseInt(e.target.value) })} />
                  <div className="range-labels"><span>从不</span><span>频繁</span></div>
                </div>

                <div className="form-group">
                  <label className="form-label">语言偏好</label>
                  <div className="radio-group">
                    {LANGUAGE_OPTIONS.map(o => (
                      <label key={o.value} className="radio-label">
                        <input type="radio" name="lang" checked={style.language === o.value} onChange={() => setStyle({ ...style, language: o.value })} /> {o.label}
                      </label>
                    ))}
                  </div>
                </div>

                <div className="form-group">
                  <label className="form-label">口头禅（可选）</label>
                  <div className="tag-grid">
                    {style.catchphrases.map(c => (
                      <span key={c} className="tag tag-active">
                        {c}
                        <span className="tag-remove" onClick={() => setStyle({ ...style, catchphrases: style.catchphrases.filter(i => i !== c) })}>&times;</span>
                      </span>
                    ))}
                  </div>
                  <div className="custom-add">
                    <input className="input" value={newCatchphrase} onChange={e => setNewCatchphrase(e.target.value)} placeholder="输入口头禅" onKeyDown={e => { if (e.key === 'Enter') addCustomTag(style.catchphrases, newCatchphrase, v => setStyle({ ...style, catchphrases: v }), setNewCatchphrase) }} />
                    <button className="btn btn-sm" onClick={() => addCustomTag(style.catchphrases, newCatchphrase, v => setStyle({ ...style, catchphrases: v }), setNewCatchphrase)}>添加</button>
                  </div>
                </div>
              </div>
            )}
          </div>
        </div>
      </div>
    </div>
  )
}
