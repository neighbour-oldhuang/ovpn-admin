<template>
  <div class="logs-container">
    <el-card>
      <template #header>
        <span>连接日志</span>
      </template>
      <el-table :data="logs" v-loading="loading">
        <el-table-column prop="common_name" label="客户端" />
        <el-table-column prop="real_address" label="真实地址" />
        <el-table-column prop="virtual_addr" label="虚拟地址" />
        <el-table-column prop="bytes_received" label="接收字节" />
        <el-table-column prop="bytes_sent" label="发送字节" />
        <el-table-column prop="connected_at" label="连接时间" />
      </el-table>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'

const loading = ref(false)
const logs = ref([])

onMounted(() => {
  // TODO: 加载日志
})
</script>

<style scoped>
.logs-container {
  padding: 20px;
}
</style>
