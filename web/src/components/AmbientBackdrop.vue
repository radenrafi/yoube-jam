<script setup lang="ts">
// The room's colour: the current thumbnail, blurred and saturated behind
// every glass surface. Crossfades when the song changes. While music plays,
// soft fireflies drift over it and glow with the host's audio levels.
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { BANDS, levels, loadVizInfo, showViz, vizAvailable, vizClock } from '../composables/viz'
import { useRoom } from '../stores/room'

defineProps<{ contained?: boolean }>()
const room = useRoom()
const src = computed(() => room.state?.current?.thumb ?? '')

// ---- fireflies ----
const canvas = ref<HTMLCanvasElement | null>(null)
const playing = computed(() => room.state?.status === 'playing')
const wanted = computed(() => showViz.value && vizAvailable.value && playing.value)

const COUNT = 90
const SCALE = 0.5 // canvas pixels per CSS pixel: it is soft by design, and cheap
const FRAME_MS = 1000 / 30
const STALE_MS = 1200 // no frame from the server for this long = treat as silence
const TAU = Math.PI * 2
// One glow colour for every firefly: the cover's dominant colour, so they
// belong to the backdrop behind them. Rose (the idle backdrop) until known.
type RGB = [number, number, number]
const ROSE: RGB = [251, 77, 109]
let target: RGB = ROSE
const glow: RGB = [...ROSE]

interface Fly {
  x: number
  y: number
  a: number // heading
  z: number // depth: size, speed and brightness
  p: number // phase
  b: number // the band this one listens to
}

const flies: Fly[] = Array.from({ length: COUNT }, (_, i) => ({
  x: Math.random(),
  y: Math.random(),
  a: Math.random() * TAU,
  z: 0.3 + Math.random() * 0.7,
  p: Math.random() * TAU,
  b: i % BANDS,
}))

let ctx: CanvasRenderingContext2D | null = null
let sprite: HTMLCanvasElement | null = null
let W = 0
let H = 0
let raf = 0
let last = 0
let t = 0
// eased copies of the raw levels so the glow swells and falls instead of flickering
const eased = new Float32Array(BANDS)
let bass = 0
let lastBass = 0
let kick = 0 // 1 on a kick, decays: the punch on top of the bass swell
let mid = 0
let treble = 0

function buildSprite() {
  const [r, g, b] = glow.map(Math.round)
  sprite ??= Object.assign(document.createElement('canvas'), { width: 64, height: 64 })
  const x = sprite.getContext('2d')!
  x.clearRect(0, 0, 64, 64)
  const gr = x.createRadialGradient(32, 32, 0, 32, 32, 32)
  gr.addColorStop(0, `rgba(${r},${g},${b},1)`)
  gr.addColorStop(0.3, `rgba(${r},${g},${b},0.45)`)
  gr.addColorStop(1, `rgba(${r},${g},${b},0)`)
  x.fillStyle = gr
  x.fillRect(0, 0, 64, 64)
}

// Dominant colour of a thumbnail: saturation-weighted average, lifted so it
// still glows on the dark scrim. i.ytimg.com allows CORS; if reading fails the
// fireflies simply stay rose.
function pickColour(url: string) {
  if (!url) {
    target = ROSE
    return
  }
  const img = new Image()
  img.crossOrigin = 'anonymous'
  img.onload = () => {
    try {
      const c = document.createElement('canvas')
      c.width = c.height = 16
      const x = c.getContext('2d', { willReadFrequently: true })!
      x.drawImage(img, 0, 0, 16, 16)
      const d = x.getImageData(0, 0, 16, 16).data
      let r = 0
      let g = 0
      let b = 0
      let w = 0
      for (let i = 0; i < d.length; i += 4) {
        const mx = Math.max(d[i], d[i + 1], d[i + 2])
        const mn = Math.min(d[i], d[i + 1], d[i + 2])
        const wt = (mx - mn) / 255 + 0.02 // vivid pixels count most
        r += d[i] * wt
        g += d[i + 1] * wt
        b += d[i + 2] * wt
        w += wt
      }
      let col: RGB = [r / w, g / w, b / w]
      const top = Math.max(...col)
      const k = top > 0 ? 235 / top : 1 // brightest channel to ~235
      col = col.map((v) => Math.min(255, v * k)) as RGB
      target = col
    } catch {
      target = ROSE
    }
  }
  img.onerror = () => (target = ROSE)
  img.src = url
}
watch(src, pickColour, { immediate: true })

