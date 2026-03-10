<template>
  <div class="clients-container">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>客户端管理</span>
          <el-button type="primary" @click="showCreateDialog = true">
            <el-icon><Plus /></el-icon>
            创建客户端
          </el-button>
        </div>
      </template>

      <el-tabs v-model="activeTab">
        <!-- 客户端配置标签页 -->
        <el-tab-pane label="客户端配置" name="config">
          <el-table :data="clients" v-loading="loading">
            <el-table-column prop="username" label="用户名" />
            <el-table-column prop="common_name" label="证书名称" />
            <el-table-column prop="email" label="邮箱" />
            <el-table-column prop="static_ip" label="静态 IP" />
            <el-table-column prop="enabled" label="状态">
              <template #default="{ row }">
                <el-tag :type="row.enabled ? 'success' : 'danger'">
                  {{ row.enabled ? '启用' : '禁用' }}
                </el-tag>
              </template>
            </el-table-column>
            <el-table-column prop="mfa_enabled" label="MFA">
              <template #default="{ row }">
                <el-tag :type="row.mfa_enabled ? 'success' : 'info'">
                  {{ row.mfa_enabled ? '已启用' : '未启用' }}
                </el-tag>
              </template>
            </el-table-column>
            <el-table-column prop="cert_expiry" label="证书过期时间" width="150">
              <template #default="{ row }">
                <span v-if="row.cert_expiry && row.cert_expiry !== '0001-01-01T00:00:00Z'">
                  {{ formatDate(row.cert_expiry) }}
                </span>
                <span v-else style="color: #909399;">未设置</span>
              </template>
            </el-table-column>
            <el-table-column label="操作" width="400">
              <template #default="{ row }">
                <el-button type="primary" size="small" @click="downloadConfig(row.id)">
                  下载配置
                </el-button>
                <el-button 
                  v-if="row.mfa_enabled" 
                  type="success" 
                  size="small" 
                  @click="showMFAQR(row)"
                >
                  MFA 二维码
                </el-button>
                <el-button type="primary" size="small" plain @click="resetPassword(row)">
                  重置密码
                </el-button>
                <el-button type="warning" size="small" @click="renewClient(row.id)">
                  续期
                </el-button>
                <el-button type="danger" size="small" @click="revokeClient(row.id)">
                  吊销
                </el-button>
                <el-button type="danger" size="small" plain @click="deleteClient(row.id)">
                  删除
                </el-button>
              </template>
            </el-table-column>
          </el-table>
        </el-tab-pane>

        <!-- 在线客户端标签页 -->
        <el-tab-pane label="在线客户端" name="online">
          <div style="margin-bottom: 10px;">
            <el-button type="primary" @click="loadOnlineClients" :loading="onlineLoading">
              <el-icon><Refresh /></el-icon>
              刷新
            </el-button>
          </div>
          <el-table :data="onlineClients" v-loading="onlineLoading">
            <el-table-column prop="common_name" label="用户名" />
            <el-table-column prop="real_address" label="真实地址" width="180" />
            <el-table-column prop="virtual_address" label="虚拟地址" width="120" />
            <el-table-column v-if="serverType === 'k8s'" prop="pod_name" label="Pod" width="200" />
            <el-table-column prop="bytes_received" label="接收流量" width="120">
              <template #default="{ row }">
                {{ formatBytes(row.bytes_received) }}
              </template>
            </el-table-column>
            <el-table-column prop="bytes_sent" label="发送流量" width="120">
              <template #default="{ row }">
                {{ formatBytes(row.bytes_sent) }}
              </template>
            </el-table-column>
            <el-table-column prop="connected_since" label="连接时间" width="180" />
            <el-table-column label="操作" width="120">
              <template #default="{ row }">
                <el-button type="danger" size="small" @click="kickClient(row.common_name)">
                  断开
                </el-button>
              </template>
            </el-table-column>
          </el-table>
        </el-tab-pane>
      </el-tabs>
    </el-card>

    <!-- 创建客户端对话框 -->
    <el-dialog v-model="showCreateDialog" title="创建客户端" width="550px">
      <el-alert type="info" :closable="false" style="margin-bottom: 20px;">
        <strong>证书共享说明:</strong> 多个用户可以使用同一个证书名称,通过不同的用户名和密码登录
      </el-alert>
      
      <el-form :model="createForm" label-width="120px">
        <el-divider content-position="left">认证信息</el-divider>
        
        <el-form-item label="证书名称" required>
          <el-autocomplete
            v-model="createForm.common_name"
            :fetch-suggestions="searchCerts"
            placeholder="选择已有证书或输入新名称"
            style="width: 100%"
            clearable
          >
            <template #prepend>
              <el-icon><Key /></el-icon>
            </template>
            <template #default="{ item }">
              <div>
                <el-icon><Key /></el-icon>
                {{ item.value }}
                <el-tag size="small" type="success" style="margin-left: 10px;">已存在</el-tag>
              </div>
            </template>
          </el-autocomplete>
          <div style="color: #909399; font-size: 12px; margin-top: 5px;">
            <el-icon><InfoFilled /></el-icon>
            选择已有证书可复用,输入新名称将生成新证书
          </div>
        </el-form-item>
        
        <el-form-item label="登录用户名" required>
          <el-input v-model="createForm.username" placeholder="例如: user1">
            <template #prepend>
              <el-icon><User /></el-icon>
            </template>
          </el-input>
          <div style="color: #909399; font-size: 12px; margin-top: 5px;">
            <el-icon><InfoFilled /></el-icon>
            VPN 连接时使用的用户名,必须唯一
          </div>
        </el-form-item>
        
        <el-divider content-position="left">可选配置</el-divider>
        
        <el-form-item label="邮箱">
          <el-input v-model="createForm.email" placeholder="user@example.com" />
        </el-form-item>
        
        <el-form-item label="静态 IP">
          <el-input v-model="createForm.static_ip" placeholder="留空则自动分配" />
        </el-form-item>
        
        <el-form-item label="证书有效期">
          <el-input-number v-model="createForm.cert_expire_days" :min="30" :max="36500" />
          <span style="margin-left: 10px; color: #909399; font-size: 12px;">
            天（默认 825 天 ≈ 2.3 年）
          </span>
        </el-form-item>
        
        <el-form-item label="启用 MFA">
          <el-switch v-model="createForm.mfa_enabled" />
          <span style="margin-left: 10px; color: #909399; font-size: 12px;">
            双因素认证,更安全
          </span>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showCreateDialog = false">取消</el-button>
        <el-button type="primary" @click="handleCreate" :loading="createLoading">
          创建
        </el-button>
      </template>
    </el-dialog>

    <!-- MFA 二维码对话框 -->
    <el-dialog v-model="showMFADialog" title="MFA 二维码" width="400px">
      <div style="text-align: center;">
        <p style="margin-bottom: 20px;">
          使用 Google Authenticator 或其他 TOTP 应用扫描此二维码
        </p>
        <img v-if="mfaQRUrl" :src="mfaQRUrl" alt="MFA QR Code" style="max-width: 100%;" />
        <p style="margin-top: 20px; color: #909399; font-size: 14px;">
          客户端名称: {{ currentMFAClient }}
        </p>
      </div>
      <template #footer>
        <el-button @click="showMFADialog = false">关闭</el-button>
        <el-button type="warning" @click="handleResetMFA">重置 MFA</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted, watch } from 'vue'
