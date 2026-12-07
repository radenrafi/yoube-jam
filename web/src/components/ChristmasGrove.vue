<script setup lang="ts">
// A small grove of Christmas trees standing in snow at the foot of the desktop
// "Sedang diputar" column (PlayerStage). Its fairy lights join the light strings (festive.ts), so they follow
// the same audio bands. A looping wind bends the trees, swings the baubles and
// carries a few flakes past. Pure decoration: no filters, no pointer events.
import { onBeforeUnmount, onMounted, ref } from 'vue'
import { attachLights, detachLights } from '../composables/festive'

const root = ref<HTMLElement | null>(null)
onMounted(() => attachLights(root.value!))
onBeforeUnmount(() => {
  if (root.value) detachLights(root.value)
})

const f = (v: number) => v.toFixed(1)

const GUST = 7 // seconds per wind loop

// One layer of a tree in the wind. Every layer turns about the foot of the
// trunk; higher ones turn further and a beat later, so the tree bends. The
// delay also grows with x, so a gust crosses the grove from left to right.
function wind(x: number, y: number, up: number, far: boolean) {
  return {
    '--amp': ((0.7 + up * 2.7) * (far ? 0.75 : 1)).toFixed(2),
    transformOrigin: `${x}px ${y}px`,
    animationDelay: `${(-GUST + (x / 320) * 1.5 + up * 0.28).toFixed(2)}s`,
  }
}

interface Spec {
  x: number // centre
  y: number // foot of the trunk
  h: number
  w: number
  tiers: number
  /** how far the tree stands back: darker, fewer details */
  far?: boolean
}

function tree({ x, y, h, w, tiers, far }: Spec, seed: number) {
  const trunk = h * 0.09
  const top = y - h
  const crown = h - trunk
  const th = crown / (1 + (tiers - 1) * 0.62) // tiers overlap
  let group = seed

  const parts = Array.from({ length: tiers }, (_, i) => {
    const apex = top + i * th * 0.62
    const bot = apex + th
    const hw = (w / 2) * (0.52 + (0.48 * i) / Math.max(1, tiers - 1))
    const mid = apex + th * 0.66
    const n = 3 + i
    const step = (2 * hw) / n
    let edge = ''
    for (let k = 1; k <= n; k++) {
      const px = x + hw - k * step
      edge += ` Q${f(px + step / 2)} ${f(bot - th * 0.16)} ${f(px)} ${f(bot + (k === n ? 0 : 1.2))}`
    }
    const right = `M${f(x)} ${f(apex)}Q${f(x + hw * 0.34)} ${f(mid)} ${f(x + hw)} ${f(bot)}`
    const body = `${right}${edge}Q${f(x - hw * 0.34)} ${f(mid)} ${f(x)} ${f(apex)}Z`
    const shade = `${right}Q${f(x + hw * 0.4)} ${f(bot - th * 0.18)} ${f(x)} ${f(bot - th * 0.06)}Z`
    // frost lying on the lower part of both slopes
    const snowL = `M${f(x - hw * 0.46)} ${f(bot - th * 0.3)}Q${f(x - hw * 0.68)} ${f(bot - th * 0.1)} ${f(x - hw * 0.94)} ${f(bot - 0.8)}`
    const snowR = `M${f(x + hw * 0.62)} ${f(bot - th * 0.17)}Q${f(x + hw * 0.76)} ${f(bot - th * 0.07)} ${f(x + hw * 0.93)} ${f(bot - 0.9)}`

    // a sagging string across the tier, bulbs on it, baubles hanging under it
    const y0 = bot - th * 0.42
    const sag = th * 0.2
    const x0 = x - hw * 0.5
    const x1 = x + hw * 0.56
    const tilt = i % 2 ? 2 : -2
    const at = (t: number) => ({
      x: x0 + (x1 - x0) * t,
      y: y0 + tilt * (t - 0.5) + 2 * t * (1 - t) * sag * 2,
    })
    const wire = `M${f(x0)} ${f(at(0).y)}Q${f((x0 + x1) / 2)} ${f(y0 + sag * 2)} ${f(x1)} ${f(at(1).y)}`
    const m = Math.max(2, Math.round(hw / (far ? 9 : 6.5)))
    const bulbs = Array.from({ length: m }, (_, k) => ({ ...at((k + 0.5) / m), g: group++ % 4 }))
    const baubles = far
      ? []
      : Array.from({ length: m > 3 ? 2 : 1 }, (_, k) => {
          const p = at(m > 3 ? 0.25 + k * 0.5 : i % 2 ? 0.34 : 0.66)
          return { x: p.x, y: p.y + 3.4, c: (i + k + seed) % 2 ? 'var(--xmas-gold)' : 'var(--xmas-red)' }
        })
    const sway = wind(x, y, (tiers - 1 - i) / (tiers - 1), !!far)
    return { body, shade, snowL, snowR, wire, bulbs, baubles, sway }
  })

  const r = far ? 3.2 : h > 80 ? 6 : 4.4
  const star = Array.from({ length: 10 }, (_, i) => {
    const a = -Math.PI / 2 + (i * Math.PI) / 5
    const d = i % 2 ? r * 0.45 : r
    return `${f(x + Math.cos(a) * d)},${f(top + 1 + Math.sin(a) * d)}`
  }).join(' ')

  const crownSway = parts[0].sway

  return {
    x,
    y,
    far: !!far,
    // drawn from the bottom tier up, so each tier overlaps the one below
    tiers: parts.reverse(),
    trunk: { x: x - w * 0.055, y: y - trunk - 3, w: w * 0.11, h: trunk + 4 },
    star,
    starY: top + 1,
    sway: crownSway, // the star rides the top layer
    r,
  }
}

