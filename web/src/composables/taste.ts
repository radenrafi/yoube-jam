import { computed, ref } from 'vue'

// What this device likes, learned from what it listens to. It lives in this
// browser only (localStorage): the server is told a few weighted ids when the
// feed is asked for, and keeps nothing.
//
// Every song carries one number, its affinity: each event adds a weight and
// the sum fades with a 45 day half-life, so last week counts more than last
// year and a phase ends by itself. Repeats add less each time, so one song
// played on loop does not become the whole taste.

const KEY = 'yoube.taste'
const ON_KEY = 'yoube.taste.on'
const HALF_LIFE_DAYS = 45
const DAY = 86_400_000
const MAX_SONGS = 300
const MAX_HIDDEN = 500
const POSITIVE = 0.6 // affinity from which a song counts as liked
const RECENT_EXCLUDE_DAYS = 30

export interface TasteSong {
  v: string
  title: string
  channel: string
  channelId?: string
  dur: number
  bpm?: number
  /** affinity as of `at` */
  aff: number
  at: number
  /** last event of any kind (ms): what was heard lately is not suggested again */
  last: number
}

interface Down {
  n: number
  at: number
}

interface Stored {
  v: 1
  songs: Record<string, TasteSong>
  /** "not interested": video id -> when */
  hidden: Record<string, number>
  /** "not interested" per channel id: songs of it were turned down */
  down: Record<string, Down>
}

/** What an event says about a song, enough to remember it. */
export interface SongMeta {
  videoId: string
  title: string
  channel: string
  channelId?: string
  duration: number
  bpm?: number
}

function empty(): Stored {
  return { v: 1, songs: {}, hidden: {}, down: {} }
}

function load(): Stored {
  try {
    const raw = JSON.parse(localStorage.getItem(KEY) ?? 'null') as Stored | null
    if (raw && raw.v === 1 && raw.songs && raw.hidden && raw.down) return raw
  } catch {
    /* unreadable or private mode: start empty */
  }
  return empty()
}

let data = load()
/** Bumped on every change, so computed values over `data` update. */
const rev = ref(0)

let saveTimer = 0
function save() {
  rev.value++
  window.clearTimeout(saveTimer)
  saveTimer = window.setTimeout(flush, 600)
}
/** Write now (also when the page is going away). */
export function flush() {
  window.clearTimeout(saveTimer)
  try {
    localStorage.setItem(KEY, JSON.stringify(data))
  } catch {
    /* full or private mode: the taste then lasts for this visit only */
  }
}
if (typeof window !== 'undefined') window.addEventListener('pagehide', flush)

// --- the learning switch ---

function loadOn(): boolean {
  try {
    return localStorage.getItem(ON_KEY) !== '0'
  } catch {
    return true
  }
}
export const learning = ref(loadOn())
export function setLearning(on: boolean) {
  learning.value = on
  try {
    localStorage.setItem(ON_KEY, on ? '1' : '0')
  } catch {
    /* ignore */
  }
}

// --- decay ---

const fade = (ms: number) => Math.pow(0.5, Math.max(0, ms) / (HALF_LIFE_DAYS * DAY))
const aff = (s: TasteSong, now: number) => s.aff * fade(now - s.at)
const downNow = (d: Down, now: number) => d.n * fade(now - d.at)

// --- events ---

function remember(m: SongMeta, now: number): TasteSong {
  let s = data.songs[m.videoId]
  if (!s) {
    s = { v: m.videoId, title: m.title, channel: m.channel, dur: m.duration, aff: 0, at: now, last: now }
    data.songs[m.videoId] = s
  }
  // metadata can improve later (a channel id the first sighting lacked)
  s.title = m.title || s.title
  s.channel = m.channel || s.channel
  if (m.channelId) s.channelId = m.channelId
  if (m.duration > 0) s.dur = m.duration
  if (m.bpm) s.bpm = m.bpm
  return s
}

/** Add `w` to a song's affinity. A repeat of a song already liked adds less. */
function bump(m: SongMeta, w: number, now: number) {
  if (!learning.value || !m.videoId) return
  const s = remember(m, now)
  const cur = aff(s, now)
  const eff = w > 0 ? w / (1 + 0.5 * Math.max(0, cur)) : w
  s.aff = Math.max(-3, Math.min(3, cur + eff))
  s.at = s.last = now
  prune(now)
  save()
}

