<script setup lang="ts">
import { Search } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import { computed, onMounted, reactive, ref, watch } from 'vue'
import FrequencyResultGrid from '@/components/frequency/FrequencyResultGrid.vue'
import { api } from '@/services/api'
import { useQueryStore } from '@/stores/query'
import type { FrequencyRegion, FrequencySearchResponse, RegulationVersion } from '@/types/domain'
import { fromHz, toHz, type FrequencyUnit } from '@/utils/frequency'

const queryStore = useQueryStore()

const versions = ref<RegulationVersion[]>([])
const regions = ref<FrequencyRegion[]>([])

const selectedVersionIds = ref<string[]>([])
const selectedRegionIds = ref<string[]>([])

const loadingMeta = ref(false)
const searching = ref(false)
const activeTab = ref('by-frequency')

const searchForm = reactive({
  start: 108,
  end: 137,
  unit: 'MHz' as FrequencyUnit,
})

const result = ref<FrequencySearchResponse | null>(null)

const unitOptions: FrequencyUnit[] = ['kHz', 'MHz', 'GHz']

const hasMetaSelection = computed(
  () => selectedVersionIds.value.length > 0 && selectedRegionIds.value.length > 0,
)

const versionNameMap = computed(() => {
  return new Map(versions.value.map((item) => [item.id, item.name]))
})

function getRegionOptionLabel(region: FrequencyRegion): string {
  const versionName = versionNameMap.value.get(region.versionId) ?? region.versionId
  return `${versionName} · ${region.name}`
}

async function loadRegions(): Promise<void> {
  if (selectedVersionIds.value.length === 0) {
    regions.value = []
    selectedRegionIds.value = []
    return
  }

  regions.value = await api.getRegions(selectedVersionIds.value)
  const validRegionIds = new Set(regions.value.map((item) => item.id))
  selectedRegionIds.value = selectedRegionIds.value.filter((id) => validRegionIds.has(id))
}

function inferUnit(startHz: number, endHz: number): FrequencyUnit {
  const max = Math.max(startHz, endHz)

  if (max >= 1_000_000_000) {
    return 'GHz'
  }

  if (max >= 1_000_000) {
    return 'MHz'
  }

  return 'kHz'
}

async function searchByFrequency(appendHistory = true): Promise<void> {
  if (!hasMetaSelection.value) {
    ElMessage.warning('请先选择法规版本和分区。')
    return
  }

  if (searchForm.start <= 0 || searchForm.end <= 0 || searchForm.start >= searchForm.end) {
    ElMessage.warning('请输入有效的起止频率，且起始频率必须小于终止频率。')
    return
  }

  const startHz = toHz(searchForm.start, searchForm.unit)
  const endHz = toHz(searchForm.end, searchForm.unit)

  searching.value = true

  try {
    result.value = await api.searchFrequency({
      versionIds: selectedVersionIds.value,
      regionIds: selectedRegionIds.value,
      startHz,
      endHz,
    })

    if (appendHistory) {
      await queryStore.appendHistory({
        type: 'frequency',
        title: `检索 ${searchForm.start}${searchForm.unit} - ${searchForm.end}${searchForm.unit}`,
        payload: {
          versionIds: [...selectedVersionIds.value],
          regionIds: [...selectedRegionIds.value],
          startHz,
          endHz,
        },
      })
    }
  } finally {
    searching.value = false
  }
}

watch(
  selectedVersionIds,
  () => {
    void loadRegions()
  },
  { deep: true },
)

onMounted(async () => {
  loadingMeta.value = true
  versions.value = await api.getVersions()

  if (versions.value.length > 0) {
    selectedVersionIds.value = [versions.value[0].id]
  }

  await loadRegions()

  if (regions.value.length > 0) {
    selectedRegionIds.value = [regions.value[0].id]
  }

  const preloaded = queryStore.consumeFrequencyPayload()

  if (preloaded) {
    selectedVersionIds.value = [...preloaded.versionIds]
    await loadRegions()

    const valid = new Set(regions.value.map((item) => item.id))
    selectedRegionIds.value = preloaded.regionIds.filter((id) => valid.has(id))

    if (selectedRegionIds.value.length === 0 && regions.value.length > 0) {
      selectedRegionIds.value = [regions.value[0].id]
    }

    searchForm.unit = inferUnit(preloaded.startHz, preloaded.endHz)
    searchForm.start = fromHz(preloaded.startHz, searchForm.unit)
    searchForm.end = fromHz(preloaded.endHz, searchForm.unit)

    await searchByFrequency(false)
  }

  loadingMeta.value = false
})
</script>