// back row first, so the near trees stand in front
const trees = [
  tree({ x: 109, y: 108, h: 54, w: 36, tiers: 3, far: true }, 1),
  tree({ x: 214, y: 108, h: 48, w: 32, tiers: 3, far: true }, 3),
  tree({ x: 36, y: 114, h: 76, w: 52, tiers: 3 }, 2),
  tree({ x: 286, y: 115, h: 66, w: 46, tiers: 3 }, 0),
  tree({ x: 161, y: 116, h: 104, w: 68, tiers: 4 }, 0),
]

const gifts = [
  { x: 119, y: 106, w: 17, h: 12, box: 'var(--xmas-red)', ribbon: 'var(--xmas-gold)' },
  { x: 189, y: 109, w: 13, h: 10, box: 'var(--xmas-gold)', ribbon: 'var(--xmas-red)' },
  { x: 199, y: 112, w: 9, h: 8, box: 'var(--xmas-green)', ribbon: 'var(--xmas-white)' },
]

// flakes carried past on the wind: start, size, travel time, head start
const flecks = [
  { x: 8, y: 34, r: 1.5, t: 7, d: 0 },
  { x: 62, y: 66, r: 1, t: 9, d: 5.2 },
  { x: 96, y: 20, r: 1.2, t: 8, d: 2.6 },
  { x: 150, y: 48, r: 0.9, t: 10, d: 7.4 },
  { x: 205, y: 30, r: 1.5, t: 7.5, d: 4.1 },
  { x: 244, y: 62, r: 1, t: 8.5, d: 1.3 },
  { x: -10, y: 52, r: 1.3, t: 11, d: 6 },
  { x: 120, y: 78, r: 0.9, t: 9.5, d: 3.3 },
]
</script>

