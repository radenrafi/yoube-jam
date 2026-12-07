<script setup lang="ts">
// Christmas: every 40 s Santa's sleigh flies in from the left and lands on the
// snow among the trees at the foot of the "Sedang diputar" column (xl only), rests a
// moment and leaves a gift. Then it climbs over to the top edge of the video, waves, leaves a gift
// and takes off again. A landing spot that is not on screen is skipped. Decoration
// only: no pointer events, no filters; off with the device's motion opt-out,
// reduced motion and hidden tabs. With no spot on screen it just flies past.
//
// Visits start on the server's clock (every multiple of EVERY), so the whole
// room sees him arrive at the same moment without any message being sent.
import { nextTick, onBeforeUnmount, ref, watch } from 'vue'
import { motionOK } from '../composables/festive'
import { useRoom } from '../stores/room'

const room = useRoom()

const EVERY = 40_000 // start to start: three visits in two minutes
const LATE = 400 // a device this far behind still joins, already that far into the flight
const ARRIVE = 7_500 // the first arrival, in from the left
const HOP = 7_000 // ground to video
const REST = { tree: 3_600, video: 4_800 } // a moment on the ground, a wave on the video
const FLY_OUT = 6_000
const PASS = 8_000 // no landing spot
const RATIO = 80 / 232 // art height / width

type Spot = 'tree' | 'video'
type Point = [number, number]

const active = ref(false)
const phase = ref<'fly' | 'rest'>('fly')
const width = ref(190)
const sleigh = ref<HTMLDivElement>()
const gift = ref<HTMLDivElement>() // template only: cloned for every drop
const dust = ref<HTMLDivElement>()

const bezier = (t: number, a: Point, b: Point, c: Point, d: Point): Point => {
  const u = 1 - t
  const k = [u * u * u, 3 * u * u * t, 3 * u * t * t, t * t * t]
  return [0, 1].map((i) => k[0] * a[i] + k[1] * b[i] + k[2] * c[i] + k[3] * d[i]) as Point
}

let timer: number | undefined
let raf = 0
let run = 0 // the visit that owns the frame loop

const sleighH = () => width.value * RATIO
const arriveMs = (i: number) => (i === 0 ? ARRIVE : HOP)

/** The snow among the trees at the foot of the right column, or null when it is not on screen. */
function treeRect(): DOMRect | null {
  const r = document.querySelector('[data-santa-ground]')?.getBoundingClientRect()
  return r && r.width > 0 && r.top > sleighH() + 12 && r.top < window.innerHeight ? r : null
}

/** Top edge of the video, or null when it is not on screen. */
function videoRect(): DOMRect | null {
  const r = document.querySelector('[data-santa-pad]')?.getBoundingClientRect()
  const h = sleighH()
  return r && r.width > 0 && r.top > h * 0.6 && r.top < window.innerHeight * 0.7 ? r : null
}

const rectOf = (s: Spot) => (s === 'tree' ? treeRect() : videoRect())
/** The runners sit on this point. */
const spotOf = (r: DOMRect): Point => [r.left + r.width / 2, r.top + 1]

/** A speck of snow or gold that drifts off and fades. */
function speck(x: number, y: number, dx: number, dy: number, ms: number, gold: boolean) {
  const box = dust.value
  if (!box || box.childElementCount > 60) return
  const s = document.createElement('span')
  const size = 2 + Math.random() * 3
  s.style.cssText = `position:absolute;left:${x}px;top:${y}px;width:${size}px;height:${size}px;border-radius:50%;background:var(${gold ? '--xmas-gold' : '--snow'})`
  box.appendChild(s)
  s.animate(
    [
      { transform: 'translate(0,0) scale(1)', opacity: 0.95 },
      { transform: `translate(${dx}px,${dy}px) scale(0.2)`, opacity: 0 },
    ],
    { duration: ms, easing: 'cubic-bezier(0.2,0.6,0.4,1)' },
  ).onfinish = () => s.remove()
}
/** Slow start, slow finish. */
const easeInOut = (k: number) => (k < 0.5 ? 4 * k * k * k : 1 - Math.pow(-2 * k + 2, 3) / 2)
const rnd = (a: number, b: number) => a + Math.random() * (b - a)

/** Place the sleigh with the middle of its runners/hooves at (x, y). */
function place(x: number, y: number, tilt: number) {
  const w = width.value
  const h = w * RATIO
  sleigh.value!.style.transform = `translate3d(${x - w / 2}px, ${y - h * (76 / 80)}px, 0) rotate(${tilt}deg)`
}

