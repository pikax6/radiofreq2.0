<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import type { ComponentPublicInstance } from 'vue'
import type { FrequencyAllocationCard, FrequencySearchColumn } from '@/types/domain'
import { formatFrequencyRange } from '@/utils/frequency'

interface CardPlacement {
  kind: 'card'
  key: string
  columnIndex: number
  startIndex: number
  endIndex: number
  rowSpan: number
  joinsPrevious: boolean
  card: FrequencyAllocationCard
}

interface GapPlacement {
  kind: 'gap'
  key: string
  startIndex: number
  endIndex: number
  rowSpan: number
}

type ColumnItem = CardPlacement | GapPlacement

interface ColumnLayout {
  column: FrequencySearchColumn
  columnIndex: number
  cards: CardPlacement[]
  items: ColumnItem[]
}

interface PositionedCardPlacement extends CardPlacement {
  top: number
  height: number
}

interface PositionedGapPlacement extends GapPlacement {
  top: number
  height: number
}

type PositionedColumnItem = PositionedCardPlacement | PositionedGapPlacement

interface RenderColumn {
  column: FrequencySearchColumn
  columnIndex: number
  items: PositionedColumnItem[]
}

const props = defineProps<{
  columns: FrequencySearchColumn[]
  footnotes: Record<string, Record<string, string>>
}>()

const dialogVisible = ref(false)
const activeFootnoteId = ref('')
const activeFootnoteVersionId = ref('')
const measuredHeights = ref<Record<string, number>>({})
const mainScrollRef = ref<HTMLElement | null>(null)
const bottomScrollRef = ref<HTMLElement | null>(null)
const hasHorizontalOverflow = ref(false)

const baseSegmentHeight = 28
const columnMinWidth = 340

let resizeObserver: ResizeObserver | null = null
let horizontalResizeObserver: ResizeObserver | null = null
const measureElements = new Map<string, HTMLElement>()
let syncingFromMain = false
let syncingFromBottom = false

const boundaries = computed<number[]>(() => {
  const set = new Set<number>()

  for (const column of props.columns) {
    for (const card of column.cards) {
      set.add(card.startHz)
      set.add(card.endHz)
    }
  }

  return Array.from(set).sort((a, b) => a - b)
})

const boundaryIndex = computed(() => {
  const map = new Map<number, number>()

  for (const [index, boundary] of boundaries.value.entries()) {
    map.set(boundary, index)
  }

  return map
})

const segmentCount = computed<number>(() => Math.max(boundaries.value.length - 1, 0))

const columnLayouts = computed<ColumnLayout[]>(() => {
  if (segmentCount.value <= 0) {
    return props.columns.map((column, columnIndex) => ({
      column,
      columnIndex,
      cards: [],
      items: [],
    }))
  }

  return props.columns.map((column, columnIndex) => {
    const cards: CardPlacement[] = []
    const sortedCards = [...column.cards].sort(
      (a, b) => a.startHz - b.startHz || a.endHz - b.endHz || a.id.localeCompare(b.id),
    )

    let previousEndIndex: number | null = null

    for (const card of sortedCards) {
      const startIndex = boundaryIndex.value.get(card.startHz)
      const endIndex = boundaryIndex.value.get(card.endHz)

      if (startIndex === undefined || endIndex === undefined || endIndex <= startIndex) {
        continue
      }

      cards.push({
        kind: 'card',
        key: `${column.columnId}:${card.id}:${startIndex}-${endIndex}`,
        columnIndex,
        startIndex,
        endIndex,
        rowSpan: endIndex - startIndex,
        joinsPrevious: previousEndIndex === startIndex,
        card,
      })

      previousEndIndex = endIndex
    }

    const items: ColumnItem[] = []
    let cursor = 0

    for (const card of cards) {
      if (card.startIndex > cursor) {
        items.push({
          kind: 'gap',
          key: `${column.columnId}:gap:${cursor}-${card.startIndex}`,
          startIndex: cursor,
          endIndex: card.startIndex,
          rowSpan: card.startIndex - cursor,
        })
      }

      items.push(card)
      cursor = Math.max(cursor, card.endIndex)
    }

    if (cursor < segmentCount.value) {
      items.push({
        kind: 'gap',
        key: `${column.columnId}:gap:${cursor}-${segmentCount.value}`,
        startIndex: cursor,
        endIndex: segmentCount.value,
        rowSpan: segmentCount.value - cursor,
      })
    }

    return {
      column,
      columnIndex,
      cards,
      items,
    }
  })
})

