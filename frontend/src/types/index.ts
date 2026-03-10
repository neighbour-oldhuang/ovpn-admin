export interface ServerInstance {
  id: number
  name: string
  public_addr: string
  config_path: string
  mgmt_host: string
  mgmt_port: number
  protocol: string
  port: number
  network: string
  netmask: string
  status: 'running' | 'stopped' | 'error'
  init_status: 'pending' | 'running' | 'done' | 'error'
  init_log: string
  version: string
  ca_expire_days: number
  ca_expiry: string
  dns: string
  routes: string
  cipher: string
  auth: string
  compression: string
  max_clients: number
  tls_version_min: string
  redirect_gateway: boolean
  client_to_client: boolean
  duplicate_cn: boolean
  ipv6_network: string
  created_at: string
  updated_at: string
}

export interface Client {
  id: number
  server_id: number
  common_name: string
  username: string
  email: string
  static_ip: string
  static_ipv6: string
  routes: string
  enabled: boolean
  mfa_enabled: boolean
  cert_expire_days: number
  cert_serial: string
  cert_expiry: string
  revoked: boolean
  revoked_at?: string
  created_at: string
  updated_at: string
}

export interface User {
  id: number
  username: string
  email: string
  role: 'admin' | 'operator' | 'viewer'
  mfa_enabled: boolean
  created_at: string
}

export interface ConnectionLog {
  id: number
  server_id: number
  client_id: number
  common_name: string
  real_address: string
  virtual_addr: string
  bytes_received: number
  bytes_sent: number
  connected_at: string
  disconnected_at?: string
}

export interface InitServerRequest {
  name: string
  base_dir: string
  easy_rsa_path: string
  public_addr: string
  port: number
  protocol: 'udp' | 'tcp'
  network: string
  netmask: string
  dns: string[]
  routes: string[]
  cipher: string
  auth: string
  mgmt_port: number
  compression?: string
  max_clients: number
  dh_key_size: number
  tls_version_min: string
  redirect_gateway: boolean
  client_to_client: boolean
  duplicate_cn: boolean
  ipv6_network: string
}

export interface UpdateServerConfigRequest {
  public_addr: string
  protocol: 'udp' | 'tcp'
  port: number
  dns: string[]
  routes: string[]
  cipher: string
  auth: string
  compression?: string
  max_clients: number
  tls_version_min: string
  redirect_gateway: boolean
  client_to_client: boolean
  duplicate_cn: boolean
  ipv6_network: string
  ca_expire_days?: number
}

export interface CreateClientRequest {
  server_id: number
  common_name: string
  username: string
  email: string
  static_ip?: string
  routes?: string
  mfa_enabled: boolean
  cert_expire_days?: number
}

export interface EmailConfig {
  id?: number
  smtp_host: string
  smtp_port: number
  username: string
  password?: string
  from_email: string
  from_name: string
  use_tls: boolean
  created_at?: string
  updated_at?: string
}
