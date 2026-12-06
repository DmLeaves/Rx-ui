import request from './request'
import type { ApiResponse } from './request'

export type SingBoxProtocol = 'vless' | 'hysteria2' | 'tuic' | 'anytls'
export type SingBoxTLSMode = 'existing' | 'self-signed' | 'acme' | 'reality'

export interface SingBoxDeployParams {
  protocol: SingBoxProtocol
  certificateId?: number
  tlsMode?: SingBoxTLSMode
  acmeEmail?: string
  name?: string
  host?: string
  serverName?: string
  port?: number
}

export interface SingBoxNode extends Required<Omit<SingBoxDeployParams, 'acmeEmail'>> {
  id: number
  network: 'tcp' | 'udp'
  link?: string
  clientOutbound: Record<string, unknown>
  clientConfig: Record<string, unknown>
}

export const singBoxApi = {
  list() {
    return request.get<ApiResponse<{ running: boolean; nodes: SingBoxNode[]; realityServerName: string }>>('/sing-box/nodes')
  },
  deploy(params: SingBoxDeployParams) {
    return request.post<ApiResponse<SingBoxNode>>('/sing-box/nodes', params, { timeout: 200_000 })
  },
  delete(id: number) {
    return request.delete<ApiResponse>(`/sing-box/nodes/${id}`)
  }
}
