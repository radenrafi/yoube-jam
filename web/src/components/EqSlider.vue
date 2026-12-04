<script setup lang="ts">
// Vertical EQ band: fill grows from the 0 dB line, glass knob.
import { computed, ref } from 'vue'

const props = defineProps<{ value: number; min: number; max: number; step: number; disabled?: boolean; label: string }>()
const emit = defineEmits<{ input: [v: number] }>()

const track = ref<HTMLDivElement>()
const active = ref(false)
const span = computed(() => props.max - props.min)
const pos = (v: number) => ((v - props.min) / span.value) * 100 // % from bottom
const zero = computed(() => pos(0))
const at = computed(() => pos(props.value))

function clamp(v: number) {
  const s = Math.round(v / props.step) * props.step
  return Math.min(props.max, Math.max(props.min, Number(s.toFixed(2))))
}
function fromPointer(e: PointerEvent) {
  const r = track.value!.getBoundingClientRect()
  const ratio = 1 - (e.clientY - r.top) / r.height
  const v = clamp(props.min + ratio * span.value)
  if (v !== props.value) emit('input', v)
}
function down(e: PointerEvent) {
  if (props.disabled) return
  active.value = true
  ;(e.currentTarget as HTMLElement).setPointerCapture(e.pointerId)
  fromPointer(e)
}
function move(e: PointerEvent) {
  if (active.value) fromPointer(e)
}
function up() {
  active.value = false
}
function key(e: KeyboardEvent) {
  if (props.disabled) return
  const big = props.step * 6
  const map: Record<string, number> = {
    ArrowUp: props.step,
    ArrowRight: props.step,
    ArrowDown: -props.step,
    ArrowLeft: -props.step,
    PageUp: big,
    PageDown: -big,
  }
  let v: number | null = null
  if (e.key in map) v = props.value + map[e.key]
  else if (e.key === 'Home') v = props.min
  else if (e.key === 'End') v = props.max
  if (v === null) return
  e.preventDefault()
  emit('input', clamp(v))
}
</script>

<template>
  <div
    ref="track"
    role="slider"
    :tabindex="disabled ? -1 : 0"
    :aria-label="label"
    aria-orientation="vertical"
    :aria-valuemin="min"
    :aria-valuemax="max"
    :aria-valuenow="value"
    :aria-valuetext="`${value > 0 ? '+' : ''}${value} dB`"
    :aria-disabled="disabled || undefined"
    class="group relative h-36 w-8 touch-none select-none rounded-full"
    :class="disabled ? 'cursor-not-allowed opacity-45' : 'cursor-ns-resize'"
    @pointerdown="down"
    @pointermove="move"
    @pointerup="up"
    @pointercancel="up"
    @keydown="key"
  >
    <div class="absolute inset-y-0 left-1/2 w-1.5 -translate-x-1/2 rounded-full bg-white/[0.14]" />
    <div class="absolute left-1/2 h-px w-3 -translate-x-1/2 bg-white/30" :style="{ bottom: zero + '%' }" />
    <div
      class="absolute left-1/2 w-1.5 -translate-x-1/2 rounded-full bg-accent"
      :style="{ bottom: Math.min(zero, at) + '%', height: Math.abs(at - zero) + '%' }"
    />
    <div
      class="absolute left-1/2 h-5 w-5 -translate-x-1/2 translate-y-1/2 rounded-full bg-white shadow-[0_2px_8px_rgb(0_0_0/0.35)] transition-transform duration-200 ease-drop"
      :class="active ? 'scale-125' : 'group-hover:scale-110'"
      :style="{ bottom: at + '%' }"
    />
  </div>
</template>