import { useRoute } from 'vue-router'
import { clientApi } from '@/api/client'
import { k8sServerApi } from '@/api/k8s-server'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Plus, Refresh, Key, User, InfoFilled } from '@element-plus/icons-vue'
import type { Client, CreateClientRequest } from '@/types'
import axios from 'axios'

const route = useRoute()
const serverId = Number(route.query.server_id || route.params.id)
const serverType = ref((route.query.server_type as string) || 'local') // 'local' 或 'k8s'

// 自动检测服务器类型
const detectServerType = async () => {
  if (route.query.server_type) return // 如果 URL 已指定类型,直接使用
  
  try {
    const token = localStorage.getItem('token')
    // 先尝试 K8s API
    await axios.get(`/api/k8s-servers/${serverId}`, {
      headers: { Authorization: `Bearer ${token}` }
    })
    serverType.value = 'k8s'
    createForm.k8s_server_id = serverId
    createForm.server_id = 0
  } catch {
    // K8s API 失败，使用 local
    serverType.value = 'local'
    createForm.server_id = serverId
    createForm.k8s_server_id = undefined
  }
}

const activeTab = ref('config')
const loading = ref(false)
const onlineLoading = ref(false)
const createLoading = ref(false)
const showCreateDialog = ref(false)
const showMFADialog = ref(false)
const mfaQRUrl = ref('')
const currentMFAClient = ref('')
const currentMFAClientId = ref(0)
const clients = ref<Client[]>([])
const onlineClients = ref<any[]>([])
const existingCerts = ref<string[]>([])

