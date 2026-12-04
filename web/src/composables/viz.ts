import { ref, watch } from 'vue'

// Audio levels the host measures from its own output (server/internal/viz),
// used to make the backdrop's fireflies move with the music.

export const BANDS = 8

/** Latest band levels, 0..1, bass to treble. Plain array: updated ~30x/s and read per frame, never reactive. */
export const levels = new Float32Array(BANDS)
/** performance.now() of the last frame received; 0 = never. */
export const vizClock = { at: 0 }

export function pushViz(bands: number[]) {
  for (let i = 0; i < BANDS; i++) levels[i] = Math.min(1, Math.max(0, (bands[i] ?? 0) / 100))
  vizClock.at = performance.now()
}

// Per-device toggle, remembered in localStorage (default on).
const KEY = 'yoube.viz'
function readFlag(): boolean {
  try {
    return localStorage.getItem(KEY) !== '0'
  } catch {
    return true
  }
}
export const showViz = ref(readFlag())
watch(showViz, (v) => {
  try {
    localStorage.setItem(KEY, v ? '1' : '0')
  } catch {
    /* private mode */
  }
})

// The host can switch it off with -viz=false (or lacks pw-record); /api/info says so.
export const vizAvailable = ref(false)
let infoRequested = false
export async function loadVizInfo() {
  if (infoRequested) return
  infoRequested = true
  try {
    const info = (await (await fetch('/api/info')).json()) as { viz?: boolean }
    vizAvailable.value = info.viz === true
  } catch {
    infoRequested = false // offline: try again next time
  }
}
