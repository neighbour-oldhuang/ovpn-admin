<template>
  <div class="settings-container">
    <el-card>
      <template #header>
        <span>系统设置</span>
      </template>
      <el-tabs>
        <el-tab-pane label="个人资料">
          <el-form label-width="120px">
            <el-form-item label="用户名">
              <el-input :value="authStore.user?.username" disabled />
            </el-form-item>
            <el-form-item label="角色">
              <el-input :value="authStore.user?.role" disabled />
            </el-form-item>
          </el-form>
        </el-tab-pane>
        
        <el-tab-pane label="邮件配置">
          <el-form :model="emailForm" label-width="120px" style="max-width: 600px">
            <el-form-item label="SMTP 主机">
              <el-input v-model="emailForm.smtp_host" placeholder="smtp.example.com" />
            </el-form-item>
            <el-form-item label="SMTP 端口">
              <el-input-number v-model="emailForm.smtp_port" :min="1" :max="65535" />
            </el-form-item>
            <el-form-item label="用户名">
              <el-input v-model="emailForm.username" />
            </el-form-item>
            <el-form-item label="密码">
              <el-input v-model="emailForm.password" type="password" show-password placeholder="留空则不修改" />
            </el-form-item>
            <el-form-item label="发件人邮箱">
              <el-input v-model="emailForm.from_email" placeholder="noreply@example.com" />
            </el-form-item>
            <el-form-item label="发件人名称">
              <el-input v-model="emailForm.from_name" placeholder="OpenVPN Admin" />
            </el-form-item>
            <el-form-item label="启用 TLS">
              <el-switch v-model="emailForm.use_tls" />
            </el-form-item>
            <el-form-item>
              <el-button type="primary" @click="saveEmailConfig" :loading="saving">保存配置</el-button>
              <el-button @click="testEmail">测试邮件</el-button>
            </el-form-item>
          </el-form>
        </el-tab-pane>
        
        <el-tab-pane label="MFA 设置">
          <el-button type="primary" @click="enableMFA">启用 MFA</el-button>
        </el-tab-pane>
      </el-tabs>
    </el-card>
    
    <el-dialog v-model="showTestDialog" title="测试邮件" width="400px">
      <el-form>
        <el-form-item label="收件人邮箱">
          <el-input v-model="testEmailAddr" placeholder="test@example.com" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showTestDialog = false">取消</el-button>
        <el-button type="primary" @click="sendTestEmail" :loading="testing">发送</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useAuthStore } from '@/stores/auth'
import { settingsApi } from '@/api/settings'
import { ElMessage } from 'element-plus'
import type { EmailConfig } from '@/types'

const authStore = useAuthStore()

const emailForm = ref<EmailConfig>({
  smtp_host: '',
  smtp_port: 587,
  username: '',
  password: '',
  from_email: '',
  from_name: 'OpenVPN Admin',
  use_tls: true
})

const saving = ref(false)
const testing = ref(false)
const showTestDialog = ref(false)
const testEmailAddr = ref('')

const loadEmailConfig = async () => {
  try {
    const res = await settingsApi.getEmailConfig()
    if (res.data.data) {
      emailForm.value = { ...res.data.data, password: '' }
    }
  } catch (error) {
    console.error('加载邮件配置失败', error)
  }
}

const saveEmailConfig = async () => {
  saving.value = true
  try {
    await settingsApi.saveEmailConfig(emailForm.value)
    ElMessage.success('保存成功')
  } catch (error: any) {
    ElMessage.error('保存失败: ' + (error.response?.data?.error || error.message))
  } finally {
    saving.value = false
  }
}

const testEmail = () => {
  showTestDialog.value = true
}

const sendTestEmail = async () => {
  if (!testEmailAddr.value) {
    ElMessage.warning('请输入收件人邮箱')
    return
  }
  testing.value = true
  try {
    await settingsApi.testEmail(testEmailAddr.value)
    ElMessage.success('测试邮件已发送')
    showTestDialog.value = false
  } catch (error: any) {
    ElMessage.error('发送失败: ' + (error.response?.data?.error || error.message))
  } finally {
    testing.value = false
  }
}

const enableMFA = () => {
  ElMessage.info('MFA 功能开发中')
}

onMounted(() => {
  loadEmailConfig()
})
</script>

<style scoped>
.settings-container {
  padding: 20px;
}
</style>