const allCards = computed<CardPlacement[]>(() => columnLayouts.value.flatMap((column) => column.cards))

const hasMeasuredAllCards = computed<boolean>(() => {
  return allCards.value.every((card) => measuredHeights.value[card.key] !== undefined)
})

const segmentHeights = computed<number[]>(() => {
  if (segmentCount.value <= 0) {
    return []
  }

  const heights = Array.from({ length: segmentCount.value }, () => baseSegmentHeight)
  const cards = [...allCards.value].sort(
    (a, b) => a.rowSpan - b.rowSpan || a.startIndex - b.startIndex || a.columnIndex - b.columnIndex,
  )

  for (const card of cards) {
    const requiredHeight = Math.max(measuredHeights.value[card.key] ?? 0, card.rowSpan * baseSegmentHeight)
    let currentHeight = 0

    for (let index = card.startIndex; index < card.endIndex; index += 1) {
      currentHeight += heights[index]
    }

    if (currentHeight >= requiredHeight) {
      continue
    }

    const increment = (requiredHeight - currentHeight) / card.rowSpan

    for (let index = card.startIndex; index < card.endIndex; index += 1) {
      heights[index] += increment
    }
  }

  return heights.map((height) => Math.ceil(height))
})

const boundaryOffsets = computed<number[]>(() => {
  const offsets = [0]
  let total = 0

  for (const height of segmentHeights.value) {
    total += height
    offsets.push(total)
  }

  return offsets
})

const totalHeight = computed<number>(() => boundaryOffsets.value[boundaryOffsets.value.length - 1] ?? 0)

const renderedColumns = computed<RenderColumn[]>(() => {
  return columnLayouts.value.map((column) => ({
    column: column.column,
    columnIndex: column.columnIndex,
    items: column.items.map((item) => ({
      ...item,
      top: boundaryOffsets.value[item.startIndex] ?? 0,
      height: (boundaryOffsets.value[item.endIndex] ?? 0) - (boundaryOffsets.value[item.startIndex] ?? 0),
    })),
  }))
})

const guideOffsets = computed<number[]>(() => {
  return boundaryOffsets.value.slice(1, -1)
})

const gridStyle = computed<Record<string, string>>(() => ({
  gridTemplateColumns: `repeat(${Math.max(props.columns.length, 1)}, minmax(${columnMinWidth}px, 1fr))`,
}))

const contentMinWidth = computed<number>(() => Math.max(props.columns.length, 1) * columnMinWidth)

const contentStyle = computed<Record<string, string>>(() => ({
  minWidth: `${contentMinWidth.value}px`,
}))

const bottomScrollbarTrackStyle = computed<Record<string, string>>(() => ({
  width: `${contentMinWidth.value}px`,
  height: '1px',
}))

const activeFootnoteContent = computed(() => {
  if (!activeFootnoteVersionId.value || !activeFootnoteId.value) {
    return '暂无脚注内容。'
  }

  return props.footnotes[activeFootnoteVersionId.value]?.[activeFootnoteId.value] ?? '暂无脚注内容。'
})

watch(
  allCards,
  (cards) => {
    const keys = new Set(cards.map((card) => card.key))
    const nextHeights: Record<string, number> = {}

    for (const [key, height] of Object.entries(measuredHeights.value)) {
      if (keys.has(key)) {
        nextHeights[key] = height
      }
    }

    measuredHeights.value = nextHeights

    for (const [key, element] of measureElements.entries()) {
      if (!keys.has(key)) {
        resizeObserver?.unobserve(element)
        measureElements.delete(key)
      }
    }
  },
  { immediate: true },
)

watch(hasHorizontalOverflow, (visible) => {
  if (!visible) {
    return
  }

  void nextTick(() => {
    syncBottomScrollPosition()
  })
})

watch(
  () => props.columns.length,
  () => {
    void nextTick(() => {
      updateHorizontalOverflowState()
      syncBottomScrollPosition()
    })
  },
)

function openFootnote(versionId: string, footnoteId: string): void {
  activeFootnoteVersionId.value = versionId
  activeFootnoteId.value = footnoteId
  dialogVisible.value = true
}

function isCardItem(item: PositionedColumnItem): item is PositionedCardPlacement {
  return item.kind === 'card'
}