/** Keep the strongest and the newest songs. */
function prune(now: number) {
  const all = Object.values(data.songs)
  if (all.length > MAX_SONGS) {
    all.sort((a, b) => Math.abs(aff(b, now)) + (b.last > now - 7 * DAY ? 1 : 0) - (Math.abs(aff(a, now)) + (a.last > now - 7 * DAY ? 1 : 0)))
    for (const s of all.slice(MAX_SONGS)) delete data.songs[s.v]
  }
  const hid = Object.entries(data.hidden)
  if (hid.length > MAX_HIDDEN) {
    hid.sort((a, b) => b[1] - a[1])
    for (const [id] of hid.slice(MAX_HIDDEN)) delete data.hidden[id]
  }
}

/** How a finished listen reads: the weight of one song heard (or skipped). */
export interface Listen {
  /** seconds actually heard while playing */
  heard: number
  /** furthest position reached (seconds) */
  reached: number
  /** where in the song this device started to listen: > 0 = it joined or reloaded mid-song */
  from: number
}

/**
 * The weight a listen is worth, null when it says nothing. A song heard
 * through is the strongest signal; one left within seconds is a mild no;
 * joining halfway never counts against a song.
 */
export function listenWeight(dur: number, l: Listen): number | null {
  if (dur > 0 && dur < 30) return null // a clip, a jingle
  const joined = l.from > 8
  const span = dur > 0 ? Math.max(dur - (joined ? l.from : 0), 10) : 210
  const ratio = l.heard / span
  const ended = dur > 0 && l.reached >= dur - 10
  if (ended || ratio >= 0.8) return 1
  if (ratio >= 0.4) return 0.5
  if (!joined && l.heard < 30 && ratio < 0.2) return l.heard < 4 ? -0.4 : -0.6 // skipped
  if (l.heard < 8) return null
  return 0.15
}

/** A song this device listened to ended or was left. */
export function noteListen(m: SongMeta, l: Listen, now = Date.now()) {
  const w = listenWeight(m.duration, l)
  if (w !== null) bump(m, w, now)
}

/** The device put songs in the queue itself: the clearest "I want this". */
export function noteQueued(items: SongMeta[], next: boolean, now = Date.now()) {
  // a whole playlist added at once says less about each song
  const w = (next ? 1.5 : 1.2) / (items.length > 3 ? 3 : 1)
  for (const it of items) bump(it, w, now)
}

/** "Not interested": the song never returns, and its channel counts against. */
export function hide(m: SongMeta, now = Date.now()) {
  if (!m.videoId) return
  data.hidden[m.videoId] = now
  if (m.channelId) {
    const d = data.down[m.channelId]
    data.down[m.channelId] = { n: (d ? downNow(d, now) : 0) + 1, at: now }
  }
  const s = data.songs[m.videoId]
  if (s) {
    s.aff = Math.min(aff(s, now), 0) - 1
    s.at = now
  }
  prune(now)
  save()
}

/** Erase everything this device learned. */
export function forget() {
  data = empty()
  save()
  flush()
}

/** The song as remembered, for wording the feed ("Because you played …"). */
export function songOf(videoId: string): TasteSong | undefined {
  void rev.value
  return data.songs[videoId]
}

// --- the profile the feed is asked with ---

export interface Profile {
  /** songs to start mixes from, strongest first; w is 0..1 */
  seeds: { v: string; w: number }[]
  channels: { id: string; name: string; w: number }[]
  /** ids not to suggest: heard lately, and turned down */
  exclude: string[]
  /** channels turned down more than once */
  avoid: string[]
  /** how many songs it is liked for */
  liked: number
  /** enough to say "for you" */
  warm: boolean
  /** typical tempo of what is liked, null when too few songs have one */
  tempo: number | null
  /** names of the channels it plays most, cleaned for showing */
  artists: string[]
}

/** "Daft Punk - Topic", "AdeleVEVO", "Artist Official" -> the name. */
export function artistName(channel: string): string {
  return channel
    .replace(/\s*-\s*Topic$/i, '')
    .replace(/\s*VEVO$/i, '')
    .replace(/\s+Official(?:\s+Channel)?$/i, '')
    .trim()
}

