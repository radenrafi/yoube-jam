<script setup lang="ts">
// DJ mixer EQ knob: 0 dB sits at 12 o'clock, cuts sweep left, boosts right
// (each half scaled to its own range, like a real mixer). Drag up/right to
// raise, double-click to centre. A kill button under it silences the band.
import { computed, ref } from 'vue'

const props = defineProps<{
  value: number
  min: number // negative
  max: number // positive
  killed: boolean
  disabled?: boolean
  label: string
}>()
const emit = defineEmits<{ input: [v: number]; kill: [on: boolean] }>()

const SWEEP = 135 // degrees each side of 12 o'clock
const STEP = 0.5
const DRAG_PX = 180 // pointer travel for the full sweep (centre to end = half)
const DETENT = 0.05 // |t| that snaps back to 0 dB while dragging

// t in -1..1, 0 = 0 dB
const toT = (v: number) => (v <= 0 ? -v / props.min : v / props.max)
const fromT = (t: number) => (t <= 0 ? -t * props.min : t * props.max)
function clamp(v: number) {
  const s = Math.round(v / STEP) * STEP
  return Math.min(props.max, Math.max(props.min, s)) || 0 // no -0
}

const t = computed(() => toT(props.value))
const angle = computed(() => t.value * SWEEP)

// --- arcs (0 deg = 12 o'clock, clockwise) ---
const R = 31
const C = 36
function pt(deg: number) {
  const a = ((deg - 90) * Math.PI) / 180
  return `${(C + R * Math.cos(a)).toFixed(2)} ${(C + R * Math.sin(a)).toFixed(2)}`
}
function arc(a0: number, a1: number) {
  if (a0 > a1) [a0, a1] = [a1, a0]
  return `M ${pt(a0)} A ${R} ${R} 0 ${a1 - a0 > 180 ? 1 : 0} 1 ${pt(a1)}`
}
const track = arc(-SWEEP, SWEEP)
const fill = computed(() => (Math.abs(angle.value) < 0.5 ? '' : arc(0, angle.value)))

// --- pointer ---
const dragging = ref(false)
let start = { x: 0, y: 0, t: 0 }
let lastTap = 0 // double tap = back to 0 dB (dblclick is unreliable on touch)
let moved = false
function down(e: PointerEvent) {
  if (props.disabled || e.button !== 0) return
  if (Date.now() - lastTap < 320) {
    lastTap = 0
    set(0)
    return
  }
  dragging.value = true
  moved = false
  start = { x: e.clientX, y: e.clientY, t: t.value }
  ;(e.currentTarget as HTMLElement).setPointerCapture(e.pointerId)
}
function move(e: PointerEvent) {
  if (!dragging.value) return
  if (Math.abs(e.clientY - start.y) + Math.abs(e.clientX - start.x) > 4) moved = true
  let nt = start.t + ((start.y - e.clientY + (e.clientX - start.x)) / DRAG_PX) * 2
  nt = Math.max(-1, Math.min(1, nt))
  if (Math.abs(nt) < DETENT) nt = 0
  set(fromT(nt))
}
function up() {
  if (dragging.value && !moved) lastTap = Date.now()
  dragging.value = false
}
function set(v: number) {
  const c = clamp(v)
  if (c !== props.value) emit('input', c)
}
function wheel(e: WheelEvent) {
  if (props.disabled) return
  e.preventDefault()
  set(props.value + (e.deltaY < 0 ? STEP : -STEP) * (e.shiftKey ? 4 : 1))
}
function key(e: KeyboardEvent) {
  if (props.disabled) return
  const big = STEP * 6
  const map: Record<string, number> = {
    ArrowUp: STEP,
    ArrowRight: STEP,
    ArrowDown: -STEP,
    ArrowLeft: -STEP,
    PageUp: big,
    PageDown: -big,
  }
  let v: number | null = null
  if (e.key in map) v = props.value + map[e.key] * (e.shiftKey ? 4 : 1)
  else if (e.key === 'Home') v = props.min
  else if (e.key === 'End') v = props.max
  else if (e.key === '0') v = 0
  if (v === null) return
  e.preventDefault()
  set(v)
}

