<template>
  <div class="servers-k8s-container">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>K8s 服务管理</span>
          <el-button type="primary" @click="showInitDialog = true" :icon="Plus">
            创建服务
          </el-button>
        </div>
      </template>

      <el-tabs v-model="activeTab">
        <el-tab-pane label="服务列表" name="servers">
          <el-table :data="servers" v-loading="loading">
            <el-table-column prop="name" label="名称" />
            <el-table-column prop="namespace" label="Namespace" />
            <el-table-column prop="public_addr" label="公网地址" width="150" />
            <el-table-column prop="network" label="子网" />
            <el-table-column prop="service_port" label="服务端口" />
            <el-table-column prop="replicas" label="副本数" />
            <el-table-column prop="init_status" label="初始化状态">
              <template #default="{ row }">
                <el-tag :type="getStatusType(row.init_status)">
                  {{ getStatusText(row.init_status) }}
                </el-tag>
              </template>
            </el-table-column>
            <el-table-column label="操作" width="520">
              <template #default="{ row }">
                <el-button 
                  v-if="row.init_status === 'done' && row.status === 'stopped'" 
                  size="small" 
                  type="success" 
                  @click="handleStart(row)"
                >启动</el-button>
                <el-button size="small" @click="showLog(row)">日志</el-button>
                <el-button size="small" @click="showScaleDialog(row)" :disabled="row.client_to_client">扩缩容</el-button>
                <el-button size="small" @click="viewStatus(row)">状态</el-button>
                <el-button size="small" type="warning" @click="editConfig(row)">编辑配置</el-button>
                <el-button size="small" type="primary" @click="manageClients(row)">客户端</el-button>
                <el-button size="small" type="danger" @click="handleDelete(row)">删除</el-button>
              </template>
            </el-table-column>
          </el-table>
        </el-tab-pane>

        <el-tab-pane label="Service 管理" name="services">
          <div style="margin-bottom: 15px;">
            <el-select v-model="selectedServerId" placeholder="选择服务" style="width: 300px; margin-right: 10px;">
              <el-option 
                v-for="server in servers" 
                :key="server.id" 
                :label="`${server.name} (${server.namespace})`" 
                :value="server.id"
              />
            </el-select>
            <el-button type="primary" @click="showCreateServiceDialog = true" :disabled="!selectedServerId">
              创建 Service
            </el-button>
            <el-button @click="loadServices" :disabled="!selectedServerId">刷新</el-button>
          </div>

          <el-table :data="services" v-loading="servicesLoading">
            <el-table-column prop="name" label="名称" />
            <el-table-column prop="type" label="类型" />
            <el-table-column prop="cluster_ip" label="Cluster IP" />
            <el-table-column prop="external_ip" label="External IP" />
            <el-table-column prop="port" label="端口" />
            <el-table-column prop="node_port" label="NodePort" />
            <el-table-column label="Selector">
              <template #default="{ row }">
                <el-tag v-for="(value, key) in row.selector" :key="key" size="small" style="margin: 2px;">
                  {{ key }}={{ value }}
                </el-tag>
              </template>
            </el-table-column>
            <el-table-column label="操作" width="100">
              <template #default="{ row }">
                <el-button type="danger" size="small" @click="deleteService(row.name)">删除</el-button>
              </template>
            </el-table-column>
          </el-table>
        </el-tab-pane>
      </el-tabs>
    </el-card>

    <!-- 创建对话框 -->
    <el-dialog v-model="showInitDialog" title="创建 K8s OpenVPN 服务" width="600px">
      <el-form :model="initForm" label-width="120px">
        <el-form-item label="服务名称">
          <el-input v-model="initForm.name" placeholder="例如: vpn-prod" />
        </el-form-item>
        
        <el-form-item label="Namespace">
          <el-input v-model="initForm.namespace" placeholder="必须唯一" />
        </el-form-item>

        <el-form-item label="公网地址">
          <el-input v-model="initForm.public_addr" placeholder="客户端连接地址，如: vpn.example.com" />
        </el-form-item>

        <el-form-item label="协议">
          <el-select v-model="initForm.protocol">
            <el-option label="UDP" value="udp" />
            <el-option label="TCP" value="tcp" />
          </el-select>
        </el-form-item>

        <el-form-item label="服务端口">
          <el-input-number v-model="initForm.service_port" :min="1" :max="65535" />
        </el-form-item>

        <el-form-item label="VPN 子网">
          <el-input v-model="initForm.network" placeholder="例如: 10.8.0.0" />
        </el-form-item>

        <el-form-item label="子网掩码">
          <el-input v-model="initForm.netmask" placeholder="例如: 255.255.255.0" />
        </el-form-item>

        <el-form-item label="副本数">
          <el-input-number v-model="initForm.replicas" :min="1" :max="10" :disabled="initForm.client_to_client" />
          <div v-if="initForm.client_to_client" style="margin-top: 5px; color: #E6A23C; font-size: 12px;">
            ⚠️ 启用客户端互通时，副本数锁定为 1
          </div>
        </el-form-item>

        <el-form-item label="DNS 服务器">
          <el-select v-model="initForm.dns" multiple allow-create filterable>
            <el-option label="223.5.5.5 (阿里)" value="223.5.5.5" />
            <el-option label="119.29.29.29 (腾讯)" value="119.29.29.29" />
            <el-option label="8.8.8.8 (Google)" value="8.8.8.8" />
            <el-option label="8.8.4.4 (Google)" value="8.8.4.4" />
          </el-select>
        </el-form-item>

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

        <el-form-item label="压缩">
          <el-select v-model="initForm.compression">
            <el-option label="不压缩" value="" />
            <el-option label="lz4-v2" value="lz4-v2" />
          </el-select>
        </el-form-item>

        <el-form-item label="最大客户端数">
          <el-input-number v-model="initForm.max_clients" :min="1" :max="1000" />
        </el-form-item>

        <el-form-item label="TLS 最低版本">
          <el-select v-model="initForm.tls_version_min">
            <el-option label="1.2" value="1.2" />
            <el-option label="1.3" value="1.3" />
          </el-select>
        </el-form-item>

        <el-form-item label="推送默认网关">
          <el-switch v-model="initForm.redirect_gateway" />
        </el-form-item>

        <el-form-item label="客户端互通">
          <el-switch v-model="initForm.client_to_client" />
        </el-form-item>

        <el-form-item label="允许证书重复">
          <el-switch v-model="initForm.duplicate_cn" />
          <div style="margin-top: 5px; color: #E6A23C; font-size: 12px;">
            ⚠️ 启用，username区分用户
          </div>
        </el-form-item>

        <el-form-item label="CA 有效期(天)">
          <el-input-number v-model="initForm.ca_expire_days" :min="365" :max="36500" />
        </el-form-item>

        <el-form-item label="资源限制">
          <el-input 
            v-model="initForm.resources" 
            type="textarea" 
            :rows="4" 
            placeholder='{"requests":{"cpu":"100m","memory":"200Mi"},"limits":{"cpu":"1","memory":"1Gi"}}'
          />
          <div style="margin-top: 5px; color: #909399; font-size: 12px;">
            JSON 格式，默认请求 100m CPU + 200Mi 内存，限制 1核1GB
          </div>
        </el-form-item>
      </el-form>

      <template #footer>
        <el-button @click="showInitDialog = false">取消</el-button>
        <el-button type="primary" @click="handleInit" :loading="initLoading">
          创建
        </el-button>
      </template>
    </el-dialog>

    <!-- 日志对话框 -->
    <el-dialog v-model="showLogDialog" :title="logDialogTitle" width="700px">
      <pre class="log-content">{{ currentLog }}</pre>
    </el-dialog>

    <!-- 编辑配置对话框 -->
    <el-dialog v-model="showConfigDialog" title="编辑服务端配置" width="800px">
      <el-input 
        v-model="configContent" 
        type="textarea" 
        :rows="20" 
        placeholder="OpenVPN 配置文件内容"
        style="font-family: monospace;"
      />
      <template #footer>
        <el-button @click="showConfigDialog = false">取消</el-button>
        <el-button type="primary" @click="saveConfig" :loading="configSaving">保存并重启</el-button>
      </template>
    </el-dialog>

    <!-- 扩缩容对话框 -->
    <el-dialog v-model="showScaleDialogVisible" title="扩缩容" width="400px">
      <el-form label-width="100px">
        <el-form-item label="副本数">
          <el-input-number v-model="scaleReplicas" :min="1" :max="10" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showScaleDialogVisible = false">取消</el-button>
        <el-button type="primary" @click="handleScale">确定</el-button>
      </template>
    </el-dialog>

    <!-- 创建 Service 对话框 -->
    <el-dialog v-model="showCreateServiceDialog" title="创建 Service" width="600px">
      <el-form :model="serviceForm" label-width="120px">
        <el-form-item label="名称">
          <el-input v-model="serviceForm.name" placeholder="例如: ovpn-s1" />
        </el-form-item>
        
        <el-form-item label="类型">
          <el-select v-model="serviceForm.type">
            <el-option label="LoadBalancer" value="LoadBalancer" />
            <el-option label="NodePort" value="NodePort" />
          </el-select>
        </el-form-item>
        
        <el-form-item label="端口">
          <el-input-number v-model="serviceForm.port" :min="1" :max="65535" />
        </el-form-item>
        
        <el-form-item label="NodePort" v-if="serviceForm.type === 'NodePort'">
          <el-input-number v-model="serviceForm.nodePort" :min="0" :max="65535" placeholder="0 表示自动分配" />
          <div style="margin-top: 5px; color: #909399; font-size: 12px;">
            留空或填 0 表示自动分配，范围: 30000-32767
          </div>
        </el-form-item>
        
        <el-form-item label="Selector">
          <div v-for="(item, index) in serviceForm.selectorList" :key="index" style="margin-bottom: 10px;">
            <el-input v-model="item.key" placeholder="key" style="width: 40%;" />
            <span style="margin: 0 10px;">=</span>
            <el-input v-model="item.value" placeholder="value" style="width: 40%;" />
            <el-button type="danger" size="small" @click="serviceForm.selectorList.splice(index, 1)" style="margin-left: 10px;">删除</el-button>
          </div>
          <el-button size="small" @click="serviceForm.selectorList.push({ key: '', value: '' })">添加</el-button>
        </el-form-item>
        
        <el-form-item label="Annotations">
          <el-input 
            v-model="serviceForm.annotations" 
            type="textarea" 
            :rows="4" 
            placeholder='{"key": "value"}'
          />
          <div style="margin-top: 5px; color: #909399; font-size: 12px;">
            JSON 格式，例如: {"metallb.universe.tf/loadBalancerIPs": "192.168.1.100"}
          </div>
        </el-form-item>
      </el-form>
      
      <template #footer>
        <el-button @click="showCreateServiceDialog = false">取消</el-button>
        <el-button type="primary" @click="handleCreateService" :loading="createServiceLoading">创建</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted, onUnmounted, watch } from 'vue'
