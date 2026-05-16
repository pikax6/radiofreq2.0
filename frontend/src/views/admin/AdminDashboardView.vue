<script setup lang="ts">
import { computed } from 'vue'
import { useAuthStore } from '@/stores/auth'

const authStore = useAuthStore()
const cards = computed(() => [
  { title: '用户管理', path: '/admin/users', permission: 'user:view', desc: '维护用户、状态和权限组' },
  { title: '权限组', path: '/admin/groups', permission: 'group:view', desc: '配置权限组和权限点' },
  { title: '文档管理', path: '/admin/documents', permission: 'document:view', desc: '管理 S3 文档与全文提取' },
  { title: '审计日志', path: '/admin/audit-logs', permission: 'audit:view', desc: '查看后台操作记录' },
].filter((item) => authStore.can(item.permission)))
</script>

<template>
  <section class="space-y-6">
    <div>
      <h1 class="text-2xl font-semibold text-slate-800">管理后台</h1>
      <p class="mt-2 text-sm text-slate-500">按权限展示可用管理模块。</p>
    </div>
    <div class="grid gap-4 md:grid-cols-2 xl:grid-cols-4">
      <router-link v-for="card in cards" :key="card.path" :to="card.path" class="rounded-2xl bg-white p-5 shadow-sm transition hover:-translate-y-0.5 hover:shadow-md">
        <h2 class="text-lg font-semibold text-slate-800">{{ card.title }}</h2>
        <p class="mt-2 text-sm text-slate-500">{{ card.desc }}</p>
      </router-link>
    </div>
  </section>
</template>
