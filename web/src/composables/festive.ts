import { computed, ref, watch } from 'vue'
import type { State } from '../api/protocol'
import { onVizWake, showViz, stepMeter, vizAvailable } from './viz'

// Christmas theme ("Pesta Penuh"): the host switches it on for the whole room
// (State.christmas); this module holds what each device decides and runs:
// the per-device motion opt-out, the beat-driven light strings and the
// confetti bursts when songs are added or start.

// ---- per-device opt-out (default on), remembered like showViz ----
const KEY = 'yoube.festive'
function readFlag(): boolean {
  try {
    return localStorage.getItem(KEY) !== '0'
  } catch {
    return true
  }
}
export const festiveMotion = ref(readFlag())
watch(festiveMotion, (v) => {
  try {
    localStorage.setItem(KEY, v ? '1' : '0')
  } catch {
    /* private mode */
  }
})

// ---- environment: reduced motion and hidden tabs stop every loop ----
export const reducedMotion = ref(false)
export const pageHidden = ref(false)
if (typeof window !== 'undefined') {
  const mq = window.matchMedia('(prefers-reduced-motion: reduce)')
  reducedMotion.value = mq.matches
  mq.addEventListener('change', () => (reducedMotion.value = mq.matches))
  const onVis = () => (pageHidden.value = document.visibilityState === 'hidden')
  onVis()
  document.addEventListener('visibilitychange', onVis)
}
/** Festive animation may run on this device right now. */
export const motionOK = computed(() => festiveMotion.value && !reducedMotion.value && !pageHidden.value)

// ---- light strings: bulbs pulse with the music ----
// Each string root gets --b0..--b3 (one per colour group, 0..1) and data-live
// while the host's levels arrive; without them the CSS chase runs instead.
const strings = new Set<HTMLElement>()
let lightsRaf = 0
let lightsLast = 0
let hot = 0 // the colour group the last kick lit up
let seenKicks = 0

function setLive(on: boolean) {
  for (const el of strings) {
    if (on) el.dataset.live = ''
    else delete el.dataset.live
  }
}

function lightsFrame(now: number) {
  lightsRaf = requestAnimationFrame(lightsFrame)
  if (now - lightsLast < 1000 / 30) return
  lightsLast = now
  const m = stepMeter(now)
  if (!m.live) {
    // silence: hand back to the CSS chase and sleep until frames return
    setLive(false)
    stopLights()
    return
  }
  if (m.kicks !== seenKicks) {
    seenKicks = m.kicks
    hot = (hot + 1) % 4
  }
  const e = m.eased
  const g = [m.bass, (e[2] + e[3]) / 2, (e[4] + e[5]) / 2, (e[6] + e[7]) / 2]
  for (let i = 0; i < 4; i++) {
    g[i] = Math.min(1, 0.3 + g[i] * 0.9 + (i === hot ? m.kick * 0.6 : 0))
  }
  for (const el of strings) {
    el.dataset.live = ''
    for (let i = 0; i < 4; i++) el.style.setProperty(`--b${i}`, g[i].toFixed(3))
  }
}

const lightsWanted = computed(() => showViz.value && vizAvailable.value && motionOK.value)

function startLights() {
  if (lightsRaf || !strings.size || !lightsWanted.value) return
  lightsLast = 0
  lightsRaf = requestAnimationFrame(lightsFrame)
}
function stopLights() {
  cancelAnimationFrame(lightsRaf)
  lightsRaf = 0
}
watch(lightsWanted, (on) => {
  if (on) startLights()
  else {
    stopLights()
    setLive(false)
  }
})
onVizWake(startLights)

export function attachLights(el: HTMLElement) {
  strings.add(el)
  startLights()
}
export function detachLights(el: HTMLElement) {
  strings.delete(el)
  if (!strings.size) stopLights()
}

// ---- bursts: confetti, stars and little gifts ----
export type BurstKind = 'mine' | 'other' | 'track'
export interface Burst {
  kind: BurstKind
  x: number // CSS px, origin (ignored for 'track': it fires from both bottom corners)
  y: number
}
type Sink = (b: Burst) => void
let sink: Sink | null = null
let pending: { b: Burst; at: number } | null = null

/** ChristmasBurst registers here; returns the unregister function. */
export function registerBurst(fn: Sink): () => void {
  sink = fn
  if (pending && performance.now() - pending.at < 1500) fn(pending.b)
  pending = null
  return () => {
    if (sink === fn) sink = null
  }
}

// where this device last tapped, so your own add bursts from the "+" you pressed
let tap = { x: 0, y: 0, at: -Infinity }
if (typeof window !== 'undefined') {
  window.addEventListener('pointerdown', (e) => (tap = { x: e.clientX, y: e.clientY, at: performance.now() }), {
    capture: true,
    passive: true,
  })
}

const lastFired: Record<BurstKind, number> = { mine: -Infinity, other: -Infinity, track: -Infinity }

export function celebrate(kind: BurstKind) {
  if (!motionOK.value || typeof window === 'undefined') return
  const now = performance.now()
  if (now - lastFired[kind] < 400) return // one burst per batch (a playlist, a quick double add)
  lastFired[kind] = now
  const w = window.innerWidth
  const h = window.innerHeight
  let b: Burst
  if (kind === 'mine') {
    b = now - tap.at < 5000 ? { kind, x: tap.x, y: tap.y } : { kind, x: w / 2, y: h * 0.8 }
  } else if (kind === 'other') {
    b = { kind, x: w / 2, y: h * 0.18 }
  } else {
    b = { kind, x: w / 2, y: h }
  }
  if (sink) sink(b)
  else pending = { b, at: now }
}

/**
 * Compare a patch with the state it lands on and celebrate what is worth it:
 * a new track starting, songs added to the queue, the theme switching on.
 * A full `state` message (join, reconnect) never celebrates.
 */
export function noticeFestive(prev: State, patch: Partial<State>, me: string) {
  const on = patch.christmas ?? prev.christmas
  if (!on) return
  if (patch.christmas && !prev.christmas) {
    celebrate('track')
    return
  }
  if (patch.current && patch.current.id !== prev.current?.id) celebrate('track')
  if (patch.queue) {
    const known = new Set(prev.queue.map((i) => i.id))
    if (prev.current) known.add(prev.current.id) // prev puts the current song back into the queue
    for (const h of prev.history) known.add(h.id)
    const added = patch.queue.filter((i) => !known.has(i.id))
    if (added.length) celebrate(me && added.some((i) => i.addedBy === me) ? 'mine' : 'other')
  }
}
