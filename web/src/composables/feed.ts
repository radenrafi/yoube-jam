import { computed, ref } from 'vue'
import { apiUrl } from '../api/base'
import type { Video } from '../api/protocol'
import { useRoom } from '../stores/room'
import { artistName, hide, profile, songName, songOf } from './taste'

// "For you": songs picked from this device's taste (composables/taste.ts).
// The server is asked with a few weighted ids and answers with candidates from
// YouTube's mixes, ranked (server/internal/feed). Plain HTTP, so no mirror in
// protocol.ts.

export interface FeedItem extends Video {
  /** what put it here: similar to the song `ref` (mix), or by the channel `ref` */
  why: { kind: 'mix' | 'channel'; ref: string }
}
export interface FeedShelf {
  kind: 'seed' | 'channel'
  ref: string
  items: FeedItem[]
}
interface FeedReply {
  forYou: FeedItem[]
  shelves: FeedShelf[]
  failed: number
}

/** The server can switch the feed off with -feed=false; /api/info says so. */
export const feedAvailable = ref(false)

export type FeedStatus = 'idle' | 'loading' | 'ready' | 'error'
export const status = ref<FeedStatus>('idle')
export const forYou = ref<FeedItem[]>([])
export const shelves = ref<FeedShelf[]>([])
export const error = ref('')
/** What the feed is built from: this device's taste, the room's recent songs while it has none, or nothing yet. */
export const basis = ref<'taste' | 'room' | 'none'>('none')

const MAX_EXCLUDE = 150
const STALE_MS = 10 * 60_000
const SETTLE_MS = 20_000

let loadedAt = 0
let loadedSig = ''
let seq = 0
let ctl: AbortController | null = null

interface Built {
  url: string
  sig: string
  basis: 'taste' | 'room' | 'none'
}

function build(): Built {
  const room = useRoom()
  const p = profile.value
  const seeds = p.seeds.map((s) => ({ v: s.v, w: s.w }))
  let from: Built['basis'] = seeds.length ? 'taste' : 'none'
  if (!p.warm) {
    // not enough listening yet: borrow what the room played last
    const seen = new Set(seeds.map((s) => s.v))
    for (const it of [...(room.state?.history ?? [])].reverse()) {
      if (seen.has(it.videoId)) continue
      seen.add(it.videoId)
      seeds.push({ v: it.videoId, w: 0.5 })
      if (seeds.length >= 5) break
    }
    from = !seeds.length ? 'none' : p.liked ? 'taste' : 'room'
  }

  const exclude: string[] = []
  const add = (id?: string) => id && !exclude.includes(id) && exclude.push(id)
  // what is on now, queued, or just played in the room is never "new"
  add(room.state?.current?.videoId)
  for (const it of room.state?.queue ?? []) add(it.videoId)
  for (const it of [...(room.state?.history ?? [])].reverse().slice(0, 20)) add(it.videoId)
  for (const id of p.exclude) add(id)

  const q = new URLSearchParams()
  if (seeds.length) q.set('s', seeds.map((s) => `${s.v}:${s.w.toFixed(2)}`).join(','))
  if (p.channels.length) q.set('c', p.channels.map((c) => `${c.id}:${c.w.toFixed(2)}`).join(','))
  if (exclude.length) q.set('x', exclude.slice(0, MAX_EXCLUDE).join(','))
  if (p.avoid.length) q.set('a', p.avoid.join(','))
  return { url: apiUrl(`/api/feed?${q}`), sig: [...seeds.map((s) => s.v), ...p.channels.map((c) => c.id)].join(), basis: from }
}

const wait = (ms: number) => new Promise((r) => window.setTimeout(r, ms))

