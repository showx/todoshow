export const TYPE_LABEL = { story: '需求', task: '任务', bug: '缺陷' }
export const STATUS_LABEL = {
  todo: '未开始',
  in_progress: '进行中',
  testing: '测试中',
  done: '已完成',
}
export const STATUS_ORDER = ['todo', 'in_progress', 'testing', 'done']
export const PRIORITY_OPTIONS = ['P0', 'P1', 'P2', 'P3']
export const ITER_STATUS_LABEL = { planning: '规划中', active: '进行中', closed: '已关闭' }
export const ROLE_LABEL = { owner: '负责人', admin: '管理员', member: '成员' }

export function typePrefix(type) {
  return { story: 'STORY', task: 'TASK', bug: 'BUG' }[type] || 'ITEM'
}

export function displayId(item) {
  if (!item) return ''
  return `${typePrefix(item.type)}-${item.number}`
}

export function initial(name) {
  const s = (name || '?').trim()
  return s.slice(0, 1).toUpperCase()
}

export function formatTime(v) {
  if (!v) return ''
  const d = new Date(v)
  if (Number.isNaN(d.getTime())) return v
  const pad = (n) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}`
}

export function toast(message) {
  const el = document.createElement('div')
  el.className = 'toast'
  el.textContent = message
  document.body.appendChild(el)
  setTimeout(() => el.remove(), 2200)
}
