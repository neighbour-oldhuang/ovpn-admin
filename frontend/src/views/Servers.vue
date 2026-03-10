<template>
  <div class="servers-container">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>服务端实例</span>
          <el-button type="primary" @click="showInitDialog = true">
            <el-icon><Plus /></el-icon>
            初始化新实例
          </el-button>
        </div>
      </template>

      <el-table :data="servers" v-loading="loading">
        <el-table-column prop="name" label="名称" />
        <el-table-column prop="host" label="主机">
          <template #default="{ row }">
            {{ row.host || '本地' }}
          </template>
        </el-table-column>
        <el-table-column prop="protocol" label="协议" />
        <el-table-column prop="port" label="端口" />
        <el-table-column prop="network" label="网络" width="150">
          <template #default="{ row }">
            {{ row.network }}/{{ netmaskToCIDR(row.netmask) }}
          </template>
        </el-table-column>
        <el-table-column prop="version" label="版本" width="120">
          <template #default="{ row }">
            {{ row.version || '-' }}
          </template>
        </el-table-column>
        <el-table-column prop="ca_expiry" label="CA 过期时间" width="180">
          <template #default="{ row }">
            <span v-if="row.ca_expiry && row.ca_expiry !== '0001-01-01T00:00:00Z'">
              {{ formatDate(row.ca_expiry) }}
            </span>
            <span v-else style="color: #909399;">未设置</span>
          </template>
        </el-table-column>
        <el-table-column prop="status" label="状态">
          <template #default="{ row }">
            <!-- 初始化中 -->
            <template v-if="row.init_status !== 'done' && row.init_status !== 'error'">
              <el-tag type="warning">
                <el-icon class="is-loading"><Loading /></el-icon>
                初始化中
              </el-tag>
            </template>
            <template v-else-if="row.init_status === 'error'">
              <el-tag type="danger">初始化失败</el-tag>
            </template>
            <template v-else>
              <el-tag :type="getStatusType(row.status)">{{ row.status }}</el-tag>
            </template>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="300">
          <template #default="{ row }">
            <!-- 初始化中：显示进度按钮 -->
            <template v-if="row.init_status !== 'done' && row.init_status !== 'error'">
              <el-button size="small" @click="showLog(row)">查看进度</el-button>
              <el-button type="danger" size="small" @click="deleteServer(row.id)">删除</el-button>
            </template>
            <!-- 初始化失败 -->
            <template v-else-if="row.init_status === 'error'">
              <el-button type="danger" plain size="small" @click="showLog(row)">查看错误</el-button>
              <el-button type="danger" size="small" @click="deleteServer(row.id)">删除</el-button>
            </template>
            <!-- 初始化完成 -->
            <template v-else>
              <el-button
                v-if="row.status === 'stopped'"
                type="success"
                size="small"
                @click="startServer(row.id)"
              >启动</el-button>
              <el-button
                v-else
                type="warning"
                size="small"
                @click="stopServer(row.id)"
              >停止</el-button>
              <el-button 
                type="info" 
                size="small" 
                @click="editConfig(row)"
              >配置</el-button>
              <el-button type="primary" size="small" @click="viewClients(row.id)">客户端</el-button>
              <el-button type="danger" size="small" @click="deleteServer(row.id)">删除</el-button>
            </template>
          </template>
        </el-table-column>
      </el-table>
    </el-card>

    <!-- 初始化对话框 -->
    <el-dialog
      v-model="showInitDialog"
      title="初始化 OpenVPN 服务端"
      width="600px"
    >
      <el-form :model="initForm" label-width="120px">
        <el-form-item label="实例名称">
          <el-input v-model="initForm.name" placeholder="例如: vpn-server-1" />
        </el-form-item>

        <el-form-item label="公网地址">
          <el-input v-model="initForm.public_addr" placeholder="vpn.example.com 或 1.2.3.4">
            <template #append>客户端连接地址</template>
          </el-input>
        </el-form-item>

        <el-divider content-position="left">网络配置</el-divider>

        <el-form-item label="协议">
          <el-select v-model="initForm.protocol">
            <el-option label="UDP" value="udp" />
            <el-option label="TCP" value="tcp" />
          </el-select>
        </el-form-item>

        <el-form-item label="端口">
          <el-input-number v-model="initForm.port" :min="1" :max="65535" />
        </el-form-item>

        <el-form-item label="VPN 网络">
          <el-input v-model="initForm.network" placeholder="10.8.0.0" />
        </el-form-item>

        <el-form-item label="子网掩码">
          <el-input v-model="initForm.netmask" placeholder="255.255.255.0" />
        </el-form-item>

        <el-form-item label="DNS 服务器">
          <el-select v-model="initForm.dns" multiple allow-create filterable>
            <el-option label="223.5.5.5 (阿里)" value="223.5.5.5" />
            <el-option label="119.29.29.29 (腾讯)" value="119.29.29.29" />
            <el-option label="8.8.8.8 (Google)" value="8.8.8.8" />
            <el-option label="8.8.4.4 (Google)" value="8.8.4.4" />
            <el-option label="1.1.1.1 (Cloudflare)" value="1.1.1.1" />
          </el-select>
        </el-form-item>

        <el-divider content-position="left">安全配置</el-divider>

        <el-form-item label="加密算法">
          <el-select v-model="initForm.cipher">
            <el-option label="AES-256-GCM" value="AES-256-GCM" />
            <el-option label="AES-128-GCM" value="AES-128-GCM" />
            <el-option label="CHACHA20-POLY1305" value="CHACHA20-POLY1305" />
          </el-select>
        </el-form-item>

        <el-form-item label="认证算法">
          <el-select v-model="initForm.auth">
            <el-option label="SHA256" value="SHA256" />
            <el-option label="SHA512" value="SHA512" />
          </el-select>
        </el-form-item>

        <el-form-item label="DH 密钥长度">
          <el-select v-model="initForm.dh_key_size">
            <el-option label="2048 位（快速）" :value="2048" />
            <el-option label="4096 位（更安全，较慢）" :value="4096" />
          </el-select>
        </el-form-item>

        <el-form-item label="最低 TLS 版本">
          <el-select v-model="initForm.tls_version_min">
            <el-option label="TLS 1.2" value="1.2" />
            <el-option label="TLS 1.3" value="1.3" />
            <el-option label="不限制" value="" />
          </el-select>
        </el-form-item>

        <el-form-item label="CA 证书有效期">
          <el-input-number v-model="initForm.ca_expire_days" :min="365" :max="36500" />
          <span style="margin-left: 10px; color: #909399; font-size: 12px;">
            天（默认 3650 天 = 10 年）
          </span>
        </el-form-item>

        <el-divider content-position="left">高级选项</el-divider>

        <el-form-item label="推送默认网关">
          <el-switch v-model="initForm.redirect_gateway" />
          <span style="margin-left: 10px; color: #909399; font-size: 12px;">
            客户端所有流量走 VPN
          </span>
        </el-form-item>

        <el-form-item label="客户端间通信">
          <el-switch v-model="initForm.client_to_client" />
          <span style="margin-left: 10px; color: #909399; font-size: 12px;">
            允许客户端互相访问
          </span>
        </el-form-item>

        <el-form-item label="允许证书重复连接">
          <el-switch v-model="initForm.duplicate_cn" />
          <span style="margin-left: 10px; color: #909399; font-size: 12px;">
            同一证书可多次连接
          </span>
        </el-form-item>

        <el-form-item label="IPv6 网络">
          <el-input v-model="initForm.ipv6_network" placeholder="fd00::/64（可选）" />
        </el-form-item>

        <el-form-item label="最大客户端数">
          <el-input-number v-model="initForm.max_clients" :min="1" :max="1000" />
        </el-form-item>
      </el-form>

      <template #footer>
        <el-button @click="showInitDialog = false">取消</el-button>
        <el-button type="primary" @click="handleInit" :loading="initLoading">
          初始化
        </el-button>
      </template>
    </el-dialog>
    <!-- 日志/进度对话框 -->
    <el-dialog v-model="showLogDialog" :title="logDialogTitle" width="600px">
      <pre class="log-content">{{ currentLog }}</pre>
      <template #footer>
        <el-button @click="showLogDialog = false">关闭</el-button>
      </template>
    </el-dialog>

    <!-- 编辑配置对话框 -->
    <el-dialog v-model="showEditDialog" title="编辑服务端配置" width="600px">
      <el-alert type="info" :closable="false" style="margin-bottom: 20px;">
        修改配置后需要重启服务端才能生效
      </el-alert>
      <el-form :model="editForm" label-width="120px">
        <el-form-item label="公网地址">
          <el-input v-model="editForm.public_addr" placeholder="vpn.example.com 或 1.2.3.4" />
        </el-form-item>
        <el-form-item label="协议">
          <el-select v-model="editForm.protocol">
            <el-option label="UDP" value="udp" />
            <el-option label="TCP" value="tcp" />
          </el-select>
        </el-form-item>
        <el-form-item label="端口">
          <el-input-number v-model="editForm.port" :min="1" :max="65535" />
        </el-form-item>
        <el-form-item label="DNS 服务器">
          <el-select v-model="editForm.dns" multiple allow-create filterable>
            <el-option label="223.5.5.5 (阿里)" value="223.5.5.5" />
            <el-option label="119.29.29.29 (腾讯)" value="119.29.29.29" />
            <el-option label="8.8.8.8 (Google)" value="8.8.8.8" />
            <el-option label="8.8.4.4 (Google)" value="8.8.4.4" />
            <el-option label="1.1.1.1 (Cloudflare)" value="1.1.1.1" />
          </el-select>
        </el-form-item>
        <el-form-item label="加密算法">
          <el-select v-model="editForm.cipher">
            <el-option label="AES-256-GCM" value="AES-256-GCM" />
            <el-option label="AES-128-GCM" value="AES-128-GCM" />
            <el-option label="CHACHA20-POLY1305" value="CHACHA20-POLY1305" />
          </el-select>
        </el-form-item>
        <el-form-item label="认证算法">
          <el-select v-model="editForm.auth">
            <el-option label="SHA256" value="SHA256" />
            <el-option label="SHA512" value="SHA512" />
          </el-select>
        </el-form-item>
        <el-form-item label="最低 TLS 版本">
          <el-select v-model="editForm.tls_version_min">
            <el-option label="TLS 1.2" value="1.2" />
            <el-option label="TLS 1.3" value="1.3" />
            <el-option label="不限制" value="" />
          </el-select>
        </el-form-item>
        <el-form-item label="推送默认网关">
          <el-switch v-model="editForm.redirect_gateway" />
        </el-form-item>
        <el-form-item label="客户端间通信">
          <el-switch v-model="editForm.client_to_client" />
        </el-form-item>
        <el-form-item label="允许证书重复连接">
          <el-switch v-model="editForm.duplicate_cn" />
        </el-form-item>
        <el-form-item label="IPv6 网络">
          <el-input v-model="editForm.ipv6_network" placeholder="fd00::/64（可选）" />
        </el-form-item>
        <el-form-item label="最大客户端数">
          <el-input-number v-model="editForm.max_clients" :min="1" :max="1000" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showEditDialog = false">取消</el-button>
        <el-button type="primary" @click="handleUpdateConfig" :loading="editLoading">
          保存
        </el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted, onUnmounted } from 'vue'