import { k8sServerApi } from '@/api/k8s-server'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Plus } from '@element-plus/icons-vue'

const loading = ref(false)
const initLoading = ref(false)
const showInitDialog = ref(false)
const showLogDialog = ref(false)
const showScaleDialogVisible = ref(false)
const showConfigDialog = ref(false)
const configContent = ref('')
const configSaving = ref(false)
const currentEditingServer = ref<any>(null)
const showCreateServiceDialog = ref(false)
const createServiceLoading = ref(false)
const logDialogTitle = ref('')
const currentLog = ref('')
const servers = ref<any[]>([])
const scaleReplicas = ref(1)
const currentScaleId = ref<number | null>(null)
const activeTab = ref('servers')
const selectedServerId = ref<number | null>(null)
const services = ref<any[]>([])
const servicesLoading = ref(false)

const serviceForm = reactive({
  name: '',
  type: 'LoadBalancer',
  port: 1194,
  nodePort: 0,
  selectorList: [
    { key: 'app', value: 'openvpn' },
    { key: 'instance', value: '' }
  ],
  annotations: ''
})

const initForm = reactive({
  name: '',
  namespace: '',
  public_addr: '',
  network: '10.8.0.0',
  netmask: '255.255.255.0',
  protocol: 'udp',
  service_port: 1194,
  replicas: 1,
  dns: ['223.5.5.5', '119.29.29.29'],
  routes: [],
  cipher: 'AES-256-GCM',
  auth: 'SHA256',
  compression: '',
  max_clients: 100,
  tls_version_min: '1.2',
  redirect_gateway: false,
  client_to_client: false,
  duplicate_cn: true,
  resources: '{"requests":{"cpu":"100m","memory":"200Mi"},"limits":{"cpu":"1","memory":"1Gi"}}',
  service_annotations: {},
  service_labels: {},
  ca_expire_days: 3650
})