function resize() {
  const el = canvas.value
  if (!el) return
  const r = el.getBoundingClientRect()
  W = Math.max(2, Math.round(r.width * SCALE))
  H = Math.max(2, Math.round(r.height * SCALE))
  el.width = W
  el.height = H
}

function avg(a: number, b: number) {
  let s = 0
  for (let i = a; i <= b; i++) s += eased[i]
  return s / (b - a + 1)
}

function frame(now: number) {
  raf = requestAnimationFrame(frame)
  if (now - last < FRAME_MS) return
  const dt = Math.min(0.1, (now - last) / 1000)
  last = now
  t += dt
  if (!ctx) return

  const live = now - vizClock.at < STALE_MS
  for (let i = 0; i < BANDS; i++) {
    const target = live ? levels[i] : 0
    eased[i] += (target - eased[i]) * (target > eased[i] ? 0.55 : 0.12)
  }
  bass = avg(0, 1)
  if (bass - lastBass > 0.16) kick = 1
  lastBass = bass
  kick *= 0.88
  mid = avg(2, 4)
  treble = avg(5, 7)

  // ease toward the cover's colour (about a second, like the backdrop's crossfade)
  let moved = false
  for (let i = 0; i < 3; i++) {
    const dlt = target[i] - glow[i]
    if (Math.abs(dlt) > 0.5) {
      glow[i] += dlt * Math.min(1, dt * 3)
      moved = true
    }
  }
  if (moved || !sprite) buildSprite()

  ctx.globalCompositeOperation = 'source-over'
  ctx.clearRect(0, 0, W, H)
  ctx.globalCompositeOperation = 'screen'

  // bass pulse: a wide soft light behind the fireflies that swells with the
  // bass and snaps on each kick
  const strength = bass * 0.5 + kick * 0.3
  if (strength > 0.01) {
    const cx = W / 2
    const cy = H * 0.42
    const rad = Math.min(W, H) * (0.4 + bass * 0.3 + kick * 0.12)
    const [r, g, b] = glow.map(Math.round)
    const gr = ctx.createRadialGradient(cx, cy, 0, cx, cy, rad)
    gr.addColorStop(0, `rgba(${r},${g},${b},${Math.min(0.75, strength)})`)
    gr.addColorStop(0.5, `rgba(${r},${g},${b},${Math.min(0.75, strength) * 0.35})`)
    gr.addColorStop(1, `rgba(${r},${g},${b},0)`)
    ctx.fillStyle = gr
    ctx.fillRect(0, 0, W, H)
  }

  const px = SCALE * 2 * 2.6
  for (const f of flies) {
    // wander: the heading meanders, the mids make them travel a little faster
    f.a += Math.sin(t * 0.7 + f.p * 5) * 2.2 * dt
    const speed = (0.005 + mid * 0.005) * f.z
    f.x += Math.cos(f.a) * speed * dt * 8
    f.y += Math.sin(f.a) * speed * dt * 8
    if (f.x < 0) f.x = 1
    else if (f.x > 1) f.x = 0
    if (f.y < 0) f.y = 1
    else if (f.y > 1) f.y = 0
    // blink on its own rhythm, brightened by its own band
    const blink = (0.5 + 0.5 * Math.sin(t * (0.8 + f.z * 1.4) + f.p * 7)) ** 2
    const alpha = (0.1 + blink * 0.5 + eased[f.b] * 0.9) * f.z
    const r = (2 + f.z * 5 + treble * 7 * f.z) * px * (0.8 + eased[f.b] * 0.8) * 0.5
    ctx.globalAlpha = Math.min(1, alpha)
    ctx.drawImage(sprite!, f.x * W - r, f.y * H - r, r * 2, r * 2)
  }
  ctx.globalAlpha = 1
}

