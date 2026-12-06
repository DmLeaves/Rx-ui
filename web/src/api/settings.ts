import request from './request'
import type { ApiResponse } from './request'

export interface Settings {
  webPort: string
  webBasePath: string
  webCertFile: string
  webKeyFile: string
  xrayBinPath: string
  timeZone: string
  acmeEmail: string
  acmeDnsProvider: string
  acmeDnsApiToken: string
  acmeEnabled: string
}

interface WebPortChange {
  webPort: string
  previousWebPort: string
}

export const settingsApi = {
  getAll() {
    return request.get<ApiResponse<Settings>>('/settings')
  },

  update(params: Partial<Settings>) {
    return request.put<ApiResponse<WebPortChange | undefined>>('/settings', params)
  }
}
