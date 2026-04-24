<script setup lang="ts">
import { Lock, User } from '@element-plus/icons-vue'
import { reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import AppLogo from '@/components/common/AppLogo.vue'
import { useAuthStore } from '@/stores/auth'

const authStore = useAuthStore()
const router = useRouter()
const route = useRoute()

const loading = ref(false)
const errorMessage = ref('')

const form = reactive({
  username: '',
  password: '',
})

async function onSubmit(): Promise<void> {
  errorMessage.value = ''

  if (!form.username.trim() || !form.password.trim()) {
    errorMessage.value = '请输入用户名和密码。'
    return
  }

  loading.value = true

  try {
    await authStore.login({
      username: form.username,
      password: form.password,
    })

    const redirect = typeof route.query.redirect === 'string' ? route.query.redirect : '/dashboard'
    await router.replace(redirect)
  } catch (error) {
    errorMessage.value = error instanceof Error ? error.message : '登录失败，请稍后再试。'
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <div class="relative flex min-h-screen items-center justify-center px-4 py-10">
    <div class="absolute inset-0 pointer-events-none overflow-hidden">
      <div class="absolute -left-16 top-10 h-52 w-52 rounded-full bg-sky-300/45 blur-3xl" />
      <div class="absolute right-0 top-1/2 h-64 w-64 rounded-full bg-cyan-300/40 blur-3xl" />
    </div>

    <div class="grid w-full max-w-5xl gap-5 lg:grid-cols-[1.15fr_0.85fr]">
      <section class="glass-panel hidden rounded-3xl p-8 lg:flex lg:flex-col lg:justify-between">
        <div>
          <AppLogo />
          <h1 class="page-title mt-8 text-3xl">无线电管理法规与频率查询入口</h1>
          <p class="page-subtitle mt-4 text-lg">
            为无线电管理机构、相关单位与个人用户提供版本化法规与频率划分检索能力。
          </p>
        </div>

        <div class="space-y-4 text-sm text-slate-700">
          <div class="rounded-2xl border border-sky-200/70 bg-white/80 px-4 py-3">
            账号由管理员统一发放，不提供在线注册。
          </div>
          <div class="rounded-2xl border border-sky-200/70 bg-white/80 px-4 py-3">
            支持基于法规版本与分区进行多维频率检索、文档检索与智能检索。
          </div>
        </div>
      </section>

      <section class="glass-panel rounded-3xl p-6 md:p-8">
        <div class="mb-6 lg:hidden">
          <AppLogo />
        </div>

        <h2 class="m-0 font-display text-2xl tracking-[0.08em] text-slate-900">账户登录</h2>
        <p class="mt-2 text-sm text-slate-600">请输入管理员下发的账户信息</p>

        <el-form class="mt-6 space-y-4" @submit.prevent="onSubmit">
          <el-form-item>
            <el-input v-model="form.username" size="large" placeholder="用户名">
              <template #prefix>
                <el-icon><User /></el-icon>
              </template>
            </el-input>
          </el-form-item>

          <el-form-item>
            <el-input
              v-model="form.password"
              size="large"
              placeholder="密码"
              type="password"
              show-password
              @keydown.enter="onSubmit"
            >
              <template #prefix>
                <el-icon><Lock /></el-icon>
              </template>
            </el-input>
          </el-form-item>

          <p v-if="errorMessage" class="m-0 rounded-lg border border-red-300/65 bg-red-50 px-3 py-2 text-sm text-red-700">
            {{ errorMessage }}
          </p>

          <el-button type="primary" size="large" class="w-full" :loading="loading" @click="onSubmit">
            登录系统
          </el-button>
        </el-form>

        <div class="mt-6 rounded-xl border border-sky-200/70 bg-white/85 px-3 py-3 text-xs text-slate-600">
          演示账号: <code class="rounded bg-sky-100/70 px-1 py-0.5 text-slate-700">inspector01 / radio123</code>
        </div>
      </section>
    </div>
  </div>
</template>