function getCardClasses(columnIndex: number, joinsPrevious: boolean): string[] {
  return [
    'border-b border-r border-black bg-white',
    columnIndex === 0 ? 'border-l' : 'border-l-0',
    joinsPrevious ? 'border-t-0' : 'border-t',
  ]
}

function updateMeasuredHeight(cardKey: string, height: number): void {
  if (!height || measuredHeights.value[cardKey] === height) {
    return
  }

  measuredHeights.value = {
    ...measuredHeights.value,
    [cardKey]: height,
  }
}

function updateHorizontalOverflowState(): void {
  const main = mainScrollRef.value

  if (!main) {
    hasHorizontalOverflow.value = false
    return
  }

  hasHorizontalOverflow.value = contentMinWidth.value > main.clientWidth + 1
}

function syncBottomScrollPosition(): void {
  const main = mainScrollRef.value
  const bottom = bottomScrollRef.value

  if (!main || !bottom) {
    return
  }

  syncingFromMain = true
  bottom.scrollLeft = main.scrollLeft
  syncingFromMain = false
}

function onMainScroll(): void {
  if (syncingFromBottom) {
    return
  }

  syncBottomScrollPosition()
}

function onBottomScroll(): void {
  if (syncingFromMain) {
    return
  }

  const main = mainScrollRef.value
  const bottom = bottomScrollRef.value

  if (!main || !bottom) {
    return
  }

  syncingFromBottom = true
  main.scrollLeft = bottom.scrollLeft
  syncingFromBottom = false
}

function setMeasureCardRef(cardKey: string, element: Element | ComponentPublicInstance | null): void {
  const htmlElement = element instanceof HTMLElement ? element : null
  const current = measureElements.get(cardKey)

  if (current === htmlElement) {
    return
  }

  if (current) {
    resizeObserver?.unobserve(current)
    measureElements.delete(cardKey)
  }

  if (!htmlElement) {
    return
  }

  htmlElement.dataset.cardKey = cardKey
  measureElements.set(cardKey, htmlElement)
  resizeObserver?.observe(htmlElement)
  updateMeasuredHeight(cardKey, Math.ceil(htmlElement.getBoundingClientRect().height))
}

onMounted(() => {
  resizeObserver = new ResizeObserver((entries) => {
    for (const entry of entries) {
      const cardKey = (entry.target as HTMLElement).dataset.cardKey

      if (!cardKey) {
        continue
      }

      updateMeasuredHeight(cardKey, Math.ceil(entry.contentRect.height))
    }
  })

  for (const [cardKey, element] of measureElements.entries()) {
    element.dataset.cardKey = cardKey
    resizeObserver.observe(element)
    updateMeasuredHeight(cardKey, Math.ceil(element.getBoundingClientRect().height))
  }

  horizontalResizeObserver = new ResizeObserver(() => {
    updateHorizontalOverflowState()
    syncBottomScrollPosition()
  })

  if (mainScrollRef.value) {
    horizontalResizeObserver.observe(mainScrollRef.value)

    const content = mainScrollRef.value.firstElementChild
    if (content instanceof HTMLElement) {
      horizontalResizeObserver.observe(content)
    }
  }

  window.addEventListener('resize', updateHorizontalOverflowState, { passive: true })

  void nextTick(() => {
    updateHorizontalOverflowState()
    syncBottomScrollPosition()
  })
})

onBeforeUnmount(() => {
  resizeObserver?.disconnect()
  resizeObserver = null
  horizontalResizeObserver?.disconnect()
  horizontalResizeObserver = null
  measureElements.clear()
  window.removeEventListener('resize', updateHorizontalOverflowState)
})
</script>