/** A gift hops out of the sack onto the spot, stays a moment, then melts away. */
function dropGift(spot: Point) {
  const box = dust.value
  const tpl = gift.value
  if (!box || !tpl) return
  const g = tpl.cloneNode(true) as HTMLDivElement
  g.style.opacity = '1'
  g.style.left = `${spot[0] - width.value / 2 - 14}px`
  g.style.top = `${spot[1] - 18}px`
  box.appendChild(g)
  g.animate(
    [
      { transform: 'translate(30px,-26px) rotate(-30deg) scale(0.5)', opacity: 0 },
      { transform: 'translate(10px,-34px) rotate(-8deg) scale(1)', opacity: 1, offset: 0.4 },
      { transform: 'translate(0,0) rotate(0) scale(1)', opacity: 1, offset: 0.8 },
      { transform: 'translate(0,-4px) scale(1)', opacity: 1, offset: 0.9 },
      { transform: 'translate(0,0) scale(1)', opacity: 1 },
    ],
    { duration: 900, fill: 'forwards', easing: 'ease-in-out' },
  )
  g.animate([{ opacity: 1 }, { opacity: 0 }], { delay: 1800, duration: 1200, fill: 'forwards' }).onfinish = () =>
    g.remove()
}

/** Play one visit; `into` = ms since it began on the shared clock. */
async function visit(into: number) {
  const origin = performance.now() - into
  const mine = ++run
  width.value = window.innerWidth < 1024 ? 140 : 190
  phase.value = 'fly'
  active.value = true
  await nextTick()
  if (!active.value || mine !== run) return

  // where Santa stops, in order: the tree (xl only), then the video
  const stops = (['tree', 'video'] as const).filter((s) => rectOf(s))
  // the timeline in ms from the start: each stop is an arrival, then a rest
  const arriveAt: number[] = []
  const restAt: number[] = []
  let T = 0
  stops.forEach((s, i) => {
    arriveAt.push(T)
    restAt.push(T + arriveMs(i))
    T = restAt[i] + REST[s]
  })
  const outAt = T

  let prev: Point | null = null
  let last: Point | null = null // where Santa last touched down
  let tilt = 0
  let lastDust = 0
  let lastSpray = 0
  const touched = stops.map(() => false)
  const gifted = stops.map(() => false)

  const frame = (now: number) => {
    raf = requestAnimationFrame(frame)
    const t = Math.max(0, now - origin)
    const vw = window.innerWidth
    const w = width.value
    const h = sleighH()
    let at: Point
    let flying = true

    if (!stops.length) {
      if (t > PASS) return end()
      const k = t / PASS
      at = [-w + k * (vw + w * 2), h + 36 + Math.sin(k * Math.PI * 3) * 18]
    } else if (t >= outAt) {
      const L = last
      if (!L || t >= outAt + FLY_OUT) return end()
      // a short run along the edge, then up and away
      const k = Math.pow((t - outAt) / FLY_OUT, 2)
      at = bezier(k, L, [L[0] + 170, L[1]], [L[0] + 300, L[1] - 90], [vw + w, -h])
    } else {
      let i = 0
      while (i + 1 < stops.length && t >= arriveAt[i + 1]) i++
      const r = rectOf(stops[i])
      if (!r) return end() // the spot was closed or scrolled away mid-visit
      const spot = spotOf(r)

      if (t < restAt[i]) {
        const u = (t - arriveAt[i]) / arriveMs(i)
        const k = 1 - Math.pow(1 - u, 2)
        if (i > 0) {
          // run along the snow gathering speed, then climb away and come down
          // onto the video's edge; slow at both ends
          const from: Point = last ?? spot
          at = bezier(
            easeInOut(u),
            from,
            [from[0] + 150, from[1] - 6],
            [spot[0] - 260, Math.max(10, spot[1] - 90)],
            spot,
          )
        } else if (stops[0] === 'tree') {
          // a long shallow glide in from the left; the last stretch is level
          // so the runners skim the snow and slide to a stop
          at = bezier(k, [-w, spot[1] - 250], [spot[0] * 0.2, spot[1] - 230], [spot[0] - 170, spot[1] - 4], spot)
          if (u > 0.7 && at[1] > spot[1] - 14) {
            // runners cutting through the snow, thrown up behind them
            if (now - lastSpray > 60) {
              lastSpray = now
              speck(at[0] - w * 0.3 + rnd(-6, 6), at[1] - 2, rnd(-40, -10), rnd(-22, -4), rnd(500, 900), false)
            }
          }
        } else {
          // in above the video and down onto its edge, slowing all the way;
          // start lower only when there is a column beside the video to cross
          const drop = r.left > w ? 120 : 0
          at = bezier(k, [-w, spot[1] + drop], [spot[0] * 0.3, spot[1] - 24], [spot[0] - 220, h * 0.55], spot)
        }
      } else {
        at = spot
        flying = false
        last = spot
        if (!touched[i]) {
          touched[i] = true
          for (let n = 0; n < 22; n++) {
            speck(spot[0] + rnd(-w * 0.45, w * 0.45), spot[1] - 3, rnd(-34, 34), rnd(-30, -4), rnd(500, 900), false)
          }
        }
        if (!gifted[i] && t > restAt[i] + 900) {
          gifted[i] = true
          dropGift(spot)
        }
      }
    }

    // nose follows the direction of travel, level on the ground
    const vx = prev ? at[0] - prev[0] : 0
    const vy = prev ? at[1] - prev[1] : 0
    let want = flying && Math.hypot(vx, vy) > 0.3 ? Math.max(-18, Math.min(16, (Math.atan2(vy, vx) * 180) / Math.PI)) : 0
    // landing flare: nose up, easing level as it stops
    if (flying && stops[0] === 'tree' && t < restAt[0] && t > restAt[0] - 2600) want = -6 * Math.min(1, (restAt[0] - t) / 1800)
    tilt += (want - tilt) * 0.14
    prev = at
    phase.value = flying ? 'fly' : 'rest'
    const bob = flying ? Math.sin(t / 150) * 1.6 : 0
    place(at[0], at[1] + bob, tilt)

    if (flying && now - lastDust > 55 && Math.hypot(vx, vy) > 0.6) {
      lastDust = now
      speck(at[0] - w * 0.44 + rnd(-4, 4), at[1] - h * 0.18 + rnd(-6, 6), rnd(-36, -12), rnd(2, 24), rnd(600, 1100), Math.random() < 0.6)
    }
  }
  raf = requestAnimationFrame(frame)
}

