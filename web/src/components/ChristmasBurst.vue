<script setup lang="ts">
// Christmas confetti: paper strips, stars and little gifts thrown when a song
// is added (from the "+" you pressed, or a small shower from the top when
// someone else adds one) and from both bottom corners when a new song starts.
// One full-screen canvas that only draws while pieces are in the air.
import { onBeforeUnmount, onMounted, ref } from 'vue'
import { registerBurst, type Burst } from '../composables/festive'

const canvas = ref<HTMLCanvasElement | null>(null)
const busy = ref(false)

const MAX = 140
const GRAVITY = 980 // px/s²
const PAPER = ['#e0233a', '#22a35a', '#f5c451', '#fff4d6', '#ff5a5f', '#2fbf71']

interface Piece {
  x: number
  y: number
  vx: number
  vy: number
  rot: number
  vr: number
  flip: number // paper turns over as it falls
  age: number
  life: number
  shape: 0 | 1 | 2 // paper, star, gift
  colour: number // paper colour, or sprite index
  size: number
}
let pieces: Piece[] = []
let ctx: CanvasRenderingContext2D | null = null
let dpr = 1
let raf = 0
let last = 0
let stars: HTMLCanvasElement[] = []
let gifts: HTMLCanvasElement[] = []

function sprite(size: number, draw: (x: CanvasRenderingContext2D) => void) {
  const c = Object.assign(document.createElement('canvas'), { width: size, height: size })
  draw(c.getContext('2d')!)
  return c
}
function buildSprites() {
  if (stars.length) return
  const star = (fill: string) =>
    sprite(32, (x) => {
      x.beginPath()
      for (let i = 0; i < 10; i++) {
        const r = i % 2 ? 6.5 : 15
        const a = -Math.PI / 2 + (i * Math.PI) / 5
        x.lineTo(16 + Math.cos(a) * r, 16 + Math.sin(a) * r)
      }
      x.closePath()
      x.fillStyle = fill
      x.fill()
    })
  stars = [star('#f5c451'), star('#fff4d6')]
  const gift = (box: string, ribbon: string) =>
    sprite(32, (x) => {
      x.fillStyle = box
      x.beginPath()
      x.roundRect(4, 10, 24, 19, 3)
      x.fill()
      x.fillStyle = 'rgb(255 255 255 / 0.18)'
      x.fillRect(4, 10, 24, 5) // lid
      x.fillStyle = ribbon
      x.fillRect(13.5, 10, 5, 19)
      x.fillRect(4, 13, 24, 3)
      // bow
      x.beginPath()
      x.ellipse(11.5, 7.5, 5, 3.2, -0.5, 0, Math.PI * 2)
      x.ellipse(20.5, 7.5, 5, 3.2, 0.5, 0, Math.PI * 2)
      x.fill()
    })
  gifts = [gift('#c8102e', '#f5c451'), gift('#1f8a4c', '#e0233a'), gift('#f5c451', '#c8102e')]
}

function fit() {
  const el = canvas.value!
  dpr = Math.min(window.devicePixelRatio || 1, 1.5)
  const w = Math.round(window.innerWidth * dpr)
  const h = Math.round(window.innerHeight * dpr)
  if (el.width !== w || el.height !== h) {
    el.width = w
    el.height = h
  }
}

const rnd = (a: number, b: number) => a + Math.random() * (b - a)

function spawn(n: number, x: number, y: number, angle: number, spread: number, v0: number, v1: number) {
  for (let i = 0; i < n && pieces.length < MAX; i++) {
    const a = angle + rnd(-spread, spread)
    const v = rnd(v0, v1)
    const roll = Math.random()
    const shape: Piece['shape'] = roll < 0.68 ? 0 : roll < 0.88 ? 1 : 2
    pieces.push({
      x,
      y,
      vx: Math.cos(a) * v,
      vy: Math.sin(a) * v,
      rot: rnd(0, Math.PI * 2),
      vr: rnd(-9, 9),
      flip: rnd(0, Math.PI * 2),
      age: 0,
      life: rnd(1.6, 2.2),
      shape,
      colour: shape === 0 ? Math.floor(rnd(0, PAPER.length)) : Math.floor(rnd(0, shape === 1 ? stars.length : gifts.length)),
      size: shape === 0 ? rnd(6, 10) : shape === 1 ? rnd(12, 18) : rnd(16, 22),
    })
  }
}

