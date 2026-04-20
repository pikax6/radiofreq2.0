<script setup lang="ts">
const props = withDefaults(
  defineProps<{
    showText?: boolean
  }>(),
  {
    showText: true,
  },
)
</script>

<template>
  <div class="flex items-center gap-3">
    <div class="relative h-11 w-11 rounded-xl border border-sky-300/70 bg-sky-100/70 p-2 shadow-glow">
      <svg viewBox="0 0 64 64" class="h-full w-full">
        <defs>
          <linearGradient id="logoGrad" x1="0" y1="0" x2="1" y2="1">
            <stop offset="0%" stop-color="#8be4ff" />
            <stop offset="100%" stop-color="#12accf" />
          </linearGradient>
        </defs>
        <circle cx="32" cy="32" r="5" fill="url(#logoGrad)" />
        <path d="M21 32a11 11 0 0 1 11-11" fill="none" stroke="url(#logoGrad)" stroke-width="3" stroke-linecap="round" />
        <path d="M21 32a11 11 0 0 0 11 11" fill="none" stroke="url(#logoGrad)" stroke-width="3" stroke-linecap="round" />
        <path d="M13 32a19 19 0 0 1 19-19" fill="none" stroke="url(#logoGrad)" stroke-width="3" stroke-linecap="round" />
        <path d="M13 32a19 19 0 0 0 19 19" fill="none" stroke="url(#logoGrad)" stroke-width="3" stroke-linecap="round" />
        <path d="M43 32h10" stroke="url(#logoGrad)" stroke-width="3" stroke-linecap="round" />
      </svg>
    </div>
    <div v-if="props.showText" class="min-w-0">
      <p class="m-0 text-xs uppercase tracking-[0.26em] text-sky-700/80">Radio Spectrum</p>
      <p class="m-0 font-display text-base tracking-[0.08em] text-slate-900">无线电数据查询服务</p>
    </div>
  </div>
</template>