const createForm = reactive<CreateClientRequest>({
  server_id: serverId,
  k8s_server_id: serverType.value === 'k8s' ? serverId : undefined,
  common_name: '',
  username: '',
  email: '',
  static_ip: '',
  mfa_enabled: true,
  cert_expire_days: 825
})

const searchCerts = (queryString: string, cb: any) => {
  const results = existingCerts.value
    .filter(cert => !queryString || cert.toLowerCase().includes(queryString.toLowerCase()))
    .map(cert => ({ value: cert }))
  cb(results)
}

const loadClients = async () => {
  loading.value = true
  try {
    if (serverType.value === 'k8s') {
      clients.value = await k8sServerApi.listClients(serverId)
    } else {
      clients.value = await clientApi.list(serverId)
    }
    // 提取已有的证书名称
    existingCerts.value = [...new Set(clients.value.map(c => c.common_name).filter(Boolean))]
  } finally {
    loading.value = false
  }
}

const handleCreate = async () => {
  createLoading.value = true
  try {
    if (serverType.value === 'k8s') {
      const res = await k8sServerApi.createClient({
        k8s_server_id: serverId,
        common_name: createForm.common_name,
        username: createForm.username,
        email: createForm.email,
        static_ip: createForm.static_ip,
        mfa_enabled: createForm.mfa_enabled,
        cert_expire_days: createForm.cert_expire_days
      })
      showPasswordDialog(res.data.password, createForm.username)
      ElMessage.success('创建成功，配置将在 Pod 滚动更新后生效（约 1-2 分钟）')
    } else {
      const res = await clientApi.create(createForm)
      showPasswordDialog(res.data.password, createForm.username)
      ElMessage.success('创建成功')
    }
    showCreateDialog.value = false
    loadClients()
  } finally {
    createLoading.value = false
  }
}

const showPasswordDialog = (password: string, username: string) => {
  ElMessageBox.alert(
    `<p>用户名：<strong>${username}</strong></p>
     <p>密码：<strong style="color: #f56c6c; font-size: 16px;">${password}</strong></p>
     <p style="margin-top: 10px; color: #909399;">请妥善保管密码，此密码仅显示一次！</p>
     <p style="color: #909399;">登录时输入：<code>密码@TOTP码</code></p>`,
    '客户端密码',
    {
      dangerouslyUseHTMLString: true,
      confirmButtonText: '我已保存'
    }
  )
}

const downloadConfig = async (id: number) => {
  try {
    let response
    if (serverType.value === 'k8s') {
      response = await k8sServerApi.downloadClientConfig(id)
    } else {
      response = await clientApi.downloadConfig(id)
    }
    
    // 从响应头获取文件名
    const contentDisposition = response.headers['content-disposition']
    let filename = `client-${id}.ovpn` // 默认文件名
    
    if (contentDisposition) {
      const matches = /filename=(.+)/.exec(contentDisposition)
      if (matches && matches[1]) {
        filename = matches[1]
      }
    }
    
    // response.data 已经是 Blob 对象
    const url = window.URL.createObjectURL(response.data)
    const a = document.createElement('a')
    a.href = url
    a.download = filename
    a.click()
    window.URL.revokeObjectURL(url)
  } catch (error) {
    ElMessage.error('下载失败')
  }
}

const showMFAQR = async (client: Client) => {
  try {
    const response = await clientApi.getMFAQR(client.id)
    const url = window.URL.createObjectURL(response.data)
    mfaQRUrl.value = url
    currentMFAClient.value = client.common_name
    currentMFAClientId.value = client.id
    showMFADialog.value = true
  } catch (error: any) {
    ElMessage.error(error.response?.data?.error || '获取二维码失败')
  }
}

