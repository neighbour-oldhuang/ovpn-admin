import api from './request'
import type { User } from '@/types'

export const authApi = {
  // 登录
  login: (username: string, password: string, mfaCode?: string) => 
    api.post<{ token: string; user: User }>('/auth/login', { 
      username, 
      password, 
      mfa_code: mfaCode 
    }),

  // 启用 MFA
  enableMFA: () => 
    api.post<{ secret: string; qr_url: string }>('/auth/mfa/enable'),

  // 确认 MFA
  confirmMFA: (secret: string, code: string) => 
    api.post('/auth/mfa/confirm', { secret, code }),

  // 禁用 MFA
  disableMFA: () => 
    api.post('/auth/mfa/disable')
}
