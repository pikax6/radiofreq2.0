<script setup lang="ts">
import { Promotion } from '@element-plus/icons-vue'
import { nextTick, onMounted, ref } from 'vue'
import { api } from '@/services/api'
import { useQueryStore } from '@/stores/query'
import type { ChatMessage } from '@/types/domain'

const queryStore = useQueryStore()

const messages = ref<ChatMessage[]>([])
const prompt = ref('')
const sending = ref(false)
const scrollRef = ref<HTMLDivElement | null>(null)

function nowIso(): string {
  return new Date().toISOString()
}

async function scrollToBottom(): Promise<void> {
  await nextTick()

  if (scrollRef.value) {
    scrollRef.value.scrollTop = scrollRef.value.scrollHeight
  }
}

async function submitPrompt(rawPrompt?: string): Promise<void> {
  const currentPrompt = (rawPrompt ?? prompt.value).trim()

  if (!currentPrompt || sending.value) {
    return
  }

  messages.value.push({
    role: 'user',
    content: currentPrompt,
    timestamp: nowIso(),
  })

  prompt.value = ''
  sending.value = true
  await scrollToBottom()

  try {
    const context = messages.value.slice(-6).map((item) => `${item.role}:${item.content}`)
    const response = await api.askSmart({
      prompt: currentPrompt,
      context,
    })

    messages.value.push({
      role: 'assistant',
      content: response.answer,
      timestamp: nowIso(),
    })

    await queryStore.appendHistory({
      type: 'smart',
      title: `智能检索：${currentPrompt.slice(0, 24)}`,
      payload: {
        prompt: currentPrompt,
      },
    })
  } finally {
    sending.value = false
    await scrollToBottom()
  }
}

onMounted(async () => {
  const preloadedPrompt = queryStore.consumeSmartPrompt()

  if (preloadedPrompt) {
    await submitPrompt(preloadedPrompt)
  }
})
</script>

<template>
  <div class="flex h-full min-h-0 flex-col gap-4">
    <section class="rounded-2xl border border-sky-200/70 bg-white/80 p-4">
      <h1 class="page-title text-xl md:text-2xl">智能检索</h1>
      <p class="page-subtitle mt-2">界面与能力暂为 MVP，后续可接入专业智能体和法规知识库增强对话检索。</p>
    </section>

    <section class="flex min-h-0 flex-1 flex-col rounded-2xl border border-sky-200/70 bg-white/80 p-3 md:p-4">
      <div ref="scrollRef" class="custom-scrollbar min-h-0 flex-1 space-y-4 overflow-auto rounded-xl border border-sky-200/70 bg-sky-50/60 p-4">
        <div v-if="messages.length === 0" class="flex h-full min-h-56 items-center justify-center text-slate-500">
          输入问题开始对话，例如："108-137 MHz 频段在不同版本中的业务变化"。
        </div>

        <div v-for="(item, index) in messages" :key="`${item.timestamp}-${index}`" class="flex" :class="item.role === 'user' ? 'justify-end' : 'justify-start'">
          <div
            class="max-w-[90%] rounded-2xl px-4 py-3 text-sm leading-7 md:max-w-[75%]"
            :class="
              item.role === 'user'
                ? 'border border-sky-300/70 bg-sky-100 text-slate-800'
                : 'border border-slate-200 bg-white text-slate-700'
            "
          >
            {{ item.content }}
          </div>
        </div>
      </div>

      <div class="mt-3 grid gap-3 md:grid-cols-[1fr_120px]">
        <el-input
          v-model="prompt"
          type="textarea"
          :rows="3"
          resize="none"
          placeholder="输入问题并发送"
          @keydown.enter.exact.prevent="submitPrompt()"
        />

        <el-button type="primary" :loading="sending" @click="submitPrompt()">
          <el-icon class="mr-1"><Promotion /></el-icon>
          发送
        </el-button>
      </div>
    </section>
  </div>
</template>

