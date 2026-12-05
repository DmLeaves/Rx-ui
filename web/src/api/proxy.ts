import request from './request'
import type { ApiResponse } from './request'

// 上游协议：简单代理 socks/http；复杂代理 vless/vmess/trojan/shadowsocks
export type ProxyProtocol = 'socks' | 'http' | 'vless' | 'vmess' | 'trojan' | 'shadowsocks'

// 连锁（上游）代理
export interface ChainedProxy {
  id: number
  remark: string
  protocol: ProxyProtocol
  host: string
  port: number
  username: string
  password: string
  enable: boolean
  // 复杂协议的原始 Xray outbound JSON（socks/http 为空）
  settings: string
  streamSettings: string
  createdAt: string
  updatedAt: string
}

export interface ProxyUpsertParams {
  remark?: string
  protocol?: ProxyProtocol
  host?: string
  port?: number
  username?: string
  password?: string
  enable?: boolean
  // 直接粘贴 "host:port:user:pass"（socks/http），后端解析后覆盖结构化字段
  raw?: string
  // 分享链接（vless:// vmess:// trojan:// ss:// socks:// http://），后端解析后覆盖全部字段
  link?: string
  // 高级模式：直接提供 outbound 的原始 Xray JSON（配合 protocol）
  settings?: string
  streamSettings?: string
}

export const proxyApi = {
  list() {
    return request.get<ApiResponse<ChainedProxy[]>>('/proxies')
  },

  create(params: ProxyUpsertParams) {
    return request.post<ApiResponse<ChainedProxy>>('/proxies', params)
  },

  update(id: number, params: ProxyUpsertParams) {
    return request.put<ApiResponse<ChainedProxy>>(`/proxies/${id}`, params)
  },

  delete(id: number) {
    return request.delete<ApiResponse>(`/proxies/${id}`)
  },

  // 设置/清除某客户端的连锁代理；proxyId 传 null 表示恢复直连（不走代理）
  setClientProxy(clientId: number, proxyId: number | null) {
    return request.put<ApiResponse>(`/clients/${clientId}/proxy`, { proxyId })
  }
}
