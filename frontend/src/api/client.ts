import api from './request'
import type { Client, CreateClientRequest } from '@/types'

export const clientApi = {
  // 创建客户端
  create: (data: CreateClientRequest) => 
    api.post<{ client: Client, password: string }>('/clients', data),

  // 获取客户端列表
  list: (serverId?: number) => 
    api.get<Client[]>('/clients', { params: { server_id: serverId } }),

  // 下载客户端配置
  downloadConfig: async (id: number) => {
    return await api.get(`/clients/${id}/config`, { 
      responseType: 'blob'
    })
  },

  // 获取 MFA 二维码
  getMFAQR: (id: number) => {
    return api.get(`/clients/${id}/mfa-qr`, { responseType: 'blob' })
  },

  // 重置 MFA
  resetMFA: (id: number) => 
    api.post(`/clients/${id}/mfa-reset`),

  // 重置密码
  resetPassword: (id: number) => 
    api.post<{ password: string }>(`/clients/${id}/password-reset`),

  // 吊销客户端
  revoke: (id: number) => 
    api.post(`/clients/${id}/revoke`),

  // 续期客户端
  renew: (id: number) => 
    api.post(`/clients/${id}/renew`),

  // 启用/禁用客户端
  toggle: (id: number, enabled: boolean) => 
    api.put(`/clients/${id}`, { enabled }),

  // 删除客户端
  delete: (id: number) => 
    api.delete(`/clients/${id}`)
}
