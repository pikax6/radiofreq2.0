<script setup lang="ts">
import { Search } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import { computed, onMounted, reactive, ref, watch } from 'vue'
import FrequencyResultGrid from '@/components/frequency/FrequencyResultGrid.vue'
import { api } from '@/services/api'
import { useQueryStore } from '@/stores/query'
import type {
  FrequencyRegion,
  FrequencySearchResponse,
  FrequencyServiceMatchMode,
  RegulationVersion,
} from '@/types/domain'
import { fromHz, toHz, type FrequencyUnit } from '@/utils/frequency'

interface TransferItem {
  key: string
  label: string
}

const queryStore = useQueryStore()

const versions = ref<RegulationVersion[]>([])
const regions = ref<FrequencyRegion[]>([])

const selectedVersionIds = ref<string[]>([])
const selectedRegionIds = ref<string[]>([])

const loadingMeta = ref(false)
const searchingFrequency = ref(false)
const searchingService = ref(false)
const serviceOptionsLoading = ref(false)
const activeTab = ref<'by-frequency' | 'by-service'>('by-frequency')

const searchForm = reactive({
  start: 108,
  end: 137,
  unit: 'MHz' as FrequencyUnit,
})

const frequencyResult = ref<FrequencySearchResponse | null>(null)
const serviceResult = ref<FrequencySearchResponse | null>(null)

const primaryServiceOptions = ref<string[]>([])
const secondaryServiceOptions = ref<string[]>([])
const selectedPrimaryServiceNames = ref<string[]>([])
const selectedSecondaryServiceNames = ref<string[]>([])
const serviceMatchMode = ref<FrequencyServiceMatchMode>('any')

const unitOptions: FrequencyUnit[] = ['kHz', 'MHz', 'GHz']
const matchModeOptions: Array<{ label: string; value: FrequencyServiceMatchMode }> = [
  { label: '包含任何选中项', value: 'any' },
  { label: '包含所有选中项', value: 'all' },
]

const hasMetaSelection = computed(
  () => selectedVersionIds.value.length > 0 && selectedRegionIds.value.length > 0,
)

const hasSelectedServices = computed(
  () => selectedPrimaryServiceNames.value.length > 0 || selectedSecondaryServiceNames.value.length > 0,
)

const versionNameMap = computed(() => {
  return new Map(versions.value.map((item) => [item.id, item.name]))
})

const primaryServiceTransferData = computed<TransferItem[]>(() => {
  return primaryServiceOptions.value.map((name) => ({
    key: name,
    label: name,
  }))
})

const secondaryServiceTransferData = computed<TransferItem[]>(() => {
  return secondaryServiceOptions.value.map((name) => ({
    key: name,
    label: name,
  }))
})

