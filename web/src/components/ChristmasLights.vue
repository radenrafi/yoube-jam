<script setup lang="ts">
// A string of Christmas lights: a drooping wire with a bulb in every dip.
// Colours cycle red, green, gold, warm white; each colour is one group that
// follows its own band of the host's audio (festive.ts writes --b0..--b3 and
// data-live on the root, outside Vue). Without levels the CSS chase runs.
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { attachLights, detachLights } from '../composables/festive'

const root = ref<HTMLElement | null>(null)
const w = ref(0)
let ro: ResizeObserver | null = null

onMounted(() => {
  const el = root.value!
  w.value = el.clientWidth
  ro = new ResizeObserver(([e]) => (w.value = Math.round(e.contentRect.width)))
  ro.observe(el)
  attachLights(el)
})
onBeforeUnmount(() => {
  ro?.disconnect()
  if (root.value) detachLights(root.value)
})

const n = computed(() => Math.max(8, Math.min(28, Math.floor(w.value / 36))))
const step = computed(() => w.value / n.value)
const wire = computed(() => {
  let d = 'M0 3'
  for (let i = 0; i < n.value; i++) {
    const x0 = i * step.value
    d += ` Q${(x0 + step.value / 2).toFixed(1)} 13 ${(x0 + step.value).toFixed(1)} 3`
  }
  return d
})
const bulbs = computed(() =>
  Array.from({ length: n.value }, (_, i) => ({ x: i * step.value + step.value / 2 - 4, g: i % 4 })),
)
</script>

<template>
  <div ref="root" class="xmas-lights pointer-events-none h-6" aria-hidden="true">
    <svg v-if="w" class="absolute inset-x-0 top-0 h-4 overflow-visible" :width="w" height="16">
      <path :d="wire" fill="none" stroke="rgb(28 72 44)" stroke-width="1.3" stroke-linecap="round" />
    </svg>
    <span
      v-for="(b, i) in bulbs"
      :key="i"
      class="xmas-bulb"
      :data-g="b.g"
      :style="{ left: `${b.x}px`, '--g': b.g }"
    />
  </div>
</template>