function end() {
  cancelAnimationFrame(raf)
  raf = 0
  active.value = false
}
function stop() {
  window.clearTimeout(timer)
  end()
}

/**
 * Wait for the next slot of the shared clock and start the visit when it
 * opens. Safe to call at any time: a visit already past LATE is left to the
 * devices that caught it, and this one joins the next.
 */
function tick() {
  window.clearTimeout(timer)
  const into = room.serverNow() % EVERY
  timer = window.setTimeout(tick, EVERY - into)
  if (into <= LATE && !active.value) visit(into)
}

watch(
  motionOK,
  (ok) => {
    stop()
    if (ok) tick()
  },
  { immediate: true },
)
// the clock offset is measured just after joining and refined later: aim again.
// A visit begun on a clock that turns out to be wrong is dropped, so it cannot
// sit in the way of the real one.
watch(
  () => room.clockOffset,
  (offset, was) => {
    if (!motionOK.value) return
    if (Math.abs(offset - was) > LATE) end()
    tick()
  },
)
onBeforeUnmount(stop)
</script>

<template>
  <div v-if="active" class="santa pointer-events-none fixed inset-0 z-[42] overflow-hidden" aria-hidden="true">
    <div ref="dust" />

    <div ref="gift" class="absolute opacity-0">
      <svg width="18" height="18" viewBox="0 0 18 18">
        <rect x="2" y="6" width="14" height="12" rx="1.5" fill="var(--xmas-green)" />
        <rect x="2" y="6" width="14" height="3" fill="rgb(255 255 255 / 0.22)" />
        <rect x="7.5" y="6" width="3" height="12" fill="var(--xmas-gold)" />
        <ellipse cx="6.4" cy="4.4" rx="3" ry="1.9" transform="rotate(25 6.4 4.4)" fill="var(--xmas-gold)" />
        <ellipse cx="11.6" cy="4.4" rx="3" ry="1.9" transform="rotate(-25 11.6 4.4)" fill="var(--xmas-gold)" />
      </svg>
    </div>

    <div
      ref="sleigh"
      class="absolute left-0 top-0 will-change-transform"
      :class="phase"
      :style="{ width: width + 'px', transformOrigin: '50% 95%', transform: 'translate3d(-400px, 0, 0)' }"
    >
      <svg viewBox="0 0 232 80" class="block h-auto w-full overflow-visible">
        <!-- reins, behind everything they are tied to -->
        <g fill="none" stroke="var(--xmas-gold)" stroke-width="1.1" opacity="0.85">
          <path d="M71 41Q104 58 141 42" />
          <path d="M141 42Q172 57 203 42" />
        </g>

        <!-- two reindeer; the leader has the red nose -->
        <g v-for="(x, i) in [104, 166]" :key="x" :transform="`translate(${x} 0)`">
          <g class="deer" :style="{ animationDelay: i * -0.17 + 's' }">
            <!-- far legs -->
            <g stroke="#6b4226" stroke-width="3.4" stroke-linecap="round">
              <path class="leg front" :style="{ transformOrigin: '33px 52px', animationDelay: i * -0.12 - 0.08 + 's' }" d="M33 52L34 74" />
              <path class="leg hind" :style="{ transformOrigin: '15px 52px', animationDelay: i * -0.12 - 0.08 + 's' }" d="M15 52L14 74" />
            </g>
            <path d="M7 44q-7-4-4-9 5 1 8 6z" fill="var(--snow)" />
            <ellipse cx="23" cy="48" rx="18" ry="10" fill="#96633b" />
            <path d="M10 53q13 8 28-1-4 7-15 7-9 0-13-6z" fill="#c99a6b" />
            <path d="M32 45L40 27l9 4-7 21z" fill="#96633b" />
            <!-- antlers -->
            <g fill="none" stroke="#e0bd85" stroke-width="2" stroke-linecap="round">
              <path d="M43 23C40 16 41 10 36 6M40.6 14l-6-1M39 10l2-6" />
              <path d="M47 23C48 16 53 12 53 5M49 15l6-1M52 10l-4-5" />
            </g>
            <path d="M40 24q-8-3-7-8 7-1 10 5z" fill="#7d4f2d" />
            <ellipse cx="48" cy="29" rx="9.5" ry="7" transform="rotate(14 48 29)" fill="#96633b" />
            <ellipse cx="55" cy="32" rx="4.6" ry="4" fill="#c99a6b" />
            <circle cx="48.5" cy="27" r="1.4" fill="#1b120c" />
            <circle cx="49" cy="26.6" r="0.45" fill="#fff" />
            <template v-if="i === 1">
              <circle class="glow" cx="58.5" cy="31" r="7" fill="var(--xmas-red)" opacity="0.3" />
              <circle cx="58.5" cy="31" r="3" fill="var(--xmas-red)" />
              <circle cx="57.6" cy="30" r="0.9" fill="#fff" opacity="0.8" />
            </template>
            <circle v-else cx="58.5" cy="31" r="2.4" fill="#2a1a10" />
            <!-- collar and bell -->
            <path d="M33.5 41.5l11 5" stroke="var(--xmas-red)" stroke-width="3.4" stroke-linecap="round" />
            <circle cx="40" cy="48" r="2.6" fill="var(--xmas-gold)" />
            <!-- near legs -->
            <g stroke="#8a5a35" stroke-width="3.8" stroke-linecap="round">
              <path class="leg front" :style="{ transformOrigin: '36px 52px', animationDelay: i * -0.12 + 's' }" d="M36 52L38 74" />
              <path class="leg hind" :style="{ transformOrigin: '11px 52px', animationDelay: i * -0.12 + 's' }" d="M11 52L9 74" />
            </g>
          </g>
        </g>

        <!-- sack of presents, behind Santa -->
        <rect x="24" y="17" width="11" height="11" rx="1.5" transform="rotate(-14 29 22)" fill="var(--xmas-red)" />
        <path d="M29 17l3 11" stroke="var(--xmas-gold)" stroke-width="2" />
        <path d="M17 47C9 38 14 25 27 26c3-4 9-4 11 0 10 2 12 13 7 22z" fill="#2c7a47" />
        <path d="M38 26c10 2 12 13 7 22l-6 1c5-8 5-17-1-23z" fill="rgb(0 0 0 / 0.2)" />

        <!-- Santa -->
        <path d="M44 55c-1-17 5-24 14-24s15 8 13 24z" fill="var(--xmas-red)" />
        <path d="M60 33v18" stroke="var(--snow)" stroke-width="3" />
        <!-- reins hand -->
        <path d="M62 38q5 6 9 4" fill="none" stroke="var(--xmas-red)" stroke-width="6" stroke-linecap="round" />
        <circle cx="71.5" cy="41.5" r="3.2" fill="#2a1a10" />
        <circle cx="59" cy="24" r="8" fill="#f4c7a4" />
        <path d="M51 25c-2 10 4 16 10 15s10-8 7-15c-2 4-4 4-7 3-4 2-7 1-10-3z" fill="var(--snow)" />
        <path d="M55.5 28.5q4-3 6 0 3-3 6-.5-2 4-6 2-4 2-6-1.5z" fill="#fff" />
        <circle cx="62" cy="22.5" r="1.2" fill="#1b120c" />
        <circle cx="65.2" cy="26" r="2" fill="#e8787a" />
        <!-- hat, flopping back in the wind -->
        <path d="M51 18C52 8 62 5 67 15c-6-3-9-2-12 1-5 0-9 3-12 8-1-6 3-8 8-6z" fill="var(--xmas-red)" />
        <path d="M51 19q8-7 17-2" fill="none" stroke="var(--snow)" stroke-width="4.2" stroke-linecap="round" />
        <circle cx="43" cy="25" r="3.4" fill="var(--snow)" />
        <!-- waving arm -->
        <g class="arm" style="transform-origin: 52px 38px">
          <path d="M52 38q-9-3-10-15" fill="none" stroke="var(--xmas-red)" stroke-width="6.4" stroke-linecap="round" />
          <path d="M42.5 25l-.7-3" stroke="var(--snow)" stroke-width="7.4" stroke-linecap="round" />
          <circle cx="41" cy="18" r="3.8" fill="#2a1a10" />
        </g>

        <!-- sleigh body in front of him -->
        <path d="M10 33c6-2 11 2 10 8 2 9 14 12 28 11 12-1 18-4 22-10 5 4 13 3 19-3-1 16-8 25-21 25H35C19 64 10 52 10 33z" fill="var(--xmas-red)" />
        <path d="M17 52c4 8 10 12 18 12h33c9 0 15-4 18-12-6 5-12 6-20 6H36c-8 0-14-2-19-6z" fill="rgb(0 0 0 / 0.22)" />
        <path d="M10 33c6-2 11 2 10 8 2 9 14 12 28 11 12-1 18-4 22-10 5 4 13 3 19-3" fill="none" stroke="var(--xmas-gold)" stroke-width="2.6" stroke-linecap="round" />
        <path d="M44 58l2.2 3.4M44 58l-2.2 3.4M44 58h4M44 58h-4" stroke="var(--xmas-gold)" stroke-width="1.2" />
        <!-- runner -->
        <g fill="none" stroke="var(--xmas-gold)" stroke-width="3" stroke-linecap="round">
          <path d="M30 63l-3 12M66 63l3 12" />
          <path d="M12 71q2 5 10 5h58c13 0 15-14 5-14-6 0-7 7-1 8" />
        </g>
      </svg>
    </div>
  </div>
