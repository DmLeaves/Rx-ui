/**
 * 格式化字节数
 */
export function formatBytes(bytes: number): string {
  if (!Number.isFinite(bytes) || bytes < 0) return '—'
  if (bytes === 0) return '0 B'
  const k = 1024
  const sizes = ['B', 'KB', 'MB', 'GB', 'TB', 'PB', 'EB']
  const i = Math.max(0, Math.min(sizes.length - 1, Math.floor(Math.log(bytes) / Math.log(k))))
  return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i]
}

/**
 * 格式化时间戳为日期
 */
export function formatTimestamp(timestamp: number): string {
  if (!timestamp) return '-'
  return new Date(timestamp).toLocaleDateString('zh-CN')
}

/**
 * 格式化秒数为可读时间
 */
export function formatDuration(seconds: number): string {
  if (!Number.isFinite(seconds) || seconds < 0) return '—'
  if (seconds < 60) return `${Math.floor(seconds)}秒`
  const days = Math.floor(seconds / 86400)
  const hours = Math.floor((seconds % 86400) / 3600)
  const mins = Math.floor((seconds % 3600) / 60)
  
  if (days > 0) return `${days}天 ${hours}小时`
  if (hours > 0) return `${hours}小时 ${mins}分钟`
  return `${mins}分钟`
}

// API 客户端可能使用 Unix 秒，日期控件则使用毫秒。
export function expiryMillis(value: number) {
  return value > 0 && value < 10_000_000_000 ? value * 1000 : value
}

export function formatExpiry(timestamp: number): string {
  if (!timestamp) return '永久'
  const date = new Date(expiryMillis(timestamp))
  const now = new Date()
  if (date < now) return '已过期'
  return date.toLocaleDateString('zh-CN')
}

/**
 * 计算距离过期的天数
 */
export function daysUntilExpiry(timestamp: number): number {
  if (!timestamp) return Infinity
  const date = new Date(expiryMillis(timestamp))
  const now = new Date()
  return Math.ceil((date.getTime() - now.getTime()) / (1000 * 60 * 60 * 24))
}

/**
 * 生成随机字符串
 */
export function generateRandomString(length: number = 16): string {
  const chars = 'ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789'
  let result = ''
  const limit = Math.floor(256 / chars.length) * chars.length
  while (result.length < length) {
    for (const byte of crypto.getRandomValues(new Uint8Array(32))) {
      if (byte < limit) result += chars[byte % chars.length]
      if (result.length === length) break
    }
  }
  return result
}