/** Ask the server for the feed. A newer call replaces one still running. */
export async function loadFeed() {
  if (!feedAvailable.value) return
  const b = build()
  basis.value = b.basis
  if (b.basis === 'none') {
    // nothing to go on: say so, show nothing
    forYou.value = []
    shelves.value = []
    status.value = 'ready'
    error.value = ''
    loadedAt = Date.now()
    loadedSig = b.sig
    return
  }
  const mine = ++seq
  ctl?.abort()
  ctl = new AbortController()
  const signal = ctl.signal
  status.value = 'loading'
  error.value = ''
  try {
    let res = await fetch(b.url, { signal })
    if (res.status === 429) {
      // asked twice within the server's two second gap (tab shown, taste changed)
      await wait(2300)
      if (mine !== seq) return
      res = await fetch(b.url, { signal })
    }
    if (mine !== seq) return
    if (res.status === 404 || res.status === 405) {
      feedAvailable.value = false
      return
    }
    if (!res.ok) throw new Error(res.status === 429 ? 'Too many requests, try again in a moment' : `HTTP ${res.status}`)
    const data = (await res.json()) as FeedReply
    if (mine !== seq) return
    // songs turned down while this was loading stay out
    const gone = new Set(profile.value.exclude)
    const keep = (it: FeedItem) => !gone.has(it.videoId)
    forYou.value = data.forYou.filter(keep)
    shelves.value = data.shelves.map((s) => ({ ...s, items: s.items.filter(keep) })).filter((s) => s.items.length >= 3)
    if (!data.forYou.length && data.failed) throw new Error('YouTube did not answer')
    status.value = 'ready'
    loadedAt = Date.now()
    loadedSig = b.sig
  } catch (e) {
    if (mine !== seq || (e as Error).name === 'AbortError') return
    error.value = (e as Error).message || 'Could not load the feed'
    status.value = 'error'
  }
}

/** Load when there is nothing yet, the taste moved on since, or it is old. */
export function ensureFresh() {
  if (!feedAvailable.value || status.value === 'loading') return
  const age = Date.now() - loadedAt
  if (!loadedAt || age > STALE_MS || (build().sig !== loadedSig && age > SETTLE_MS)) void loadFeed()
}

/** "Not interested": gone now, never suggested again, its channel counts against. */
export function dismiss(it: FeedItem) {
  hide({ videoId: it.videoId, title: it.title, channel: it.channel, channelId: it.channelId || undefined, duration: it.duration })
  forYou.value = forYou.value.filter((x) => x.videoId !== it.videoId)
  shelves.value = shelves.value
    .map((s) => ({ ...s, items: s.items.filter((x) => x.videoId !== it.videoId) }))
    .filter((s) => s.items.length >= 3)
}

/** The title of a song the feed was seeded from: this device's own, else the room's. */
function seedTitle(id: string): { title: string; own: boolean } | null {
  const own = songOf(id)
  if (own) return { title: songName(own.title), own: true }
  const room = useRoom()
  const it = [...(room.state?.history ?? [])].reverse().find((x) => x.videoId === id) ?? (room.state?.current?.videoId === id ? room.state.current : null)
  return it ? { title: songName(it.title), own: false } : null
}

function channelName(id: string, fallback: string): string {
  const c = profile.value.channels.find((x) => x.id === id)
  return c?.name || artistName(fallback)
}

/** Why a song is in the feed, in words. */
export function reasonText(it: FeedItem): string {
  if (it.why.kind === 'mix') {
    const s = seedTitle(it.why.ref)
    if (!s) return 'Similar to songs you play'
    return `${s.own ? 'Because you played' : 'Because the room played'} ${s.title}`
  }
  const name = channelName(it.why.ref, it.channel)
  return name ? `From ${name}, an artist you play` : 'From an artist you play'
}

export function shelfTitle(s: FeedShelf): string {
  if (s.kind === 'seed') {
    const t = seedTitle(s.ref)
    return t ? `${t.own ? 'Because you played' : 'Because the room played'} ${t.title}` : 'Similar to songs you play'
  }
  const first = s.items[0]
  const name = channelName(s.ref, first?.channel ?? '')
  return name ? `More from ${name}` : 'More from an artist you play'
}

export const hasFeed = computed(() => forYou.value.length > 0 || shelves.value.length > 0)