import { useRouter } from 'vue-router'
import { serverApi } from '@/api/server'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Plus, Loading } from '@element-plus/icons-vue'
import type { ServerInstance, InitServerRequest } from '@/types'

const router = useRouter()
const loading = ref(false)
const initLoading = ref(false)
const editLoading = ref(false)
const showInitDialog = ref(false)
const showLogDialog = ref(false)
const showEditDialog = ref(false)
const logDialogTitle = ref('')
const currentEditId = ref<number | null>(null)
const currentLog = ref('')
const servers = ref<ServerInstance[]>([])
let pollTimer: ReturnType<typeof setInterval> | null = null

const initForm = reactive<InitServerRequest>({
  name: '',
  base_dir: '/etc/openvpn',
  easy_rsa_path: '/usr/share/easy-rsa',
  public_addr: '',
  port: 1194,
  protocol: 'udp',
  network: '10.8.0.0',
  netmask: '255.255.255.0',
  dns: ['223.5.5.5', '119.29.29.29'],
  routes: [],
  cipher: 'AES-256-GCM',
  auth: 'SHA256',
  mgmt_port: 7505,
  max_clients: 100,
  dh_key_size: 2048,
  tls_version_min: '1.2',
  redirect_gateway: false,
  client_to_client: false,
  duplicate_cn: false,
  ipv6_network: '',
  ca_expire_days: 3650
})