<template>
  <div class="rounded-2xl border border-sky-200/70 bg-white/80 p-3">
    <div
      v-if="!columns.length || !allCards.length"
      class="rounded-xl border border-dashed border-sky-200/70 bg-white/70 px-4 py-12 text-center text-sm text-slate-400"
    >
      暂无频率分配结果。
    </div>

    <template v-else>
      <div ref="mainScrollRef" class="custom-scrollbar overflow-auto" @scroll="onMainScroll">
        <div class="relative" :style="contentStyle">
          <div class="grid" :style="gridStyle">
            <div
              v-for="column in columns"
              :key="column.columnId"
              class="sticky top-0 z-20 border border-sky-200/70 bg-sky-100 px-4 py-3 text-left text-sm font-semibold text-slate-800"
            >
              {{ column.label }}
            </div>
          </div>

          <div class="relative">
            <div class="pointer-events-none absolute inset-x-0 top-0 z-0" :style="{ height: `${totalHeight}px` }">
              <div
                v-for="offset in guideOffsets"
                :key="`guide-${offset}`"
                class="absolute inset-x-0 border-t border-slate-200/70"
                :style="{ top: `${offset}px` }"
              />
            </div>

            <div
              class="grid transition-opacity duration-150"
              :class="hasMeasuredAllCards ? 'opacity-100' : 'opacity-0'"
              :style="gridStyle"
            >
              <section
                v-for="column in renderedColumns"
                :key="column.column.columnId"
                class="relative"
                :style="{ height: `${totalHeight}px` }"
              >
                <template v-for="item in column.items" :key="item.key">
                  <article
                    v-if="isCardItem(item)"
                    class="absolute inset-x-0 overflow-hidden"
                    :class="getCardClasses(item.columnIndex, item.joinsPrevious)"
                    :style="{ top: `${item.top}px`, height: `${item.height}px` }"
                  >
                    <div class="flex h-full flex-col p-3">
                      <header class="border-b border-slate-300 pb-2">
                        <p class="m-0 text-sm font-semibold text-slate-900">
                          {{ formatFrequencyRange(item.card.startHz, item.card.endHz) }}
                        </p>
                      </header>

                      <section class="mt-3">
                        <p class="m-0 text-xs font-medium tracking-wide text-slate-500">主要业务</p>
                        <div class="mt-2 space-y-2">
                          <div
                            v-for="(service, index) in item.card.primaryServices"
                            :key="`primary-${item.card.id}-${index}`"
                            class="break-words leading-relaxed text-slate-800"
                          >
                            <span>{{ service.name }}</span>
                            <button
                              v-for="footnoteId in service.footnoteIds"
                              :key="`primary-${item.card.id}-${footnoteId}`"
                              type="button"
                              class="ml-1 rounded border border-slate-400 px-1 text-xs text-slate-700 hover:bg-slate-100"
                              @click="openFootnote(column.column.versionId, footnoteId)"
                            >
                              {{ footnoteId }}
                            </button>
                          </div>
                          <p v-if="!item.card.primaryServices.length" class="m-0 text-xs text-slate-400">无</p>
                        </div>
                      </section>

                      <section class="mt-3">
                        <p class="m-0 text-xs font-medium tracking-wide text-slate-500">次要业务</p>
                        <div class="mt-2 space-y-2">
                          <div
                            v-for="(service, index) in item.card.secondaryServices"
                            :key="`secondary-${item.card.id}-${index}`"
                            class="break-words leading-relaxed text-slate-700"
                          >
                            <span>{{ service.name }}</span>
                            <button
                              v-for="footnoteId in service.footnoteIds"
                              :key="`secondary-${item.card.id}-${footnoteId}`"
                              type="button"
                              class="ml-1 rounded border border-slate-400 px-1 text-xs text-slate-700 hover:bg-slate-100"
                              @click="openFootnote(column.column.versionId, footnoteId)"
                            >
                              {{ footnoteId }}
                            </button>
                          </div>
                          <p v-if="!item.card.secondaryServices.length" class="m-0 text-xs text-slate-400">无</p>
                        </div>
                      </section>

                      <section class="mt-3 border-t border-slate-300 pt-2">
                        <p class="m-0 text-xs font-medium tracking-wide text-slate-500">脚注</p>
                        <div class="mt-2 flex flex-wrap gap-2">
                          <button
                            v-for="footnoteId in item.card.standaloneFootnoteIds"
                            :key="`standalone-${item.card.id}-${footnoteId}`"
                            type="button"
                            class="rounded border border-slate-400 px-1 text-xs text-slate-700 hover:bg-slate-100"
                            @click="openFootnote(column.column.versionId, footnoteId)"
                          >
                            {{ footnoteId }}
                          </button>
                          <p v-if="!item.card.standaloneFootnoteIds.length" class="m-0 text-xs text-slate-400">无</p>
                        </div>
                      </section>
                    </div>
                  </article>

                  <div
                    v-else
                    class="absolute inset-x-0 border border-dashed border-slate-300 bg-slate-50/40"
                    :style="{ top: `${item.top}px`, height: `${item.height}px` }"
                  />
                </template>
              </section>
            </div>

            <div class="pointer-events-none invisible absolute left-0 top-0 w-full opacity-0" aria-hidden="true">
              <div class="grid" :style="gridStyle">
                <section
                  v-for="column in columnLayouts"
                  :key="`measure-${column.column.columnId}`"
                  class="relative"
                >
                  <article
                    v-for="card in column.cards"
                    :key="`measure-${card.key}`"
                    :ref="(element) => setMeasureCardRef(card.key, element)"
                    :class="getCardClasses(card.columnIndex, card.joinsPrevious)"
                  >
                    <div class="flex flex-col p-3">
                      <header class="border-b border-slate-300 pb-2">
                        <p class="m-0 text-sm font-semibold text-slate-900">
                          {{ formatFrequencyRange(card.card.startHz, card.card.endHz) }}
                        </p>
                      </header>

                      <section class="mt-3">
                        <p class="m-0 text-xs font-medium tracking-wide text-slate-500">主要业务</p>
                        <div class="mt-2 space-y-2">
                          <div
                            v-for="(service, index) in card.card.primaryServices"
                            :key="`measure-primary-${card.card.id}-${index}`"
                            class="break-words leading-relaxed text-slate-800"
                          >
                            <span>{{ service.name }}</span>
                            <button
                              v-for="footnoteId in service.footnoteIds"
                              :key="`measure-primary-${card.card.id}-${footnoteId}`"
                              type="button"
                              tabindex="-1"
                              class="ml-1 rounded border border-slate-400 px-1 text-xs text-slate-700"
                            >
                              {{ footnoteId }}
                            </button>
                          </div>
                          <p v-if="!card.card.primaryServices.length" class="m-0 text-xs text-slate-400">无</p>
                        </div>
                      </section>

                      <section class="mt-3">
                        <p class="m-0 text-xs font-medium tracking-wide text-slate-500">次要业务</p>
                        <div class="mt-2 space-y-2">
                          <div
                            v-for="(service, index) in card.card.secondaryServices"
                            :key="`measure-secondary-${card.card.id}-${index}`"
                            class="break-words leading-relaxed text-slate-700"
                          >
                            <span>{{ service.name }}</span>
                            <button
                              v-for="footnoteId in service.footnoteIds"
                              :key="`measure-secondary-${card.card.id}-${footnoteId}`"
                              type="button"
                              tabindex="-1"
                              class="ml-1 rounded border border-slate-400 px-1 text-xs text-slate-700"
                            >
                              {{ footnoteId }}
                            </button>
                          </div>
                          <p v-if="!card.card.secondaryServices.length" class="m-0 text-xs text-slate-400">无</p>
                        </div>
                      </section>

                      <section class="mt-3 border-t border-slate-300 pt-2">
                        <p class="m-0 text-xs font-medium tracking-wide text-slate-500">脚注</p>
                        <div class="mt-2 flex flex-wrap gap-2">
                          <button
                            v-for="footnoteId in card.card.standaloneFootnoteIds"
                            :key="`measure-standalone-${card.card.id}-${footnoteId}`"
                            type="button"
                            tabindex="-1"
                            class="rounded border border-slate-400 px-1 text-xs text-slate-700"
                          >
                            {{ footnoteId }}
                          </button>
                          <p v-if="!card.card.standaloneFootnoteIds.length" class="m-0 text-xs text-slate-400">无</p>
                        </div>
                      </section>
                    </div>
                  </article>
                </section>
              </div>
            </div>
          </div>
        </div>
      </div>

      <div
        v-if="hasHorizontalOverflow"
        class="sticky bottom-0 z-30 mt-2 rounded-lg border border-sky-200/70 bg-white/95 p-1 shadow-sm backdrop-blur supports-[backdrop-filter]:bg-white/80"
      >
        <div
          ref="bottomScrollRef"
          class="bottom-horizontal-scroll custom-scrollbar overflow-x-scroll overflow-y-hidden"
          @scroll="onBottomScroll"
        >
          <div :style="bottomScrollbarTrackStyle" />
        </div>
      </div>
    </template>
  </div>

  <el-dialog v-model="dialogVisible" append-to-body align-center width="520px" :title="`脚注 ${activeFootnoteId}（版本 ${activeFootnoteVersionId || '-'}）`">
    <p class="m-0 leading-7 text-slate-700">{{ activeFootnoteContent }}</p>
  </el-dialog>
</template>

<style scoped>
.bottom-horizontal-scroll {
  scrollbar-gutter: stable both-edges;
}

.bottom-horizontal-scroll::-webkit-scrollbar {
  height: 12px;
}
</style>