<template>
  <div ref="root" class="grove pointer-events-none relative shrink-0 select-none" aria-hidden="true">
    <svg class="block w-full" viewBox="0 0 320 128" preserveAspectRatio="xMidYMax slice" height="128">
      <circle
        v-for="(k, i) in flecks"
        :key="i"
        :cx="k.x"
        :cy="k.y"
        :r="k.r"
        class="fleck"
        :style="{ animationDuration: `${k.t}s`, animationDelay: `-${k.d}s` }"
      />

      <!-- far drift, behind the trees -->
      <path d="M0 108C38 96 70 112 112 104S190 98 226 104 288 96 320 104V128H0Z" class="drift-far" />

      <g v-for="(t, i) in trees" :key="i" :class="{ far: t.far }">
        <ellipse :cx="t.x + 2" :cy="t.y" :rx="t.trunk.w * 3.6" ry="2.6" fill="rgb(20 30 60 / 0.35)" />
        <rect :x="t.trunk.x" :y="t.trunk.y" :width="t.trunk.w" :height="t.trunk.h" rx="1" class="trunk" />
        <g v-for="(p, j) in t.tiers" :key="j" class="sway" :style="p.sway">
          <path :d="p.body" class="leaf" />
          <path :d="p.shade" fill="rgb(0 0 0 / 0.2)" />
          <path :d="p.snowL" class="frost" />
          <path :d="p.snowR" class="frost" opacity="0.6" />
          <path :d="p.wire" fill="none" stroke="var(--xmas-gold)" stroke-width="0.6" opacity="0.45" />
          <g
            v-for="(b, k) in p.baubles"
            :key="`b${k}`"
            class="swing"
            :style="{ transformOrigin: `${b.x}px ${b.y - 3.4}px`, animationDelay: `-${(b.x % 13) / 5}s` }"
          >
            <path :d="`M${b.x} ${b.y - 3.4}v1.400`" stroke="var(--xmas-gold)" stroke-width="0.7" />
            <circle :cx="b.x" :cy="b.y" r="2.5" :fill="b.c" />
            <circle :cx="b.x - 0.8" :cy="b.y - 0.8" r="0.7" fill="#fff" opacity="0.8" />
          </g>
          <g v-for="(b, k) in p.bulbs" :key="`l${k}`" class="tl" :data-g="b.g">
            <circle :cx="b.x" :cy="b.y" :r="t.far ? 2.8 : 4" fill="currentColor" opacity="0.22" />
            <circle :cx="b.x" :cy="b.y" :r="t.far ? 1.1 : 1.6" fill="currentColor" />
          </g>
        </g>
        <g class="sway" :style="t.sway">
          <g class="star">
            <circle :cx="t.x" :cy="t.starY" :r="t.r * 1.9" fill="var(--xmas-gold)" opacity="0.18" />
            <polygon
              :points="t.star"
              fill="var(--xmas-gold)"
              stroke="var(--xmas-gold)"
              stroke-width="0.8"
              stroke-linejoin="round"
            />
          </g>
        </g>
      </g>

      <g v-for="(g, i) in gifts" :key="i">
        <rect :x="g.x" :y="g.y" :width="g.w" :height="g.h" rx="1.2" :fill="g.box" />
        <rect :x="g.x + g.w * 0.6" :y="g.y" :width="g.w * 0.4" :height="g.h" fill="rgb(0 0 0 / 0.18)" />
        <rect :x="g.x - 0.8" :y="g.y" :width="g.w + 1.6" height="2.8" rx="0.8" :fill="g.box" />
        <rect :x="g.x + g.w / 2 - 1.2" :y="g.y" width="2.4" :height="g.h" :fill="g.ribbon" />
        <path
          :d="`M${g.x + g.w / 2} ${g.y}c-2.5-5-8-3.500-5.500-0.500zM${g.x + g.w / 2} ${g.y}c2.5-5 8-3.500 5.500-0.500z`"
          :fill="g.ribbon"
        />
      </g>

      <!-- where Santa's runners touch down (SantaFlight.vue) -->
      <rect data-santa-ground x="150" y="117" width="1" height="1" fill="none" />

      <!-- near drift: buries the trunks' feet -->
      <path d="M0 116C30 108 54 118 92 116S142 112 168 117 232 121 262 115 304 111 320 115V128H0Z" class="drift-near" />
    </svg>
  </div>
</template>