function start() {
  if (raf || !canvas.value) return
  ctx ??= canvas.value.getContext('2d')
  if (!sprite) buildSprite()
  resize()
  last = performance.now()
  raf = requestAnimationFrame(frame)
}
function stop() {
  cancelAnimationFrame(raf)
  raf = 0
}

// Respect reduced motion and hidden tabs; stop drawing entirely when nothing plays.
let reduce: MediaQueryList | null = null
const reduced = ref(false)
const hidden = ref(false)
const onReduce = () => (reduced.value = !!reduce?.matches)
const onVis = () => (hidden.value = document.visibilityState === 'hidden')
const running = computed(() => wanted.value && !reduced.value && !hidden.value)

let stopTimer = 0
watch(
  running,
  (on) => {
    window.clearTimeout(stopTimer)
    if (on) start()
    else {
      // let the canvas fade out (CSS), then stop the loop and clear it
      stopTimer = window.setTimeout(() => {
        stop()
        ctx?.clearRect(0, 0, W, H)
      }, 700)
    }
  },
  { flush: 'post' },
)

onMounted(() => {
  loadVizInfo()
  reduce = window.matchMedia('(prefers-reduced-motion: reduce)')
  onReduce()
  onVis()
  reduce.addEventListener('change', onReduce)
  document.addEventListener('visibilitychange', onVis)
  window.addEventListener('resize', resize)
  if (running.value) start()
})
onBeforeUnmount(() => {
  window.clearTimeout(stopTimer)
  stop()
  reduce?.removeEventListener('change', onReduce)
  document.removeEventListener('visibilitychange', onVis)
  window.removeEventListener('resize', resize)
})
</script>

<template>
  <div
    class="pointer-events-none inset-0 overflow-hidden bg-bg"
    :class="contained ? 'absolute' : 'fixed -z-10'"
    aria-hidden="true"
  >
    <!-- idle room: rose and deep night -->
    <div
      class="absolute inset-0"
      style="
        background:
          radial-gradient(60% 50% at 18% 12%, rgb(225 29 72 / 0.42), transparent 70%),
          radial-gradient(55% 45% at 85% 30%, rgb(30 64 175 / 0.32), transparent 70%),
          radial-gradient(70% 60% at 50% 100%, rgb(190 18 60 / 0.28), transparent 70%);
      "
    />
    <Transition
      enter-active-class="transition-opacity duration-[1200ms] ease-out"
      leave-active-class="transition-opacity duration-[1200ms] ease-in"
      enter-from-class="opacity-0"
      leave-to-class="opacity-0"
    >
      <img
        v-if="src"
        :key="src"
        :src="src"
        alt=""
        class="absolute inset-0 h-full w-full scale-150 object-cover opacity-90 blur-[90px] saturate-[1.8]"
      />
    </Transition>
    <!-- fireflies: glow with the music, fade away when it stops -->
    <canvas
      ref="canvas"
      class="absolute inset-0 h-full w-full transition-opacity duration-700 ease-out"
      :class="running ? 'opacity-100' : 'opacity-0'"
    />
    <!-- scrim keeps text on glass legible over any thumbnail -->
    <div
      class="absolute inset-0"
      style="background: linear-gradient(180deg, rgb(11 10 16 / 0.5) 0%, rgb(11 10 16 / 0.62) 45%, rgb(11 10 16 / 0.82) 100%)"
    />
  </div>
</template>