// 监听客户端互通选项，自动调整副本数
watch(() => initForm.client_to_client, (newVal) => {
  if (newVal) {
    initForm.replicas = 1
  }
})

const loadServers = async () => {
  loading.value = true
  try {
    servers.value = await k8sServerApi.list()
  } finally {
    loading.value = false
  }
}

const handleInit = async () => {
  initLoading.value = true
  try {
    await k8sServerApi.init(initForm)
    ElMessage.success('创建成功')
    showInitDialog.value = false
    loadServers()
  } catch (error) {
    ElMessage.error('创建失败')
  } finally {
    initLoading.value = false
  }
}

const showLog = async (row: any) => {
  logDialogTitle.value = `初始化日志 - ${row.name}`
  currentLog.value = row.init_log
  showLogDialog.value = true
  
  // 如果正在初始化，启动日志轮询
  if (row.init_status === 'running') {
    const logPolling = setInterval(async () => {
      try {
        const server = await k8sServerApi.get(row.id)
        currentLog.value = server.init_log
        
        // 如果初始化完成，停止轮询
        if (server.init_status !== 'running') {
          clearInterval(logPolling)
        }
      } catch (error) {
        clearInterval(logPolling)
      }
    }, 2000)
    
    // 关闭对话框时停止轮询
    const stopLogPolling = () => {
      clearInterval(logPolling)
    }
    
    // 监听对话框关闭
    const unwatchDialog = watch(() => showLogDialog.value, (newVal) => {
      if (!newVal) {
        stopLogPolling()
        unwatchDialog()
      }
    })
  }
}

