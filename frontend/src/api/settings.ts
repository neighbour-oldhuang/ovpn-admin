import request from './request'
import type { EmailConfig } from '@/types'

export const settingsApi = {
  getEmailConfig: () => request.get<{ data: EmailConfig }>('/settings/email'),
  
  saveEmailConfig: (data: EmailConfig) => request.post('/settings/email', data),
  
  testEmail: (email: string) => request.post('/settings/email/test', { email })
}
