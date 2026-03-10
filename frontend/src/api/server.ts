import api from './request'
import type { ServerInstance, InitServerRequest, UpdateServerConfigRequest } from '@/types'

export const serverApi = {
  init: (data: InitServerRequest) =>
    api.post<ServerInstance>('/servers', data),

  list: () =>
    api.get<ServerInstance[]>('/servers'),

  get: (id: number) =>
    api.get<ServerInstance>(`/servers/${id}`),

  start: (id: number) =>
    api.post(`/servers/${id}/start`),

  stop: (id: number) =>
    api.post(`/servers/${id}/stop`),

  updateConfig: (id: number, data: UpdateServerConfigRequest) =>
    api.put(`/servers/${id}/config`, data),

  delete: (id: number) =>
    api.delete(`/servers/${id}`)
}
