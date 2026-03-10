<template>
  <div class="k8s-server-detail">
    <el-page-header @back="$router.back()" :title="`服务: ${serverName}`" />
    
    <el-tabs v-model="activeTab" style="margin-top: 20px;">
      <!-- 客户端管理 -->
      <el-tab-pane label="客户端" name="clients">
        <el-button type="primary" @click="$router.push(`/clients?server_type=k8s&server_id=${serverId}`)" style="margin-bottom: 15px;">
          打开客户端管理
        </el-button>
        <div style="color: #909399;">
          点击按钮在新页面管理客户端
        </div>
      </el-tab-pane>
      
      <!-- Service 管理 -->
      <el-tab-pane label="Service" name="services">
        <el-button type="primary" @click="showCreateServiceDialog = true" style="margin-bottom: 15px;">
          创建 Service
        </el-button>
        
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
        
        <el-form-item label="Selector">
          <div v-for="(item, index) in serviceForm.selectorList" :key="index" style="margin-bottom: 10px;">
            <el-input v-model="item.key" placeholder="key" style="width: 40%;" />
            <span style="margin: 0 10px;">=</span>
            <el-input v-model="item.value" placeholder="value" style="width: 40%;" />
            <el-button type="danger" size="small" @click="serviceForm.selectorList.splice(index, 1)" style="margin-left: 10px;">删除</el-button>
          </div>
          <el-button size="small" @click="serviceForm.selectorList.push({ key: '', value: '' })">添加</el-button>
          <div style="margin-top: 10px; color: #909399; font-size: 12px;">
            默认: app=openvpn, instance={{ serverName }}
          </div>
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
import { ref, reactive, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { k8sServerApi } from '@/api/k8s-server'
import { ElMessage, ElMessageBox } from 'element-plus'

const route = useRoute()
const serverId = Number(route.params.id)
const serverName = ref('')

const activeTab = ref('clients')
const services = ref<any[]>([])
const servicesLoading = ref(false)
const showCreateServiceDialog = ref(false)
const createServiceLoading = ref(false)

const serviceForm = reactive({
  name: '',
  type: 'LoadBalancer',
  port: 1194,
  selectorList: [
    { key: 'app', value: 'openvpn' },
    { key: 'instance', value: '' }
  ],
  annotations: ''
})

const loadServices = async () => {
  servicesLoading.value = true
  try {
    services.value = await k8sServerApi.listServices(serverId)
  } finally {
    servicesLoading.value = false
  }
}

const handleCreateService = async () => {
  // 转换 selector
  const selector: Record<string, string> = {}
  serviceForm.selectorList.forEach(item => {
    if (item.key && item.value) {
      selector[item.key] = item.value
    }
  })
  
  createServiceLoading.value = true
  try {
    await k8sServerApi.createService(serverId, {
      name: serviceForm.name,
      type: serviceForm.type,
      port: serviceForm.port,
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
  try {
    await ElMessageBox.confirm('确定删除此 Service？', '警告', { type: 'warning' })
    await k8sServerApi.deleteService(serverId, name)
    ElMessage.success('删除成功')
    loadServices()
  } catch (error: any) {
    if (error !== 'cancel') {
      ElMessage.error('删除失败')
    }
  }
}

onMounted(async () => {
  try {
    const server = await k8sServerApi.get(serverId)
    serverName.value = server.name
    serviceForm.selectorList[1].value = server.name
  } catch (error) {
    ElMessage.error('加载服务信息失败')
  }
  
  loadServices()
})
</script>

<style scoped>
.k8s-server-detail {
  padding: 20px;
}
</style>