const editForm = reactive({
  public_addr: '',
  protocol: 'udp' as 'udp' | 'tcp',
  port: 1194,
  dns: ['223.5.5.5', '119.29.29.29'],
  routes: [] as string[],
  cipher: 'AES-256-GCM',
  auth: 'SHA256',
  compression: '',
  max_clients: 100,
  tls_version_min: '1.2',
  redirect_gateway: false,
  client_to_client: false,
  duplicate_cn: false,
  ipv6_network: ''
})

const loadServers = async () => {
  loading.value = true
  try {
    servers.value = await serverApi.list()
  } finally {
    loading.value = false
  }
}

// 轮询：有初始化中的实例时每 2 秒刷新
const startPolling = () => {
  if (pollTimer) return
  pollTimer = setInterval(async () => {
    const hasPending = servers.value.some(
      s => s.init_status === 'pending' || s.init_status === 'running'
    )
    if (!hasPending) {
      stopPolling()
      return
    }
    servers.value = await serverApi.list()
    // 同步更新日志对话框内容
    if (showLogDialog.value && currentLogId.value) {
      const s = servers.value.find(s => s.id === currentLogId.value)
      if (s) currentLog.value = s.init_log
    }
  }, 2000)
}

const stopPolling = () => {
  if (pollTimer) {
    clearInterval(pollTimer)
    pollTimer = null
  }
}