/** A title without its decorations: "(Official Video)", "[HD]". */
export function shortTitle(title: string): string {
  const t = title.replace(/\s*[(\[【][^)\]】]*[)\]】]/g, '').replace(/\s{2,}/g, ' ').trim()
  return t || title
}

/** The song's name for a sentence: no decorations and no "Artist - " in front, which the reader knows. */
export function songName(title: string): string {
  const t = shortTitle(title)
  const m = /^[^-–—]{2,40}?\s[-–—]\s+(\S.*)$/.exec(t)
  return m && m[1].length >= 2 ? m[1] : t
}

export function buildProfile(now = Date.now()): Profile {
  const songs = Object.values(data.songs)
  const liked = songs
    .map((s) => ({ s, a: aff(s, now) }))
    .filter((x) => x.a >= POSITIVE && !(x.s.v in data.hidden))
    .sort((a, b) => b.a - a.a)

  // seeds: the strongest songs, at most two per channel so one artist cannot
  // be the whole feed, and the freshest liked song of the last days always in
  const top = liked[0]?.a ?? 1
  const perChannel = new Map<string, number>()
  const seeds: { v: string; w: number }[] = []
  for (const { s, a } of liked) {
    const key = s.channelId || artistName(s.channel).toLowerCase() || s.v
    const n = perChannel.get(key) ?? 0
    if (n >= 2) continue
    perChannel.set(key, n + 1)
    seeds.push({ v: s.v, w: Math.max(0.25, Math.min(1, a / top)) })
    if (seeds.length === 8) break
  }
  const fresh = liked.filter((x) => x.s.last > now - 3 * DAY).sort((a, b) => b.s.last - a.s.last)[0]
  if (fresh && !seeds.some((x) => x.v === fresh.s.v)) {
    if (seeds.length === 8) seeds.pop()
    seeds.push({ v: fresh.s.v, w: Math.max(0.5, Math.min(1, fresh.a / top)) })
  }

  // channels: where the liked songs come from
  const sums = new Map<string, { name: string; sum: number }>()
  for (const { s, a } of liked) {
    if (!s.channelId) continue
    const e = sums.get(s.channelId) ?? { name: artistName(s.channel), sum: 0 }
    e.sum += a
    sums.set(s.channelId, e)
  }
  const avoid = Object.entries(data.down)
    .filter(([, d]) => downNow(d, now) >= 2)
    .map(([id]) => id)
  const ranked = [...sums.entries()].filter(([id]) => !avoid.includes(id)).sort((a, b) => b[1].sum - a[1].sum)
  const topSum = ranked[0]?.[1].sum ?? 1
  const channels = ranked.slice(0, 5).map(([id, e]) => ({ id, name: e.name, w: Math.max(0.3, Math.min(1, e.sum / topSum)) }))

  const exclude = songs
    .filter((s) => s.last > now - RECENT_EXCLUDE_DAYS * DAY)
    .sort((a, b) => b.last - a.last)
    .map((s) => s.v)
  for (const id of Object.keys(data.hidden)) if (!exclude.includes(id)) exclude.unshift(id)

  // tempo: the median BPM of the liked songs, weighted by how much they are liked
  const withBpm = liked.filter((x) => x.s.bpm).sort((a, b) => (a.s.bpm ?? 0) - (b.s.bpm ?? 0))
  let tempo: number | null = null
  if (withBpm.length >= 4) {
    const half = withBpm.reduce((n, x) => n + x.a, 0) / 2
    let run = 0
    for (const x of withBpm) {
      run += x.a
      if (run >= half) {
        tempo = Math.round(x.s.bpm ?? 0)
        break
      }
    }
  }

  return {
    seeds,
    channels,
    exclude,
    avoid,
    liked: liked.length,
    warm: liked.length >= 2,
    tempo,
    artists: channels.slice(0, 4).map((c) => c.name).filter(Boolean),
  }
}

/** The profile, recomputed when the taste changes. */
export const profile = computed(() => {
  void rev.value
  return buildProfile()
})

/** Counts for the taste card. */
export const tasteSize = computed(() => {
  void rev.value
  return Object.keys(data.songs).length
})

/** Only for tests: start from a given state. */
export function _reset(stored?: Partial<Stored>) {
  data = { ...empty(), ...stored }
  rev.value++
}
