<script setup lang="ts">
import {
  ChatDotRound,
  DataAnalysis,
  Document,
  Files,
  Search,
  Setting,
  User,
} from '@element-plus/icons-vue'
import { computed } from 'vue'
import { useRoute } from 'vue-router'
import { useAuthStore } from '@/stores/auth'

const emit = defineEmits<{
  navigate: []
}>()

const route = useRoute()
const authStore = useAuthStore()

const activePath = computed(() => {
  const path = route.path

  if (path.startsWith('/dashboard')) return '/dashboard'
  if (path.startsWith('/frequency')) return '/frequency'
  if (path.startsWith('/documents')) return '/documents'
  if (path.startsWith('/footnotes')) return '/footnotes'
  if (path.startsWith('/smart')) return '/smart'
  if (path.startsWith('/reports')) return '/reports'
  if (path.startsWith('/admin')) return '/admin'
  if (path.startsWith('/profile')) return '/profile'

  return '/dashboard'
})

function handleSelect(): void {
  emit('navigate')
}
</script>

<template>
  <el-menu
    router
    :default-active="activePath"
    class="border-none bg-transparent"
    @select="handleSelect"
  >
    <el-menu-item index="/dashboard">
      <el-icon><DataAnalysis /></el-icon>
      <span>仪表盘</span>
    </el-menu-item>

    <el-menu-item index="/frequency">
      <el-icon><Search /></el-icon>
      <span>频率检索</span>
    </el-menu-item>
    <el-menu-item index="/footnotes">
      <el-icon><Document /></el-icon>
      <span>脚注检索</span>
    </el-menu-item>


    <el-menu-item index="/documents">
      <el-icon><Document /></el-icon>
      <span>文档检索</span>
    </el-menu-item>

    <el-menu-item index="/smart">
      <el-icon><ChatDotRound /></el-icon>
      <span>智能检索</span>
    </el-menu-item>

    <el-menu-item index="/reports">
      <el-icon><Files /></el-icon>
      <span>报告生成</span>
    </el-menu-item>

    <el-menu-item v-if="authStore.can('document:view') || authStore.can('user:view') || authStore.can('group:view') || authStore.can('audit:view')" index="/admin">
      <el-icon><Setting /></el-icon>
      <span>管理后台</span>
    </el-menu-item>
    <el-menu-item index="/profile">
      <el-icon><User /></el-icon>
      <span>个人用户管理</span>
    </el-menu-item>
  </el-menu>
</template>

<style scoped>
:deep(.el-menu-item) {
  margin: 6px 0;
  border-radius: 10px;
  color: #31546d;
}

:deep(.el-menu-item.is-active) {
  background: linear-gradient(90deg, rgba(24, 184, 216, 0.2), rgba(24, 184, 216, 0.06));
  color: #0f3a55;
}

:deep(.el-menu-item:hover) {
  background: rgba(24, 184, 216, 0.12);
  color: #184864;
}

:deep(.el-menu-item .el-icon) {
  margin-right: 10px;
}
</style>