function burst(b: Burst) {
  if (!canvas.value) return
  ctx ??= canvas.value.getContext('2d')
  buildSprites()
  fit()
  const w = window.innerWidth
  const h = window.innerHeight
  const k = w < 640 ? 0.5 : 1 // phones: half the pieces
  const reach = Math.min(1, h / 900) // shorter screens throw lower
  if (b.kind === 'mine') {
    // from the "+" you pressed: up when there is room above, else fanned down
    // and sideways so the burst stays on screen
    const up = b.y > h * 0.35
    // near a side edge, lean the fan toward the middle so it stays on screen
    const lean = b.x > w * 0.8 ? -1 : b.x < w * 0.2 ? 1 : 0
    const angle = up ? -Math.PI / 2 + lean * 0.45 : Math.PI / 2 - lean * 0.45
    spawn(Math.round(48 * k), b.x, b.y, angle, up ? 1.1 : 1.3, (up ? 380 : 220) * reach, (up ? 760 : 520) * reach)
  } else if (b.kind === 'other') {
    spawn(Math.round(20 * k), b.x, b.y, Math.PI / 2, Math.PI, 120, 380)
  } else {
    // phones: launch above the mini-player and tab dock (about 160px of bottom chrome)
    const y0 = w < 1024 ? h - 160 : h
    spawn(Math.round(40 * k), 0, y0, -Math.PI / 2 + 0.5, 0.32, 760 * reach, 1180 * reach)
    spawn(Math.round(40 * k), w, y0, -Math.PI / 2 - 0.5, 0.32, 760 * reach, 1180 * reach)
  }
  if (!raf && pieces.length) {
    busy.value = true
    last = performance.now()
    raf = requestAnimationFrame(frame)
  }
}

function frame(now: number) {
  const dt = Math.min(0.05, (now - last) / 1000)
  last = now
  const c = ctx!
  c.setTransform(1, 0, 0, 1, 0, 0)
  c.clearRect(0, 0, c.canvas.width, c.canvas.height)
  const drag = Math.exp(-1.6 * dt)
  pieces = pieces.filter((p) => (p.age += dt) < p.life)
  for (const p of pieces) {
    p.vx *= drag
    p.vy = p.vy * drag + GRAVITY * dt * (p.shape === 0 ? 0.55 : 1) // paper floats
    p.x += p.vx * dt + (p.shape === 0 ? Math.sin(p.age * 7 + p.flip) * 30 * dt : 0)
    p.y += p.vy * dt
    p.rot += p.vr * dt
    p.flip += dt * 9
    const fade = Math.min(1, (p.life - p.age) / (p.life * 0.3))
    c.globalAlpha = fade
    const cos = Math.cos(p.rot) * dpr
    const sin = Math.sin(p.rot) * dpr
    c.setTransform(cos, sin, -sin, cos, p.x * dpr, p.y * dpr)
    if (p.shape === 0) {
      c.fillStyle = PAPER[p.colour]
      const h = p.size * 0.6 * Math.abs(Math.cos(p.flip)) + 0.6 // turning over
      c.fillRect(-p.size / 2, -h / 2, p.size, h)
    } else {
      const img = p.shape === 1 ? stars[p.colour] : gifts[p.colour]
      c.drawImage(img, -p.size / 2, -p.size / 2, p.size, p.size)
    }
  }
  c.globalAlpha = 1
  if (pieces.length) raf = requestAnimationFrame(frame)
  else {
    c.setTransform(1, 0, 0, 1, 0, 0)
    c.clearRect(0, 0, c.canvas.width, c.canvas.height)
    raf = 0
    busy.value = false
  }
}

let unregister: (() => void) | null = null
onMounted(() => (unregister = registerBurst(burst)))
onBeforeUnmount(() => {
  unregister?.()
  cancelAnimationFrame(raf)
  raf = 0
  pieces = []
})
</script>

<template>
  <canvas
    ref="canvas"
    class="pointer-events-none fixed inset-0 z-[45] h-full w-full"
    :class="busy ? 'visible' : 'invisible'"
    aria-hidden="true"
  />
</template>
