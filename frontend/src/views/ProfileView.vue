<script setup lang="ts">
import { ElMessage } from 'element-plus'
import { computed, reactive, watch } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'

const authStore = useAuthStore()
const router = useRouter()

const profileForm = reactive({ displayName: '' })
const passwordForm = reactive({ currentPassword: '', newPassword: '', confirmPassword: '' })

const user = computed(() => authStore.user)

watch(
  () => authStore.user?.displayName,
  (displayName) => {
    profileForm.displayName = displayName ?? ''
  },
  { immediate: true },
)

async function saveProfile(): Promise<void> {
  const displayName = profileForm.displayName.trim()
  if (!displayName) {
    ElMessage.warning('请输入显示名称')
    return
  }

  try {
    await authStore.updateProfile(displayName)
    ElMessage.success('个人信息已更新')
  } catch (error) {
    ElMessage.error(error instanceof Error ? error.message : '个人信息更新失败')
  }
}

async function savePassword(): Promise<void> {
  if (!passwordForm.currentPassword || !passwordForm.newPassword) {
    ElMessage.warning('请输入当前密码和新密码')
    return
  }
  if (passwordForm.newPassword.length < 6) {
    ElMessage.warning('新密码至少 6 位')
    return
  }
  if (passwordForm.newPassword !== passwordForm.confirmPassword) {
    ElMessage.warning('两次输入的新密码不一致')
    return
  }

  try {
    await authStore.updatePassword(passwordForm.currentPassword, passwordForm.newPassword)
    passwordForm.currentPassword = ''
    passwordForm.newPassword = ''
    passwordForm.confirmPassword = ''
    ElMessage.success('密码已修改')
  } catch (error) {
    ElMessage.error(error instanceof Error ? error.message : '密码修改失败')
  }
}

async function logout(): Promise<void> {
  authStore.logout()
  await router.replace('/login')
}
</script>

<template>
  <div class="space-y-5">
    <section class="rounded-2xl border border-sky-200/70 bg-white/80 p-4 md:p-6">
      <h1 class="page-title text-xl md:text-2xl">个人信息管理</h1>
      <p class="page-subtitle mt-2">维护当前账号的显示名称和登录密码。</p>
    </section>

    <section class="grid gap-5 lg:grid-cols-[1fr_1fr]">
      <el-card shadow="never" class="rounded-2xl border-sky-200/70">
        <template #header>
          <div class="flex items-center justify-between">
            <span class="font-semibold text-slate-800">基础信息</span>
            <el-tag type="success" effect="plain">{{ user?.status === 'active' ? '启用' : user?.status }}</el-tag>
          </div>
        </template>

        <dl class="mb-5 grid gap-3">
          <div class="rounded-xl border border-sky-200/70 bg-sky-50/60 p-3">
            <dt class="text-xs text-slate-500">用户名</dt>
            <dd class="m-0 mt-1 text-lg text-slate-800">{{ user?.username }}</dd>
          </div>
          <div class="rounded-xl border border-sky-200/70 bg-sky-50/60 p-3">
            <dt class="text-xs text-slate-500">角色</dt>
            <dd class="m-0 mt-1 text-lg text-slate-800">{{ user?.role }}</dd>
          </div>
        </dl>

        <el-form label-width="90px" @submit.prevent>
          <el-form-item label="显示名称">
            <el-input v-model="profileForm.displayName" maxlength="40" show-word-limit placeholder="请输入显示名称" />
          </el-form-item>
          <el-button class="profile-primary-button" @click="saveProfile">保存信息</el-button>
        </el-form>
      </el-card>

      <el-card shadow="never" class="rounded-2xl border-sky-200/70">
        <template #header>
          <span class="font-semibold text-slate-800">修改密码</span>
        </template>

        <el-form label-width="90px" @submit.prevent>
          <el-form-item label="当前密码">
            <el-input v-model="passwordForm.currentPassword" type="password" show-password autocomplete="current-password" />
          </el-form-item>
          <el-form-item label="新密码">
            <el-input v-model="passwordForm.newPassword" type="password" show-password autocomplete="new-password" placeholder="至少 6 位" />
          </el-form-item>
          <el-form-item label="确认密码">
            <el-input v-model="passwordForm.confirmPassword" type="password" show-password autocomplete="new-password" />
          </el-form-item>
          <el-button class="profile-primary-button" @click="savePassword">修改密码</el-button>
        </el-form>
      </el-card>
    </section>

    <section class="rounded-2xl border border-sky-200/70 bg-white/80 p-4">
      <el-button type="danger" plain @click="logout">退出登录</el-button>
    </section>
  </div>
</template>

<style scoped>
.profile-primary-button {
  border: 0;
  border-radius: 999px;
  padding: 0 22px;
  background: linear-gradient(135deg, #0ea5e9, #14b8a6);
  color: #fff;
  box-shadow: 0 10px 22px rgba(20, 184, 166, 0.2);
}

.profile-primary-button:hover {
  color: #fff;
  filter: brightness(1.03);
  transform: translateY(-1px);
}
</style>
