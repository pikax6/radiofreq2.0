<script setup lang="ts">
import { useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'

const authStore = useAuthStore()
const router = useRouter()

async function logout(): Promise<void> {
  authStore.logout()
  await router.replace('/login')
}
</script>

<template>
  <div class="space-y-4">
    <section class="rounded-2xl border border-sky-200/70 bg-white/80 p-4">
      <h1 class="page-title text-xl md:text-2xl">个人用户管理</h1>
      <p class="page-subtitle mt-2">当前提供基础信息展示，后续可扩展密码修改与偏好设置。</p>
    </section>

    <section class="rounded-2xl border border-sky-200/70 bg-white/80 p-4 md:p-6">
      <dl class="grid gap-3 md:grid-cols-2">
        <div class="rounded-xl border border-sky-200/70 bg-sky-50/60 p-3">
          <dt class="text-xs text-slate-500">用户名</dt>
          <dd class="m-0 mt-1 text-lg text-slate-800">{{ authStore.user?.username }}</dd>
        </div>

        <div class="rounded-xl border border-sky-200/70 bg-sky-50/60 p-3">
          <dt class="text-xs text-slate-500">显示名称</dt>
          <dd class="m-0 mt-1 text-lg text-slate-800">{{ authStore.user?.displayName }}</dd>
        </div>

        <div class="rounded-xl border border-sky-200/70 bg-sky-50/60 p-3">
          <dt class="text-xs text-slate-500">角色</dt>
          <dd class="m-0 mt-1 text-lg text-slate-800">{{ authStore.user?.role }}</dd>
        </div>
      </dl>

      <el-button type="danger" plain class="mt-5" @click="logout">退出登录</el-button>
    </section>
  </div>
</template>