const currentLogId = ref<number | null>(null)

const showLog = (row: ServerInstance) => {
  currentLogId.value = row.id
  logDialogTitle.value = row.init_status === 'error' ? `初始化错误 - ${row.name}` : `初始化进度 - ${row.name}`
  currentLog.value = row.init_log
  showLogDialog.value = true
}

const handleInit = async () => {
  initLoading.value = true
  try {
    const instance = await serverApi.init(initForm)
    ElMessage.success('已提交初始化任务')
    showInitDialog.value = false
    servers.value.unshift(instance)
    startPolling()
  } catch (error) {
    ElMessage.error('提交失败')
  } finally {
    initLoading.value = false
  }
}

const editConfig = (row: ServerInstance) => {
  currentEditId.value = row.id
  editForm.public_addr = row.public_addr || ''
  editForm.protocol = row.protocol as 'udp' | 'tcp'
  editForm.port = row.port
  editForm.dns = row.dns ? JSON.parse(row.dns) : ['223.5.5.5', '119.29.29.29']
  editForm.routes = row.routes ? JSON.parse(row.routes) : []
  editForm.cipher = row.cipher || 'AES-256-GCM'
  editForm.auth = row.auth || 'SHA256'
  editForm.compression = row.compression || ''
  editForm.max_clients = row.max_clients || 100
  editForm.tls_version_min = row.tls_version_min || '1.2'
  editForm.redirect_gateway = row.redirect_gateway || false
  editForm.client_to_client = row.client_to_client || false
  editForm.duplicate_cn = row.duplicate_cn || false
  editForm.ipv6_network = row.ipv6_network || ''
  showEditDialog.value = true
}

const handleUpdateConfig = async () => {
  if (!currentEditId.value) return
  editLoading.value = true
  try {
    await serverApi.updateConfig(currentEditId.value, editForm)
    ElMessage.success('配置已更新')
    showEditDialog.value = false
    loadServers()
  } catch (error: any) {
    ElMessage.error(error.response?.data?.error || '更新失败')
  } finally {
    editLoading.value = false
  }
}

const startServer = async (id: number) => {
  try {
    await serverApi.start(id)
    ElMessage.success('启动成功')
    loadServers()
  } catch (error) {
    ElMessage.error('启动失败')
  }
}

const stopServer = async (id: number) => {
  try {
    await serverApi.stop(id)
    ElMessage.success('停止成功')
    loadServers()
  } catch (error) {
    ElMessage.error('停止失败')
  }
}

const deleteServer = async (id: number) => {
  try {
    await ElMessageBox.confirm('确定要删除此服务端实例吗?', '警告', { type: 'warning' })
    await serverApi.delete(id)
    ElMessage.success('删除成功')
    loadServers()
  } catch {}
}

const viewClients = (id: number) => {
  router.push(`/servers/${id}/clients`)
}

const getStatusType = (status: string) => {
  const map: Record<string, any> = { running: 'success', stopped: 'info', error: 'danger' }
  return map[status] || 'info'
}

const formatDate = (dateStr: string) => {
  const date = new Date(dateStr)
  return date.toLocaleDateString('zh-CN', { year: 'numeric', month: '2-digit', day: '2-digit' })
}

const netmaskToCIDR = (netmask: string) => {
  if (!netmask) return '24'
  const parts = netmask.split('.')
  let bits = 0
  for (const part of parts) {
    const num = parseInt(part)
    bits += num.toString(2).split('1').length - 1
  }
  return bits
}

onMounted(async () => {
  await loadServers()
  // 如果有未完成的初始化，自动开始轮询
  if (servers.value.some(s => s.init_status === 'pending' || s.init_status === 'running')) {
    startPolling()
  }
})

onUnmounted(() => stopPolling())
</script>

<style scoped>
.servers-container {
  padding: 20px;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.log-content {
  background: #1e1e1e;
  color: #d4d4d4;
  padding: 16px;
  border-radius: 4px;
  font-size: 13px;
  line-height: 1.6;
  max-height: 400px;
  overflow-y: auto;
  white-space: pre-wrap;
  word-break: break-all;
}
</style>
