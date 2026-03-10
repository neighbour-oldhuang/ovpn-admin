import request from './request'

export const k8sServerApi = {
  list: () => request.get('/k8s-servers'),
  
  get: (id: number) => request.get(`/k8s-servers/${id}`),
  
  init: (data: any) => request.post('/k8s-servers', data),
  
  delete: (id: number) => request.delete(`/k8s-servers/${id}`),
  
  getStatus: (id: number) => request.get(`/k8s-servers/${id}/status`),
  
  scale: (id: number, replicas: number) => 
    request.post(`/k8s-servers/${id}/scale`, { replicas }),
  
  start: (id: number) => request.post(`/k8s-servers/${id}/start`),
  
  // 客户端管理
  listClients: (serverId: number) => request.get(`/k8s-servers/${serverId}/clients`),
  
  createClient: (data: any) => request.post(`/k8s-servers/${data.k8s_server_id}/clients`, data),
  
  downloadClientConfig: (clientId: number) => 
    request.get(`/k8s-servers/clients/${clientId}/config`, { responseType: 'blob' }),
  
  revokeClient: (clientId: number) => 
    request.post(`/k8s-servers/clients/${clientId}/revoke`),
  
  // Service 管理
  listServices: (serverId: number) => request.get(`/k8s-servers/${serverId}/services`),
  
  createService: (serverId: number, data: any) => 
    request.post(`/k8s-servers/${serverId}/services`, data),
  
  deleteService: (serverId: number, serviceName: string) => 
    request.delete(`/k8s-servers/${serverId}/services/${serviceName}`)
}