<template>
  <div class="flex h-full min-h-0 flex-col gap-4">
    <section class="rounded-2xl border border-sky-200/70 bg-white/80 p-4">
      <h1 class="page-title text-xl md:text-2xl">频率检索</h1>
      <p class="page-subtitle mt-2">先选择法规版本和分区，再进行后续检索。所有查询底层统一使用 Hz。</p>

      <el-skeleton :loading="loadingMeta" animated :rows="2">
        <div class="mt-4 grid gap-3 md:grid-cols-2">
          <el-select
            v-model="selectedVersionIds"
            multiple
            collapse-tags
            collapse-tags-tooltip
            placeholder="请选择法规版本（可多选）"
          >
            <el-option
              v-for="item in versions"
              :key="item.id"
              :label="`${item.name} / 生效 ${item.effectiveDate}`"
              :value="item.id"
            />
          </el-select>

          <el-select
            v-model="selectedRegionIds"
            multiple
            collapse-tags
            collapse-tags-tooltip
            placeholder="请选择分区（可多选）"
            :disabled="selectedVersionIds.length === 0"
          >
            <el-option
              v-for="item in regions"
              :key="item.id"
              :label="getRegionOptionLabel(item)"
              :value="item.id"
            />
          </el-select>
        </div>
      </el-skeleton>
    </section>

    <section class="min-h-0 flex-1 rounded-2xl border border-sky-200/70 bg-white/80 p-4">
      <el-tabs v-model="activeTab" class="frequency-tabs h-full">
        <el-tab-pane label="按频率检索" name="by-frequency">
          <div class="custom-scrollbar min-h-0 h-full overflow-auto pr-1">
            <div class="mb-4 grid gap-3 rounded-2xl border border-sky-200/70 bg-sky-50/60 p-3 lg:grid-cols-[1fr_1fr_140px_120px]">
              <el-input-number
                v-model="searchForm.start"
                :min="0"
                :precision="3"
                :step="1"
                controls-position="right"
                class="w-full"
                placeholder="起始频率"
              />

              <el-input-number
                v-model="searchForm.end"
                :min="0"
                :precision="3"
                :step="1"
                controls-position="right"
                class="w-full"
                placeholder="终止频率"
              />

              <el-select v-model="searchForm.unit">
                <el-option v-for="unit in unitOptions" :key="unit" :label="unit" :value="unit" />
              </el-select>

              <el-button type="primary" :loading="searching" @click="searchByFrequency()">
                <el-icon class="mr-1"><Search /></el-icon>
                搜索
              </el-button>
            </div>

            <p class="mb-3 text-xs text-slate-500">
              检索结果按“版本 + 分区”分列展示。卡片按统一频率段行对齐，支持横向和纵向滚动。
            </p>

            <FrequencyResultGrid
              v-if="result && result.columns.length > 0"
              :columns="result.columns"
              :footnotes="result.footnotes"
            />

            <el-empty v-else-if="result" description="当前筛选条件下未检索到数据" />
          </div>
        </el-tab-pane>

        <el-tab-pane label="其他子功能（预留）" name="reserved">
          <div class="custom-scrollbar min-h-0 h-full overflow-auto pr-1">
            <div class="rounded-2xl border border-dashed border-sky-300/70 bg-sky-50/60 p-8 text-center text-slate-600">
              已预留子功能选项卡位置，后续可扩展更多频率相关检索模式。
            </div>
          </div>
        </el-tab-pane>
      </el-tabs>
    </section>
  </div>
</template>

<style scoped>
.frequency-tabs :deep(.el-tabs__content) {
  height: calc(100% - 40px);
}

.frequency-tabs :deep(.el-tab-pane) {
  height: 100%;
}
</style>