const fmt = (v: number) => (v > 0 ? `+${v}` : v < 0 ? `−${-v}` : '0')
const valueText = computed(() => (props.killed ? `kill, ${fmt(props.value)} dB` : `${fmt(props.value)} dB`))
</script>

<template>
  <div class="flex flex-col items-center gap-2" :class="{ 'opacity-45': disabled }">
    <span
      class="h-4 text-[12px] font-medium tabular-nums transition-colors"
      :class="killed ? 'text-accent' : value ? 'text-fg' : 'text-muted'"
      aria-hidden="true"
    >
      {{ killed ? 'Kill' : `${fmt(value)} dB` }}
    </span>

    <div
      role="slider"
      :tabindex="disabled ? -1 : 0"
      :aria-label="label"
      :aria-valuemin="min"
      :aria-valuemax="max"
      :aria-valuenow="value"
      :aria-valuetext="valueText"
      :aria-disabled="disabled || undefined"
      class="group relative size-[72px] touch-none select-none rounded-full focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-white/90"
      :class="disabled ? 'cursor-not-allowed' : 'cursor-grab active:cursor-grabbing'"
      @pointerdown="down"
      @pointermove="move"
      @pointerup="up"
      @pointercancel="up"
      @wheel="wheel"
      @keydown="key"
    >
      <svg viewBox="0 0 72 72" class="absolute inset-0 size-full" aria-hidden="true">
        <path :d="track" fill="none" stroke="rgb(255 255 255 / 0.14)" stroke-width="3.5" stroke-linecap="round" />
        <!-- 0 dB detent mark -->
        <line x1="36" y1="0.5" x2="36" y2="3.5" stroke="rgb(255 255 255 / 0.4)" stroke-width="1.5" stroke-linecap="round" />
        <path
          v-if="fill"
          :d="fill"
          fill="none"
          stroke="currentColor"
          stroke-width="3.5"
          stroke-linecap="round"
          class="text-accent transition-opacity duration-200"
          :class="{ 'opacity-30': killed }"
        />
      </svg>
      <!-- knob cap -->
      <div
        class="absolute inset-[11px] rounded-full bg-[linear-gradient(180deg,rgb(255_255_255/0.17),rgb(255_255_255/0.05))] shadow-[inset_0_1px_0_rgb(255_255_255/0.28),inset_0_0_0_0.5px_rgb(255_255_255/0.14),0_8px_16px_-6px_rgb(0_0_0/0.6)] transition-transform duration-200 ease-drop"
        :class="dragging ? 'scale-[1.04]' : 'group-hover:scale-[1.02]'"
      >
        <div
          class="absolute inset-0"
          :class="dragging ? '' : 'transition-transform duration-200 ease-drop'"
          :style="{ transform: `rotate(${angle}deg)` }"
        >
          <span
            class="absolute left-1/2 top-[5px] h-[13px] w-[3px] -translate-x-1/2 rounded-full transition-colors"
            :class="killed ? 'bg-white/35' : 'bg-white'"
          />
        </div>
      </div>
    </div>

    <span class="text-[13px] font-medium text-muted">{{ label }}</span>

    <button
      type="button"
      class="press h-11 min-w-[72px] rounded-full px-4 text-[13px] font-semibold disabled:cursor-not-allowed"
      :class="
        killed
          ? 'bg-accent-fill text-accent-fg shadow-[inset_0_1px_0_rgb(255_255_255/0.3)]'
          : 'fill-glass text-muted hover:text-fg'
      "
      :aria-pressed="killed"
      :aria-label="`Kill ${label}`"
      :disabled="disabled"
      @click="emit('kill', !killed)"
    >
      Kill
    </button>
  </div>
</template>