const handleResetMFA = async () => {
  try {
    await clientApi.resetMFA(currentMFAClientId.value)
    ElMessage.success('MFA 已重置，请重新扫描二维码')
    // 重新获取二维码
    const response = await clientApi.getMFAQR(currentMFAClientId.value)
    const url = window.URL.createObjectURL(response.data)
    // 释放旧的 URL
    if (mfaQRUrl.value) {
      window.URL.revokeObjectURL(mfaQRUrl.value)
    }
    mfaQRUrl.value = url
  } catch (error: any) {
    ElMessage.error(error.response?.data?.error || '重置失败')
  }
}

const renewClient = async (id: number) => {
  try {
    await clientApi.renew(id)
    ElMessage.success('续期成功')
    loadClients()
  } catch (error) {
    ElMessage.error('续期失败')
  }
}

const revokeClient = async (id: number) => {
  try {
    await clientApi.revoke(id)
    ElMessage.success('吊销成功')
    loadClients()
  } catch (error) {
    ElMessage.error('吊销失败')
  }
}

const resetPassword = async (client: any) => {
  try {
    await ElMessageBox.confirm(`确定要重置用户 ${client.username} 的密码吗?`, '确认', {
      type: 'warning'
    })
    const res = await clientApi.resetPassword(client.id)
    showPasswordDialog(res.data.password, client.username)
    ElMessage.success('密码已重置')
  } catch (error: any) {
    if (error !== 'cancel') {
      ElMessage.error('重置失败')
    }
  }
}

const deleteClient = async (id: number) => {
  try {
    await ElMessageBox.confirm('确定删除此客户端？删除后无法恢复！', '警告', {
      type: 'warning',
      confirmButtonText: '确定删除',
      cancelButtonText: '取消'
    })
    
    if (serverType.value === 'k8s') {
      await axios.delete(`/api/k8s-servers/clients/${id}`, {
        headers: {
          Authorization: `Bearer ${localStorage.getItem('token')}`
        }
      })
    } else {
      await clientApi.delete(id)
    }
    
    ElMessage.success('删除成功')
    loadClients()
  } catch (error: any) {
    if (error !== 'cancel') {
      ElMessage.error('删除失败')
    }
  }
}

const loadOnlineClients = async () => {
  onlineLoading.value = true
  try {
    const token = localStorage.getItem('token')
    const apiPath = serverType.value === 'k8s' 
      ? `/api/k8s-servers/${serverId}/online-clients`
      : `/api/servers/${serverId}/online-clients`
    const response = await axios.get(apiPath, {
      headers: {
        Authorization: `Bearer ${token}`
      }
    })
    onlineClients.value = response.data.data || []
  } catch (error) {
    ElMessage.error('获取在线客户端失败')
  } finally {
    onlineLoading.value = false
  }
}

const kickClient = async (username: string) => {
  try {
    await ElMessageBox.confirm(`确定要断开用户 ${username} 的连接吗?`, '确认', {
      type: 'warning'
    })
    const token = localStorage.getItem('token')
    const apiPath = serverType.value === 'k8s'
      ? `/api/k8s-servers/${serverId}/kick/${username}`
      : `/api/servers/${serverId}/kick/${username}`
    await axios.post(apiPath, {}, {
      headers: {
        Authorization: `Bearer ${token}`
      }
    })
    ElMessage.success('已断开连接')
    loadOnlineClients()
  } catch (error: any) {
    if (error !== 'cancel') {
      ElMessage.error('操作失败')
    }
  }
}

// 监听标签页切换
watch(activeTab, (newTab) => {
  if (newTab === 'online') {
    loadOnlineClients()
  }
})

const formatDate = (dateStr: string) => {
  const date = new Date(dateStr)
  return date.toLocaleDateString('zh-CN', { year: 'numeric', month: '2-digit', day: '2-digit' })
}

const formatBytes = (bytes: string | number) => {
  const num = typeof bytes === 'string' ? parseInt(bytes) : bytes
  if (num < 1024) return num + ' B'
  if (num < 1024 * 1024) return (num / 1024).toFixed(2) + ' KB'
  if (num < 1024 * 1024 * 1024) return (num / 1024 / 1024).toFixed(2) + ' MB'
  return (num / 1024 / 1024 / 1024).toFixed(2) + ' GB'
}

onMounted(async () => {
  await detectServerType()
  loadClients()
})
</script>

<style scoped>
.clients-container {
  padding: 20px;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}
</style>