function getRegionOptionLabel(region: FrequencyRegion): string {
  const versionName = versionNameMap.value.get(region.versionId) ?? region.versionId
  return `${versionName} · ${region.name}`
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

function resetServiceFilters(): void {
  primaryServiceOptions.value = []
  secondaryServiceOptions.value = []
  selectedPrimaryServiceNames.value = []
  selectedSecondaryServiceNames.value = []
  serviceResult.value = null
}

async function loadRegions(): Promise<void> {
  if (selectedVersionIds.value.length === 0) {
    regions.value = []
    selectedRegionIds.value = []
    resetServiceFilters()
    return
  }

  regions.value = await api.getRegions(selectedVersionIds.value)
  const validRegionIds = new Set(regions.value.map((item) => item.id))
  selectedRegionIds.value = selectedRegionIds.value.filter((id) => validRegionIds.has(id))

  if (selectedRegionIds.value.length === 0 && regions.value.length > 0) {
    selectedRegionIds.value = [regions.value[0].id]
  }
}

async function loadServiceOptions(): Promise<void> {
  if (!hasMetaSelection.value) {
    resetServiceFilters()
    return
  }

  serviceOptionsLoading.value = true
  try {
    const options = await api.getFrequencyServiceOptions(selectedVersionIds.value, selectedRegionIds.value)

    primaryServiceOptions.value = options.primaryServiceNames
    secondaryServiceOptions.value = options.secondaryServiceNames

    const primarySet = new Set(options.primaryServiceNames)
    selectedPrimaryServiceNames.value = selectedPrimaryServiceNames.value.filter((name) => primarySet.has(name))

    const secondarySet = new Set(options.secondaryServiceNames)
    selectedSecondaryServiceNames.value = selectedSecondaryServiceNames.value.filter((name) => secondarySet.has(name))
  } catch {
    resetServiceFilters()
    ElMessage.error('加载业务选项失败，请稍后重试。')
  } finally {
    serviceOptionsLoading.value = false
  }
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

  searchingFrequency.value = true

  try {
    frequencyResult.value = await api.searchFrequency({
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
    searchingFrequency.value = false
  }
}

async function searchByService(appendHistory = true): Promise<void> {
  if (!hasMetaSelection.value) {
    ElMessage.warning('请先选择法规版本和分区。')
    return
  }

  if (!hasSelectedServices.value) {
    ElMessage.warning('请至少选择一个主要业务或次要业务。')
    return
  }

  searchingService.value = true
  try {
    serviceResult.value = await api.searchFrequencyByService({
      versionIds: selectedVersionIds.value,
      regionIds: selectedRegionIds.value,
      primaryServiceNames: selectedPrimaryServiceNames.value,
      secondaryServiceNames: selectedSecondaryServiceNames.value,
      matchMode: serviceMatchMode.value,
    })

    if (appendHistory) {
      const selectedNames = [...selectedPrimaryServiceNames.value, ...selectedSecondaryServiceNames.value]
      await queryStore.appendHistory({
        type: 'frequency-service',
        title: `按业务检索：${selectedNames.slice(0, 3).join('、')}${selectedNames.length > 3 ? '等' : ''}`,
        payload: {
          versionIds: [...selectedVersionIds.value],
          regionIds: [...selectedRegionIds.value],
          primaryServiceNames: [...selectedPrimaryServiceNames.value],
          secondaryServiceNames: [...selectedSecondaryServiceNames.value],
          matchMode: serviceMatchMode.value,
        },
      })
    }
  } finally {
    searchingService.value = false
  }
}

watch(
  selectedVersionIds,
  () => {
    void loadRegions()
  },
  { deep: true },
)

watch(
  selectedRegionIds,
  () => {
    serviceResult.value = null
    void loadServiceOptions()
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

  const preloaded = queryStore.consumeFrequencyPayload()
  const preloadedService = queryStore.consumeFrequencyServicePayload()

  if (preloaded) {
    selectedVersionIds.value = [...preloaded.versionIds]
    await loadRegions()

    const valid = new Set(regions.value.map((item) => item.id))
    selectedRegionIds.value = preloaded.regionIds.length > 0
      ? preloaded.regionIds.filter((id) => valid.has(id))
      : regions.value.map((item) => item.id)

    if (selectedRegionIds.value.length === 0 && regions.value.length > 0) {
      selectedRegionIds.value = [regions.value[0].id]
    }

    searchForm.unit = inferUnit(preloaded.startHz, preloaded.endHz)
    searchForm.start = fromHz(preloaded.startHz, searchForm.unit)
    searchForm.end = fromHz(preloaded.endHz, searchForm.unit)

    await searchByFrequency(false)
  } else if (preloadedService) {
    activeTab.value = 'by-service'
    selectedVersionIds.value = [...preloadedService.versionIds]
    await loadRegions()

    const valid = new Set(regions.value.map((item) => item.id))
    selectedRegionIds.value = preloadedService.regionIds.filter((id) => valid.has(id))

    if (selectedRegionIds.value.length === 0 && regions.value.length > 0) {
      selectedRegionIds.value = [regions.value[0].id]
    }

    await loadServiceOptions()
    selectedPrimaryServiceNames.value = preloadedService.primaryServiceNames.filter((name) => primaryServiceOptions.value.includes(name))
    selectedSecondaryServiceNames.value = preloadedService.secondaryServiceNames.filter((name) => secondaryServiceOptions.value.includes(name))
    serviceMatchMode.value = preloadedService.matchMode
    await searchByService(false)
  }

  await loadServiceOptions()
  loadingMeta.value = false
})
</script>

<template>
  <div class="flex h-full min-h-0 min-w-0 flex-col gap-4">
    <section class="rounded-2xl border border-sky-200/70 bg-white/80 p-4">
      <h1 class="page-title text-xl md:text-2xl">频率检索</h1>
      <p class="page-subtitle mt-2">先选择法规版本和分区，再进行后续检索。</p>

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

    <section class="min-h-0 min-w-0 flex-1 overflow-x-hidden rounded-2xl border border-sky-200/70 bg-white/80 p-4">
      <el-tabs v-model="activeTab" class="frequency-tabs h-full min-w-0">
        <el-tab-pane label="按频率检索" name="by-frequency">
          <div class="custom-scrollbar min-h-0 min-w-0 h-full overflow-auto pr-1">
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

              <el-button type="primary" :loading="searchingFrequency" @click="searchByFrequency()">
                <el-icon class="mr-1"><Search /></el-icon>
                搜索
              </el-button>
            </div>

            <p class="mb-3 text-xs text-slate-500">
              检索结果按“版本 + 分区”分列展示。按住 Shift 横向滚动。
            </p>

            <FrequencyResultGrid
              v-if="frequencyResult && frequencyResult.columns.length > 0"
              :columns="frequencyResult.columns"
              :footnotes="frequencyResult.footnotes"
            />

            <el-empty v-else-if="frequencyResult" description="当前筛选条件下未检索到数据" />
          </div>
        </el-tab-pane>

        <el-tab-pane label="按业务检索" name="by-service">
          <div class="custom-scrollbar min-h-0 min-w-0 h-full overflow-auto pr-1">
            <div class="mb-4 space-y-4 rounded-2xl border border-sky-200/70 bg-sky-50/60 p-3">
              <div class="grid gap-4 xl:grid-cols-2">
                <div>
                  <p class="mb-2 text-sm font-semibold text-slate-700">主要业务</p>
                  <el-transfer
                    v-model="selectedPrimaryServiceNames"
                    class="service-transfer"
                    filterable
                    :titles="['可选业务', '已选业务']"
                    :button-texts="['移除', '选择']"
                    :data="primaryServiceTransferData"
                    filter-placeholder="输入关键字筛选"
                  />
                </div>

                <div>
                  <p class="mb-2 text-sm font-semibold text-slate-700">次要业务</p>
                  <el-transfer
                    v-model="selectedSecondaryServiceNames"
                    class="service-transfer"
                    filterable
                    :titles="['可选业务', '已选业务']"
                    :button-texts="['移除', '选择']"
                    :data="secondaryServiceTransferData"
                    filter-placeholder="输入关键字筛选"
                  />
                </div>
              </div>

              <div class="grid gap-3 lg:grid-cols-[220px_120px_1fr] lg:items-end">
                <el-select v-model="serviceMatchMode" placeholder="匹配方式">
                  <el-option
                    v-for="option in matchModeOptions"
                    :key="option.value"
                    :label="option.label"
                    :value="option.value"
                  />
                </el-select>

                <el-button type="primary" :loading="searchingService" @click="searchByService">
                  <el-icon class="mr-1"><Search /></el-icon>
                  查询
                </el-button>

                <p class="text-xs leading-6 text-slate-500">
                  包含任何选中项：命中任一已选主要/次要业务即返回。包含所有选中项：需同时包含全部已选主要业务与全部已选次要业务。
                </p>
              </div>
            </div>

            <el-skeleton v-if="serviceOptionsLoading" animated :rows="4" />

            <template v-else>
              <p class="mb-3 text-xs text-slate-500">
                检索结果按“版本 + 分区”分列展示，展示样式与按频率检索一致。
              </p>

              <FrequencyResultGrid
                v-if="serviceResult && serviceResult.columns.length > 0"
                :columns="serviceResult.columns"
                :footnotes="serviceResult.footnotes"
              />

              <el-empty v-else-if="serviceResult" description="当前筛选条件下未检索到数据" />
            </template>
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

.service-transfer :deep(.el-transfer) {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
}

.service-transfer :deep(.el-transfer-panel) {
  width: 100%;
  max-width: 320px;
}

@media (max-width: 900px) {
  .service-transfer :deep(.el-transfer) {
    flex-wrap: wrap;
  }

  .service-transfer :deep(.el-transfer__buttons) {
    width: 100%;
    display: flex;
    justify-content: center;
    margin: 0;
  }
}
</style>



