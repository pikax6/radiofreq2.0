<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { api } from '@/services/api'
import type { AuditLogItem } from '@/types/domain'

const logs = ref<AuditLogItem[]>([])

async function load() {
  const response = await api.listAuditLogs()
  logs.value = response.items
}

onMounted(load)
</script>

<template>
  <section class="space-y-5">
    <h1 class="text-2xl font-semibold text-slate-800">审计日志</h1>
    <el-card shadow="never">
      <el-table :data="logs">
        <el-table-column prop="createdAt" label="时间" width="220" />
        <el-table-column prop="actorName" label="操作人" width="140" />
        <el-table-column prop="action" label="动作" width="180" />
        <el-table-column prop="resource" label="资源" width="140" />
        <el-table-column prop="resourceId" label="资源 ID" />
      </el-table>
    </el-card>
  </section>
</template>
