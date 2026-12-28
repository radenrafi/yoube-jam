import { onBeforeUnmount, onMounted } from 'vue'
import type { Item } from '../api/protocol'
import { useRoom } from '../stores/room'
import { flush, noteListen, listenWeight, type SongMeta } from './taste'

// Watches what plays in the room while this device is connected and tells the
// taste profile how each song went: heard through, left early, or joined late.
// Mounted once, from App.vue.

interface Cur {
  id: string
  item: Item
  /** seconds heard while playing (wall time, not counting pauses or seeks) */
  heard: number
  /** furthest position seen */
  reached: number
  /** where this device first saw the song: > 0 = joined or reloaded mid-song */
  from: number
  at: number
}

export function metaOf(it: Item): SongMeta {
  return { videoId: it.videoId, title: it.title, channel: it.channel, channelId: it.channelId, duration: it.duration, bpm: it.bpm }
}

export function useTasteTracker() {
  const room = useRoom()
  let cur: Cur | null = null
  let timer = 0

  /** Record the song in `cur`. When the page is going away, a half-heard song
   *  is not held against it: a reload is not a skip. */
  function finish(leaving = false) {
    const c = cur
    cur = null
    if (!c) return
    const l = { heard: c.heard, reached: c.reached, from: c.from }
    if (leaving && (listenWeight(c.item.duration, l) ?? 0) <= 0) return
    // the tempo may have been found while it played
    const latest = room.state?.current?.id === c.id ? room.state.current : c.item
    noteListen(metaOf({ ...c.item, bpm: latest.bpm ?? c.item.bpm }), l)
  }

  function tick() {
    const s = room.state
    const it = s?.current
    if (!it) return finish()
    const now = Date.now()
    if (!cur || cur.id !== it.id) {
      finish()
      const pos = s.status === 'playing' ? room.positionAt(now) : 0
      cur = { id: it.id, item: it, heard: 0, reached: pos, from: pos, at: now }
      return
    }
    // the clock only moves while connected; a gap longer than a couple of
    // seconds (a throttled tab, a sleeping phone) is not counted as heard
    const dt = Math.min((now - cur.at) / 1000, 2.5)
    cur.at = now
    cur.item = it
    if (!room.connected || s.status !== 'playing') return
    cur.heard += dt * (s.clock.rate || 1)
    cur.reached = Math.max(cur.reached, room.positionAt(now))
  }

  const leave = () => {
    finish(true)
    flush()
  }
  onMounted(() => {
    timer = window.setInterval(tick, 1000)
    window.addEventListener('pagehide', leave)
  })
  onBeforeUnmount(() => {
    window.clearInterval(timer)
    window.removeEventListener('pagehide', leave)
    leave()
  })
}
