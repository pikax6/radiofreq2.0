<script setup lang="ts">
import { Fold } from '@element-plus/icons-vue'
import { computed, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import AppLogo from '@/components/common/AppLogo.vue'
import SideMenu from '@/components/layout/SideMenu.vue'
import { useAuthStore } from '@/stores/auth'

const authStore = useAuthStore()
const router = useRouter()
const route = useRoute()

const drawerVisible = ref(false)

const userDisplayName = computed(() => authStore.user?.displayName ?? '未登录用户')
const userRole = computed(() => authStore.user?.role ?? '')
const avatarText = computed(() => userDisplayName.value.slice(0, 1))

watch(
  () => route.fullPath,
  () => {
    drawerVisible.value = false
  },
)

async function handleCommand(command: 'profile' | 'logout'): Promise<void> {
  if (command === 'profile') {
    await router.push('/profile')
    return
  }

  authStore.logout()
  await router.replace('/login')
}
</script>

<template>
  <div class="flex min-h-screen flex-col px-3 pb-3 pt-3 md:px-5 md:pt-4">
    <header class="glass-panel mb-3 rounded-2xl px-4 py-3 md:px-6">
      <div class="flex items-center justify-between gap-3">
        <div class="flex items-center gap-3">
          <el-button class="lg:hidden" text @click="drawerVisible = true">
            <el-icon><Fold /></el-icon>
          </el-button>
          <AppLogo />
        </div>

        <el-dropdown @command="handleCommand">
          <div
            class="flex cursor-pointer items-center gap-3 rounded-xl border border-sky-200/70 bg-white/85 px-3 py-2 text-right transition hover:border-sky-300"
          >
            <div class="hidden sm:block">
              <p class="m-0 text-sm text-slate-800">{{ userDisplayName }}</p>
              <p class="m-0 text-xs text-slate-500">{{ userRole }}</p>
            </div>
            <el-avatar size="small" class="border border-sky-200 bg-sky-100 text-sky-700">
              {{ avatarText }}
            </el-avatar>
          </div>

          <template #dropdown>
            <el-dropdown-menu>
              <el-dropdown-item command="profile">个人用户管理</el-dropdown-item>
              <el-dropdown-item command="logout">退出登录</el-dropdown-item>
            </el-dropdown-menu>
          </template>
        </el-dropdown>
      </div>
    </header>

    <div class="flex min-h-0 min-w-0 flex-1 gap-3">
      <aside class="glass-panel hidden w-64 rounded-2xl p-3 lg:block">
        <SideMenu />
      </aside>

      <main class="glass-panel min-h-0 min-w-0 flex-1 rounded-2xl p-3 md:p-5">
        <RouterView />
      </main>
    </div>

    <footer class="mt-3 rounded-2xl border border-sky-200/70 bg-white/75 px-4 py-2 text-xs text-slate-600">
      <div class="flex flex-wrap items-center justify-between gap-2">
        <span>关于: 无线电数据查询服务平台</span>
        <span>支持机构与个人用户进行法规与频率划分查询</span>
      </div>
    </footer>

    <el-drawer v-model="drawerVisible" direction="ltr" size="280px" :with-header="false">
      <div class="py-3">
        <AppLogo :show-text="false" />
      </div>
      <SideMenu @navigate="drawerVisible = false" />
    </el-drawer>
  </div>
</template>

