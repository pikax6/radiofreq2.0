<script setup lang="ts">
import { Search } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import { onMounted, ref } from 'vue'
import { api } from '@/services/api'
import { useQueryStore } from '@/stores/query'
import type { DocumentSearchResult } from '@/types/domain'

const queryStore = useQueryStore()

const keyword = ref('')
const fullText = ref(false)
const loading = ref(false)
const results = ref<DocumentSearchResult[]>([])
const total = ref(0)
const page = ref(1)
const pageSize = ref(10)

function isPdfFile(fileName: string): boolean {
  return /\.pdf$/i.test(fileName.trim())
}

async function runSearch(appendHistory = true, nextPage = 1): Promise<void> {
  loading.value = true
  page.value = nextPage

  try {
    const response = await api.searchDocuments({
      keyword: keyword.value,
      fullText: fullText.value,
      page: page.value,
      pageSize: pageSize.value,
    })

    results.value = response.items
    total.value = response.total

    if (appendHistory && keyword.value.trim()) {
      await queryStore.appendHistory({
        type: 'document',
        title: `检索文档：${keyword.value.trim().slice(0, 24)}`,
        payload: {
          keyword: keyword.value.trim(),
          fullText: fullText.value,
        },
      })
    }
  } finally {
    loading.value = false
  }
}

async function openDocument(item: DocumentSearchResult): Promise<void> {
  try {
    const access = await api.getDocumentAccess(item.id)
    const pdf = isPdfFile(item.fileName)

    if (pdf) {
      const previewTarget = access.previewUrl || access.downloadUrl
      if (!previewTarget) {
        ElMessage.warning('该文档当前不可预览也不可下载。')
        return
      }

      window.open(previewTarget, '_blank', 'noopener,noreferrer')
      return
    }

    if (access.downloadUrl) {
      const link = document.createElement('a')
      link.href = access.downloadUrl
      link.target = '_blank'
      link.rel = 'noopener noreferrer'
      link.download = access.fileName
      link.click()
      return
    }

    ElMessage.warning('该文档当前不可下载。')
  } catch (error) {
    const message = error instanceof Error ? error.message : '获取文档访问链接失败。'
    ElMessage.error(message)
  }
}

function handlePageChange(nextPage: number): void {
  void runSearch(false, nextPage)
}

function handlePageSizeChange(nextPageSize: number): void {
  pageSize.value = nextPageSize
  void runSearch(false, 1)
}

onMounted(async () => {
  const preloaded = queryStore.consumeDocumentPayload()

  if (preloaded) {
    keyword.value = preloaded.keyword
    fullText.value = preloaded.fullText
  }

  await runSearch(false, 1)
})
</script>

<template>
  <div class="flex h-full min-h-0 flex-col gap-4">
    <section class="rounded-2xl border border-sky-200/70 bg-white/80 p-4">
      <h1 class="page-title text-xl md:text-2xl">文档检索</h1>
      <p class="page-subtitle mt-2">支持标题检索与全文检索，点击文件名可新页打开，无法预览时自动下载。</p>

      <div class="mt-4 grid gap-3 lg:grid-cols-[1fr_auto_auto]">
        <el-input
          v-model="keyword"
          clearable
          placeholder="输入法规名称、关键词或条款"
          @keydown.enter.prevent="runSearch(true, 1)"
        />

        <el-checkbox v-model="fullText" class="self-center text-slate-700">全文检索</el-checkbox>

        <el-button type="primary" :loading="loading" @click="runSearch(true, 1)">
          <el-icon class="mr-1"><Search /></el-icon>
          检索
        </el-button>
      </div>
    </section>

    <section class="min-h-0 flex-1 rounded-2xl border border-sky-200/70 bg-white/80 p-4">
      <el-skeleton :loading="loading" animated :rows="5">
        <div class="custom-scrollbar min-h-0 h-full space-y-3 overflow-auto">
          <button
            v-for="item in results"
            :key="item.id"
            class="w-full rounded-2xl border border-sky-200/70 bg-sky-50/70 px-4 py-4 text-left transition hover:border-sky-300 hover:bg-sky-50"
            @click="openDocument(item)"
          >
            <div class="mb-2 flex flex-wrap items-center justify-between gap-2">
              <h3 class="m-0 text-lg text-slate-800">{{ item.fileName }}</h3>
              <el-tag size="small" effect="plain">更新于 {{ item.updatedAt }}</el-tag>
            </div>
            <p class="m-0 text-sm text-slate-700">{{ item.title }}</p>
            <p class="mt-1 text-sm text-slate-500">{{ item.snippet }}</p>
          </button>

          <el-empty v-if="results.length === 0" description="暂无匹配文档" />
        </div>
      </el-skeleton>

      <div class="mt-4 flex justify-end" v-if="total > 0">
        <el-pagination
          background
          layout="total, sizes, prev, pager, next"
          :total="total"
          :page-size="pageSize"
          :current-page="page"
          :page-sizes="[10, 20, 50]"
          @current-change="handlePageChange"
          @size-change="handlePageSizeChange"
        />
      </div>
    </section>
  </div>
</template>