const showScaleDialog = (row: any) => {
  currentScaleId.value = row.id
  scaleReplicas.value = row.replicas
  showScaleDialogVisible.value = true
}

const handleScale = async () => {
  if (!currentScaleId.value) return
  
  try {
    await k8sServerApi.scale(currentScaleId.value, scaleReplicas.value)
    ElMessage.success('扩缩容成功')
    showScaleDialogVisible.value = false
    loadServers()
  } catch (error) {
    ElMessage.error('扩缩容失败')
  }
}

const handleStart = async (row: any) => {
  try {
    await k8sServerApi.start(row.id)
    ElMessage.success('启动成功')
    loadServers()
  } catch (error) {
    ElMessage.error('启动失败')
  }
}

const editConfig = async (row: any) => {
  currentEditingServer.value = row
  try {
    const token = localStorage.getItem('token')
    const response = await fetch(`/api/k8s-servers/${row.id}/config`, {
      headers: { Authorization: `Bearer ${token}` }
    })
    const data = await response.json()
    configContent.value = data.config
    showConfigDialog.value = true
  } catch (error) {
    ElMessage.error('获取配置失败')
  }
}

const saveConfig = async () => {
  if (!currentEditingServer.value) return
  
  try {
    await ElMessageBox.confirm('保存配置后将自动重启服务，确认继续？', '确认', {
      type: 'warning'
    })
    
    configSaving.value = true
    const token = localStorage.getItem('token')
    const response = await fetch(`/api/k8s-servers/${currentEditingServer.value.id}/config`, {
      method: 'PUT',
      headers: {
        'Content-Type': 'application/json',
        Authorization: `Bearer ${token}`
      },
      body: JSON.stringify({ raw_config: configContent.value })
    })
    
    if (response.ok) {
      ElMessage.success('配置已更新，服务正在重启')
      showConfigDialog.value = false
      await loadServers()
    } else {
      ElMessage.error('更新配置失败')
    }
  } catch (error: any) {
    if (error !== 'cancel') {
      ElMessage.error('更新配置失败')
    }
  } finally {
    configSaving.value = false
  }
}

const manageClients = (row: any) => {
  // 跳转到客户端管理页面，并传递服务器 ID
  window.location.href = `/clients?server_id=${row.id}&server_type=k8s`
}

// Service 管理方法
const loadServices = async () => {
  if (!selectedServerId.value) return
  
  servicesLoading.value = true
  try {
    services.value = await k8sServerApi.listServices(selectedServerId.value)
  } finally {
    servicesLoading.value = false
  }
}

const handleCreateService = async () => {
  if (!selectedServerId.value) return
  
  const selector: Record<string, string> = {}
  serviceForm.selectorList.forEach(item => {
    if (item.key && item.value) {
      selector[item.key] = item.value
    }
  })
  
  createServiceLoading.value = true
  try {
    await k8sServerApi.createService(selectedServerId.value, {
      name: serviceForm.name,
      type: serviceForm.type,
      port: serviceForm.port,
      node_port: serviceForm.nodePort || undefined,
      selector,
      annotations: serviceForm.annotations
    })
    ElMessage.success('创建成功')
    showCreateServiceDialog.value = false
    loadServices()
  } catch (error: any) {
    ElMessage.error(error.response?.data?.error || '创建失败')
  } finally {
    createServiceLoading.value = false
  }
}

