<script setup lang="ts">
import { useRouter } from 'vue-router'

const router = useRouter()

async function backToHome(): Promise<void> {
  await router.replace('/dashboard')
}
</script>

<template>
  <div class="flex min-h-screen items-center justify-center px-4">
    <div class="glass-panel w-full max-w-lg rounded-3xl p-8 text-center">
      <p class="font-display text-5xl tracking-[0.1em] text-sky-700">404</p>
      <h1 class="page-title mt-3 text-xl">页面不存在</h1>
      <p class="page-subtitle mt-3">目标页面可能已移动或地址有误。</p>
      <el-button type="primary" class="mt-6" @click="backToHome">返回首页</el-button>
    </div>
  </div>
</template>

