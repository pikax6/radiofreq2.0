<script setup lang="ts">
import { Connection, Search } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import { computed, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { api } from '@/services/api'
import { useQueryStore } from '@/stores/query'
import type { FootnoteRelatedItem, FootnoteSearchItem, RegulationVersion } from '@/types/domain'

const router = useRouter()
const queryStore = useQueryStore()

const versions = ref<RegulationVersion[]>([])
const selectedVersionId = ref('')
const keyword = ref('')
const relationKeyword = ref('')
const activeTab = ref('search')
const loadingVersions = ref(false)
const searchingFootnotes = ref(false)
const searchingRelations = ref(false)
const footnoteResults = ref<FootnoteSearchItem[]>([])
const relationResults = ref<FootnoteRelatedItem[]>([])

const hasVersion = computed(() => selectedVersionId.value.trim() !== '')

async function loadVersions(): Promise<void> {
  loadingVersions.value = true
  try {
    versions.value = await api.getVersions()
    if (!selectedVersionId.value && versions.value.length > 0) {
      selectedVersionId.value = versions.value[0].id
      await searchFootnotes(false)
    }
  } finally {
    loadingVersions.value = false
  }
}

async function searchFootnotes(appendHistory = true): Promise<void> {
  if (!hasVersion.value) {
    ElMessage.warning('请先选择版本。')
    return
  }

  searchingFootnotes.value = true
  try {
    const response = await api.searchFootnotes(selectedVersionId.value, keyword.value.trim())
    footnoteResults.value = response.items

    if (appendHistory) {
      const trimmedKeyword = keyword.value.trim()
      await queryStore.appendHistory({
        type: 'footnote',
        title: `脚注检索：${trimmedKeyword || '全部脚注'}`,
        payload: {
          versionId: selectedVersionId.value,
          keyword: trimmedKeyword,
        },
      })
    }
  } finally {
    searchingFootnotes.value = false
  }
}

async function searchRelations(nextKeyword = relationKeyword.value, appendHistory = true): Promise<void> {
  const footnoteId = nextKeyword.trim()
  if (!footnoteId) {
    ElMessage.warning('请输入脚注号。')
    return
  }

  relationKeyword.value = footnoteId
  activeTab.value = 'relations'
  searchingRelations.value = true
  try {
    const response = await api.searchFootnoteRelations(footnoteId)
    relationResults.value = response.items.map(normalizeRelatedItem)

    if (appendHistory) {
      await queryStore.appendHistory({
        type: 'footnote-relations',
        title: `脚注关联检索：${footnoteId}`,
        payload: {
          footnoteId,
        },
      })
    }
  } finally {
    searchingRelations.value = false
  }
}

function displayText(value: string | null | undefined): string {
  const text = String(value ?? '').trim()
  return text || '无'
}

function normalizeRelatedItem(item: FootnoteRelatedItem): FootnoteRelatedItem {
  return {
    ...item,
    id: displayText(item.id),
    versionName: displayText(item.versionName),
    content: displayText(item.content),
    relatedFrequencies: getRelatedFrequencies(item),
    relatedFootnoteIds: getRelatedFootnoteIds(item),
  }
}

function getRelatedFrequencies(item: FootnoteRelatedItem) {
  return (item.relatedFrequencies ?? []).filter((frequency) => {
    return frequency && String(frequency.label ?? '').trim()
  })
}

function getRelatedFootnoteIds(item: FootnoteRelatedItem): string[] {
  return (item.relatedFootnoteIds ?? []).map((footnoteId) => String(footnoteId ?? '').trim()).filter(Boolean)
}
function handleVersionChange(): void {
  void searchFootnotes()
}

function openRelations(footnoteId: string): void {
  void searchRelations(footnoteId)
}

async function openFrequency(item: FootnoteRelatedItem, startHz: number, endHz: number): Promise<void> {
  queryStore.preloadFrequency({
    versionIds: [item.versionId],
    regionIds: [],
    startHz,
    endHz,
  })

  await router.push('/frequency')
}

onMounted(async () => {
  await loadVersions()

  const preloaded = queryStore.consumeFootnotePayload()
  const preloadedRelation = queryStore.consumeFootnoteRelationPayload()

  if (preloaded) {
    activeTab.value = 'search'
    selectedVersionId.value = preloaded.versionId
    keyword.value = preloaded.keyword
    await searchFootnotes(false)
    return
  }

  if (preloadedRelation) {
    activeTab.value = 'relations'
    relationKeyword.value = preloadedRelation.footnoteId
    await searchRelations(preloadedRelation.footnoteId, false)
  }
})
</script>

<template>
  <div class="flex h-full min-h-0 min-w-0 flex-col gap-4">
    <section class="rounded-2xl border border-sky-200/70 bg-white/80 p-4">
      <h1 class="page-title text-xl md:text-2xl">脚注检索</h1>
      <p class="page-subtitle mt-2">按版本浏览脚注，或通过脚注号查看关联频率与相关脚注。</p>
    </section>

    <section class="min-h-0 min-w-0 flex-1 overflow-hidden rounded-2xl border border-sky-200/70 bg-white/80 p-4">
      <el-tabs v-model="activeTab" class="footnote-tabs h-full min-w-0">
        <el-tab-pane label="脚注检索" name="search">
          <div class="custom-scrollbar flex h-full min-h-0 flex-col overflow-auto pr-1">
            <div class="mb-4 grid gap-3 rounded-2xl border border-sky-200/70 bg-sky-50/60 p-3 lg:grid-cols-[280px_1fr_120px]">
              <el-select
                v-model="selectedVersionId"
                :loading="loadingVersions"
                placeholder="请选择版本"
                @change="handleVersionChange"
              >
                <el-option
                  v-for="version in versions"
                  :key="version.id"
                  :label="`${version.name} / 生效 ${version.effectiveDate}`"
                  :value="version.id"
                />
              </el-select>

              <el-input
                v-model="keyword"
                clearable
                placeholder="输入脚注号或脚注内容"
                @keydown.enter.prevent="searchFootnotes()"
              />

              <el-button type="primary" :loading="searchingFootnotes" @click="searchFootnotes()">
                <el-icon class="mr-1"><Search /></el-icon>
                搜索
              </el-button>
            </div>

            <el-table :data="footnoteResults" border stripe table-layout="fixed" class="min-w-[760px] footnote-table">
              <el-table-column prop="id" label="脚注号" width="160" />
              <el-table-column label="脚注内容" min-width="420">
                <template #default="{ row }">
                  <div class="footnote-content">{{ displayText(row.content) }}</div>
                </template>
              </el-table-column>
              <el-table-column label="操作" width="140" fixed="right">
                <template #default="{ row }">
                  <el-button size="small" type="primary" plain @click="openRelations(row.id)">关联信息</el-button>
                </template>
              </el-table-column>
            </el-table>

            <el-empty v-if="!searchingFootnotes && footnoteResults.length === 0" description="暂无脚注结果" />
          </div>
        </el-tab-pane>

        <el-tab-pane label="关联检索" name="relations">
          <div class="custom-scrollbar flex h-full min-h-0 flex-col overflow-auto pr-1">
            <div class="mb-4 grid gap-3 rounded-2xl border border-sky-200/70 bg-sky-50/60 p-3 lg:grid-cols-[1fr_120px]">
              <el-input
                v-model="relationKeyword"
                clearable
                placeholder="输入脚注号"
                @keydown.enter.prevent="searchRelations()"
              />

              <el-button type="primary" :loading="searchingRelations" @click="searchRelations()">
                <el-icon class="mr-1"><Connection /></el-icon>
                搜索
              </el-button>
            </div>

            <el-table :data="relationResults" border stripe table-layout="fixed" class="min-w-[1280px] footnote-table">
              <el-table-column label="脚注号" width="130">
                <template #default="{ row }">
                  {{ displayText(row.id) }}
                </template>
              </el-table-column>
              <el-table-column label="版本名称" width="220">
                <template #default="{ row }">
                  {{ displayText(row.versionName) }}
                </template>
              </el-table-column>
              <el-table-column label="脚注内容" min-width="360">
                <template #default="{ row }">
                  <div class="footnote-content">{{ displayText(row.content) }}</div>
                </template>
              </el-table-column>
              <el-table-column label="关联频率" width="320">
                <template #default="{ row }">
                  <div v-if="getRelatedFrequencies(row).length" class="link-list">
                    <el-link
                      v-for="frequency in getRelatedFrequencies(row)"
                      :key="`${frequency.versionId}-${frequency.regionId}-${frequency.startHz}-${frequency.endHz}`"
                      type="primary"
                      @click="openFrequency(row, frequency.startHz, frequency.endHz)"
                    >
                      {{ frequency.label }}
                    </el-link>
                  </div>
                  <span v-else class="text-slate-400">无</span>
                </template>
              </el-table-column>
              <el-table-column label="关联脚注" width="220">
                <template #default="{ row }">
                  <div v-if="getRelatedFootnoteIds(row).length" class="link-list">
                    <el-link
                      v-for="footnoteId in getRelatedFootnoteIds(row)"
                      :key="footnoteId"
                      type="primary"
                      @click="searchRelations(footnoteId)"
                    >
                      {{ footnoteId }}
                    </el-link>
                  </div>
                  <span v-else class="text-slate-400">无</span>
                </template>
              </el-table-column>
            </el-table>

            <el-empty v-if="!searchingRelations && relationResults.length === 0" description="暂无关联结果" />
          </div>
        </el-tab-pane>
      </el-tabs>
    </section>
  </div>
</template>

<style scoped>
.footnote-tabs :deep(.el-tabs__content) {
  height: calc(100% - 40px);
}

.footnote-tabs :deep(.el-tab-pane) {
  height: 100%;
}

.footnote-table :deep(.cell) {
  height: auto;
  white-space: normal;
  overflow: visible;
  word-break: break-word;
  line-height: 1.6;
}

.footnote-content {
  white-space: pre-wrap;
  word-break: break-word;
  line-height: 1.7;
  color: #334155;
}

.link-list {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 6px;
  min-width: 0;
}

.link-list :deep(.el-link) {
  max-width: 100%;
  white-space: normal;
  word-break: break-word;
  line-height: 1.5;
  text-align: left;
}
.relation-grid {
  display: grid;
  grid-template-columns: 130px 220px minmax(360px, 1fr) 320px 220px;
  border-left: 1px solid #dbeafe;
  border-top: 1px solid #dbeafe;
  background: white;
}

.relation-grid__header,
.relation-grid__cell {
  min-width: 0;
  border-right: 1px solid #dbeafe;
  border-bottom: 1px solid #dbeafe;
  padding: 10px 12px;
  word-break: break-word;
}

.relation-grid__header {
  position: sticky;
  top: 0;
  z-index: 1;
  background: #e0f2fe;
  color: #1e3a5f;
  font-weight: 600;
}

.relation-grid__cell {
  background: rgba(248, 250, 252, 0.65);
  line-height: 1.6;
}
</style>