<style scoped>
/* leave the column its room on short screens */
@media (max-height: 660px) {
  .grove {
    display: none;
  }
}
/* wind: a strong gust, a smaller second one, a swing back, then calm */
.sway {
  animation: sway 7s ease-in-out infinite;
}
@keyframes sway {
  0%,
  100% {
    transform: rotate(0deg);
  }
  12% {
    transform: rotate(calc(var(--amp) * 0.3deg));
  }
  27% {
    transform: rotate(calc(var(--amp) * 1.35deg));
  }
  38% {
    transform: rotate(calc(var(--amp) * 0.35deg));
  }
  49% {
    transform: rotate(calc(var(--amp) * 0.9deg));
  }
  63% {
    transform: rotate(calc(var(--amp) * -0.5deg));
  }
  76% {
    transform: rotate(calc(var(--amp) * 0.25deg));
  }
  88% {
    transform: rotate(calc(var(--amp) * -0.15deg));
  }
}
.swing {
  animation: swing 2.6s ease-in-out infinite alternate;
}
@keyframes swing {
  from {
    transform: rotate(-11deg);
  }
  to {
    transform: rotate(11deg);
  }
}
.fleck {
  fill: var(--snow);
  opacity: 0;
  animation: drift 8s linear infinite;
}
@keyframes drift {
  0% {
    transform: translate(-14px, -8px);
    opacity: 0;
  }
  15% {
    opacity: 0.6;
  }
  35% {
    transform: translate(18px, 6px);
  }
  65% {
    transform: translate(48px, 12px);
  }
  85% {
    opacity: 0.5;
  }
  100% {
    transform: translate(86px, 34px);
    opacity: 0;
  }
}
.drift-far {
  fill: color-mix(in srgb, var(--snow) 22%, transparent);
}
.drift-near {
  fill: color-mix(in srgb, var(--snow) 82%, #5b6f9e);
}
.leaf {
  fill: color-mix(in srgb, var(--xmas-green) 68%, #04170d);
}
.trunk {
  fill: #5a3a24;
}
.far .leaf {
  fill: color-mix(in srgb, var(--xmas-green) 42%, #08160f);
}
.frost {
  fill: none;
  stroke: var(--snow);
  stroke-width: 1.7;
  stroke-opacity: 0.9;
  stroke-linecap: round;
}
.far .frost {
  stroke-width: 1.3;
  stroke-opacity: 0.55;
}

/* fairy lights: a slow chase while silent, the host's bands while playing */
.tl {
  animation: twinkle 2.4s ease-in-out infinite;
}
.tl[data-g='0'] {
  color: var(--xmas-red);
}
.tl[data-g='1'] {
  color: var(--xmas-gold);
  animation-delay: -0.6s;
}
.tl[data-g='2'] {
  color: var(--xmas-white);
  animation-delay: -1.2s;
}
.tl[data-g='3'] {
  color: #6fd3ff;
  animation-delay: -1.8s;
}
.grove[data-live] .tl {
  animation: none;
}
.grove[data-live] .tl[data-g='0'] {
  opacity: var(--b0);
}
.grove[data-live] .tl[data-g='1'] {
  opacity: var(--b1);
}
.grove[data-live] .tl[data-g='2'] {
  opacity: var(--b2);
}
.grove[data-live] .tl[data-g='3'] {
  opacity: var(--b3);
}
.star {
  animation: shine 3.2s ease-in-out infinite;
}
@keyframes twinkle {
  0%,
  100% {
    opacity: 1;
  }
  50% {
    opacity: 0.35;
  }
}
@keyframes shine {
  50% {
    opacity: 0.7;
  }
}
:root[data-festive='still'] .tl,
:root[data-festive='still'] .star,
:root[data-festive='still'] .sway,
:root[data-festive='still'] .swing,
:root[data-festive='still'] .fleck {
  animation: none;
}
:root[data-festive='still'] .fleck {
  opacity: 0.45;
}
@media (prefers-reduced-motion: reduce) {
  .tl,
  .star,
  .sway,
  .swing,
  .fleck {
    animation: none;
  }
  .fleck {
    opacity: 0.45;
  }
}
</style>
