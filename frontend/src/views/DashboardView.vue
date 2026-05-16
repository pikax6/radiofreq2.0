<script setup lang="ts">
import { ChatDotRound, Clock, Position } from '@element-plus/icons-vue'
import { computed, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { useQueryStore } from '@/stores/query'
import type { QueryHistoryItem } from '@/types/domain'

const authStore = useAuthStore()
const queryStore = useQueryStore()
const router = useRouter()

const loading = ref(false)
const quickPrompt = ref('')

const userName = computed(() => authStore.user?.displayName ?? '用户')

function formatType(type: QueryHistoryItem['type']): string {
  if (type === 'frequency') return '频率检索'
  if (type === 'frequency-service') return '业务检索'
  if (type === 'footnote') return '脚注检索'
  if (type === 'footnote-relations') return '脚注关联'
  if (type === 'document') return '文档检索'
  return '智能检索'
}

function formatTime(value: string): string {
  return new Date(value).toLocaleString('zh-CN', {
    hour12: false,
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit',
  })
}

async function openHistory(item: QueryHistoryItem): Promise<void> {
  if (item.type === 'frequency') {
    queryStore.preloadFrequency(item.payload)
    await router.push('/frequency')
    return
  }

  if (item.type === 'frequency-service') {
    queryStore.preloadFrequencyService(item.payload)
    await router.push('/frequency')
    return
  }

  if (item.type === 'footnote') {
    queryStore.preloadFootnote(item.payload)
    await router.push('/footnotes')
    return
  }

  if (item.type === 'footnote-relations') {
    queryStore.preloadFootnoteRelation(item.payload)
    await router.push('/footnotes')
    return
  }

  if (item.type === 'document') {
    queryStore.preloadDocument(item.payload)
    await router.push('/documents')
    return
  }

  queryStore.preloadSmartPrompt(item.payload)
  await router.push('/smart')
}

async function sendQuickPrompt(): Promise<void> {
  const prompt = quickPrompt.value.trim()
  if (!prompt) {
    return
  }

  queryStore.preloadSmartPrompt({ prompt })
  await queryStore.appendHistory({
    type: 'smart',
    title: `智能检索：${prompt.slice(0, 24)}`,
    payload: { prompt },
  })

  quickPrompt.value = ''
  await router.push('/smart')
}

onMounted(async () => {
  loading.value = true
  await queryStore.fetchHistory()
  loading.value = false
})
</script>

<template>
  <div class="flex h-full min-h-0 flex-col gap-4">
    <section class="rounded-2xl border border-sky-200/70 bg-white/80 p-4 md:p-6">
      <h1 class="page-title text-xl md:text-2xl">欢迎，{{ userName }}</h1>
      <p class="page-subtitle mt-3">
        你可以从左侧导航进入频率检索、文档检索与智能检索。以下为近期查询记录，点击可直接复用查询参数。
      </p>
    </section>

    <section class="flex min-h-0 flex-1 flex-col rounded-2xl border border-sky-200/70 bg-white/80 p-4 md:p-5">
      <div class="mb-3 flex items-center justify-between">
        <div class="flex items-center gap-2">
          <el-icon class="text-sky-700"><Clock /></el-icon>
          <h2 class="m-0 text-lg text-slate-800">查询历史</h2>
        </div>
      </div>

      <el-skeleton :loading="loading" animated :rows="5">
        <div class="custom-scrollbar min-h-0 flex-1 space-y-2 overflow-auto pr-1">
          <button
            v-for="item in queryStore.history"
            :key="item.id"
            class="w-full rounded-xl border border-sky-200/70 bg-sky-50/70 px-4 py-3 text-left transition hover:border-sky-300 hover:bg-sky-50"
            @click="openHistory(item)"
          >
            <div class="mb-1 flex items-center justify-between gap-2">
              <span class="text-sm text-slate-700">{{ item.title }}</span>
              <el-tag size="small" type="info" effect="plain">{{ formatType(item.type) }}</el-tag>
            </div>
            <p class="m-0 text-xs text-slate-500">{{ formatTime(item.createdAt) }}</p>
          </button>

          <p v-if="queryStore.history.length === 0" class="text-sm text-slate-500">暂无查询历史。</p>
        </div>
      </el-skeleton>
    </section>

    <section class="rounded-2xl border border-sky-200/70 bg-white/80 p-4">
      <div class="mb-3 flex items-center gap-2">
        <el-icon class="text-sky-700"><ChatDotRound /></el-icon>
        <h2 class="m-0 text-lg text-slate-800">快速智能检索</h2>
      </div>

      <div class="flex flex-col gap-3 md:flex-row">
        <el-input
          v-model="quickPrompt"
          type="textarea"
          :rows="2"
          resize="none"
          placeholder="输入你的问题，发送后将自动跳转到智能检索页面"
          @keydown.enter.exact.prevent="sendQuickPrompt"
        />
        <el-button type="primary" class="md:w-36" @click="sendQuickPrompt">
          <el-icon class="mr-1"><Position /></el-icon>
          发送
        </el-button>
      </div>
    </section>
  </div>
</template>