</template>

<style scoped>
/* galloping while in the air */
.fly .leg {
  animation: gallop 0.5s ease-in-out infinite alternate;
}
.fly .leg.hind {
  animation-name: gallop-hind;
}
.fly .deer {
  animation: hop 0.5s ease-in-out infinite alternate;
}
/* on the roof: breathing deer, Santa waves */
.rest .deer {
  animation: breathe 1.4s ease-in-out infinite alternate;
}
.rest .arm {
  animation: wave 0.42s ease-in-out 0.3s 8 alternate;
}
.glow {
  animation: glow 1.1s ease-in-out infinite alternate;
}
@keyframes gallop {
  from { transform: rotate(34deg); }
  to { transform: rotate(-38deg); }
}
@keyframes gallop-hind {
  from { transform: rotate(-30deg); }
  to { transform: rotate(40deg); }
}
@keyframes hop {
  from { transform: translateY(1px); }
  to { transform: translateY(-2.5px); }
}
@keyframes breathe {
  from { transform: translateY(0); }
  to { transform: translateY(1px); }
}
@keyframes wave {
  from { transform: rotate(-14deg); }
  to { transform: rotate(22deg); }
}
@keyframes glow {
  from { opacity: 0.15; }
  to { opacity: 0.5; }
}
</style>