const deleteService = async (name: string) => {
  if (!selectedServerId.value) return
  
  try {
    await ElMessageBox.confirm('确定删除此 Service？', '警告', { type: 'warning' })
    await k8sServerApi.deleteService(selectedServerId.value, name)
    ElMessage.success('删除成功')
    loadServices()
  } catch (error: any) {
    if (error !== 'cancel') {
      ElMessage.error('删除失败')
    }
  }
}

// 监听选中的服务变化
watch(selectedServerId, (newVal) => {
  if (newVal) {
    const server = servers.value.find(s => s.id === newVal)
    if (server) {
      serviceForm.selectorList[1].value = server.name
      serviceForm.port = server.service_port || 1194
      serviceForm.name = `ovpn-${server.name}`
    }
    loadServices()
  }
})

const viewStatus = async (row: any) => {
  try {
    const status = await k8sServerApi.getStatus(row.id)
    
    // 格式化状态信息
    let content = '<div style="text-align: left;">'
    
    // Pod 状态
    content += '<h3>Pod 状态</h3>'
    if (status.pods && status.pods.length > 0) {
      content += '<table style="width: 100%; border-collapse: collapse;">'
      content += '<tr style="background: #f5f7fa;"><th style="padding: 8px; border: 1px solid #ddd;">Pod 名称</th><th style="padding: 8px; border: 1px solid #ddd;">状态</th><th style="padding: 8px; border: 1px solid #ddd;">在线客户端</th></tr>'
      status.pods.forEach((pod: any) => {
        const statusColor = pod.status === 'Running' ? '#67c23a' : '#f56c6c'
        content += `<tr><td style="padding: 8px; border: 1px solid #ddd;">${pod.name}</td><td style="padding: 8px; border: 1px solid #ddd; color: ${statusColor};">${pod.status}</td><td style="padding: 8px; border: 1px solid #ddd;">${pod.online_clients || 0}</td></tr>`
      })
      content += '</table>'
    } else {
      content += '<p style="color: #909399;">暂无 Pod</p>'
    }
    
    // 总客户端数
    content += `<h3 style="margin-top: 20px;">总在线客户端数: <span style="color: #409eff;">${status.total_clients || 0}</span></h3>`
    
    // 更新时间
    if (status.updated_at) {
      content += `<p style="color: #909399; margin-top: 10px;">更新时间: ${new Date(status.updated_at).toLocaleString()}</p>`
    }
    
    content += '</div>'
    
    ElMessageBox.alert(content, '服务状态', {
      confirmButtonText: '确定',
      dangerouslyUseHTMLString: true
    })
  } catch (error) {
    ElMessage.error('获取状态失败')
  }
}

const handleDelete = async (row: any) => {
  try {
    await ElMessageBox.confirm('确定删除此服务？', '警告', {
      type: 'warning'
    })
    
    await k8sServerApi.delete(row.id)
    ElMessage.success('删除成功')
    loadServers()
  } catch (error) {
    if (error !== 'cancel') {
      ElMessage.error('删除失败')
    }
  }
}

const getStatusType = (status: string) => {
  const map: Record<string, any> = {
    pending: 'info',
    running: 'warning',
    done: 'success',
    error: 'danger'
  }
  return map[status] || 'info'
}

const getStatusText = (status: string) => {
  const map: Record<string, string> = {
    pending: '等待中',
    running: '初始化中',
    done: '完成',
    error: '错误'
  }
  return map[status] || status
}

// 轮询定时器
let pollingTimer: number | null = null

const startPolling = () => {
  if (pollingTimer) return
  pollingTimer = window.setInterval(() => {
    loadServers()
  }, 3000) // 每3秒刷新一次
}

const stopPolling = () => {
  if (pollingTimer) {
    clearInterval(pollingTimer)
    pollingTimer = null
  }
}

onMounted(() => {
  loadServers()
  startPolling()
})

onUnmounted(() => {
  stopPolling()
})
</script>

<style scoped>
.servers-k8s-container {
  padding: 20px;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.log-content {
  background: #f5f5f5;
  padding: 15px;
  border-radius: 4px;
  max-height: 400px;
  overflow-y: auto;
  font-family: monospace;
  font-size: 12px;
  line-height: 1.5;
  white-space: pre-wrap;
}
</style>
