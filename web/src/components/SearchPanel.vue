<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, ref, watch } from 'vue'
import type { PlaylistHit, PlaylistInfo, Video } from '../api/protocol'
import { useRoom } from '../stores/room'
import { fmtCount, fmtTime, fmtViews, interleave, looksLikePlaylist, looksLikeYouTube } from '../util'
import Icon from './Icon.vue'

const room = useRoom()
const input = ref<HTMLInputElement>()
defineExpose({ focus: () => input.value?.focus() })
const q = ref('')
const results = ref<Video[]>([])
const loading = ref(false)
const error = ref('')
const isPlaylist = computed(() => looksLikePlaylist(q.value))
const isLink = computed(() => !isPlaylist.value && looksLikeYouTube(q.value))
const playlist = ref<PlaylistInfo | null>(null)
const hits = ref<PlaylistHit[]>([])
const rows = computed(() => interleave(results.value, hits.value))
// keyword search pages (server caps them at 8 x 12)
const PAGE = 12
const MAX_RESULTS = 96
let offset = 0
const more = ref(false)
const loadingMore = ref(false)
const moreError = ref('')
const capped = computed(() => !more.value && offset >= MAX_RESULTS)
// results to come back to after opening a playlist found by search
let backup: { q: string; results: Video[]; hits: PlaylistHit[]; offset: number; more: boolean } | null = null
const canBack = ref(false)
let restoring = false
const playlistTotal = computed(() => results.value.reduce((s, v) => s + (v.duration || 0), 0))
const canAdd = computed(() => room.can('queue'))
// empty state: recently played, newest first, one per video
const recent = computed(() => {
  const seen = new Set<string>()
  return [...(room.state?.history ?? [])].reverse().filter((it) => !seen.has(it.videoId) && seen.add(it.videoId)).slice(0, 8)
})

let timer: number | undefined
let latest = 0

function resetPages() {
  offset = 0
  more.value = false
  loadingMore.value = false
  moreError.value = ''
}

async function run(query: string) {
  const mine = ++latest
  loading.value = true
  error.value = ''
  resetPages()
  const res = await room.search(query)
  if (mine !== latest) return
  loading.value = false
  results.value = res.items
  playlist.value = res.playlist ?? null
  hits.value = res.playlists ?? []
  playlistAdded.value = false
  offset = PAGE
  more.value = !res.error && !res.playlist && !!res.more
  if (res.error) error.value = res.error
  recheck()
}

// next page of the same keyword search; a newer query makes the reply stale
async function loadMore() {
  if (!more.value || loading.value || loadingMore.value || isPlaylist.value) return
  const mine = latest
  const query = q.value.trim()
  loadingMore.value = true
  moreError.value = ''
  const res = await room.search(query, offset)
  // typing restarts paging (latest only moves once the debounce fires)
  if (mine !== latest || query !== q.value.trim()) return
  loadingMore.value = false
  if (res.error) {
    moreError.value = res.error
    return
  }
  const seen = new Set(results.value.map((v) => v.videoId))
  results.value = [...results.value, ...res.items.filter((v) => !seen.has(v.videoId) && seen.add(v.videoId))]
  offset += PAGE
  more.value = !!res.more
  recheck()
}

// load the next page while the end of the list is within 300px of view;
// works for the phone's page scroll and the desktop panel's own scroll
const sentinel = ref<HTMLElement>()
const io = new IntersectionObserver((entries) => {
  if (entries.some((e) => e.isIntersecting)) loadMore()
}, { rootMargin: '0px 0px 300px 0px' })
watch(sentinel, (el, old) => {
  if (old) io.unobserve(old)
  if (el) io.observe(el)
})
// re-observing fires a fresh callback, so a short list that still shows the
// sentinel keeps loading instead of waiting for a scroll that cannot happen
function recheck() {
  nextTick(() => {
    const el = sentinel.value
    if (!el) return
    io.unobserve(el)
    io.observe(el)
  })
}
onBeforeUnmount(() => io.disconnect())

watch(q, (v) => {
  window.clearTimeout(timer)
  if (restoring) {
    restoring = false
    return
  }
  if (!backup?.q || v !== `https://www.youtube.com/playlist?list=${openedId}`) {
    backup = null
    canBack.value = false
  }
  hits.value = []
  resetPages()
  const s = v.trim()
  playlist.value = null
  if (s && looksLikePlaylist(s)) {
    run(s) // a pasted link: no need to wait for more typing
    return
  }
  if (!s || looksLikeYouTube(s)) {
    latest++
    loading.value = false
    results.value = []
    return
  }
  timer = window.setTimeout(() => run(s), 450)
})

let openedId = ''
function openPlaylist(h: PlaylistHit) {
  backup = { q: q.value, results: results.value, hits: hits.value, offset, more: more.value }
  openedId = h.id
  canBack.value = true
  q.value = `https://www.youtube.com/playlist?list=${h.id}`
}

function back() {
  const b = backup
  if (!b) return
  window.clearTimeout(timer)
  latest++
  restoring = true
  backup = null
  canBack.value = false
  q.value = b.q
  playlist.value = null
  playlistAdded.value = false
  loading.value = false
  error.value = ''
  results.value = b.results
  hits.value = b.hits
  offset = b.offset
  more.value = b.more
  recheck()
}

function submit() {
  const s = q.value.trim()
  if (!s) return
  if (isLink.value) {
    addLink(false)
    return
  }
  window.clearTimeout(timer)
  run(s)
}

function addLink(next: boolean) {
  room.send('queue.add', { input: q.value.trim(), next })
  q.value = ''
}

const added = ref(new Set<string>())
function add(v: Video, next: boolean) {
  room.send('queue.add', { videoId: v.videoId, title: v.title, channel: v.channel, duration: v.duration, views: v.views, next })
  added.value = new Set(added.value).add(v.videoId)
}

const playlistAdded = ref(false)
function addAll(next: boolean) {
  const items = results.value.map(({ videoId, title, channel, duration, views }) => ({ videoId, title, channel, duration, views }))
  room.send('queue.addMany', { items, next })
  playlistAdded.value = true
  added.value = new Set([...added.value, ...items.map((it) => it.videoId)])
}
</script>

<template>
  <div class="space-y-3">
    <form class="relative" role="search" @submit.prevent="submit">
      <Icon name="search" :size="18" class="pointer-events-none absolute left-4 top-1/2 -translate-y-1/2 text-muted" />
      <input
        ref="input"
        v-model="q"
        type="search"
        enterkeyhint="search"
        aria-label="Cari lagu atau tempel link YouTube"
        placeholder="Cari lagu atau tempel link YouTube"
        class="fill-glass h-12 w-full rounded-full pl-11 pr-4 text-[16px] outline-none transition-shadow placeholder:text-muted focus:shadow-[inset_0_0_0_1.5px_rgb(255_255_255/0.7)] focus-visible:outline-none"
      />
    </form>

    <p v-if="!canAdd" class="flex items-center gap-1 px-1 text-[13px] text-muted">
      <Icon name="lock" :size="12" /> Host mengunci antrian. Kamu tetap bisa mencari.
    </p>

    <div v-if="isLink" class="fill-glass flex items-center gap-2 rounded-[22px] p-2 pl-4">
      <Icon name="link" class="text-muted" />
      <span class="min-w-0 flex-1 truncate text-sm">Link YouTube terdeteksi</span>
      <button
        class="press h-10 rounded-full px-3.5 text-sm font-medium text-muted hover:bg-white/10 hover:text-fg disabled:opacity-40"
        :disabled="!canAdd"
        @click="addLink(true)"
      >
        Berikutnya
      </button>
      <button
        class="press h-10 rounded-full bg-accent-fill px-4 text-sm font-semibold text-accent-fg shadow-[inset_0_1px_0_rgb(255_255_255/0.3)] disabled:opacity-40"
        :disabled="!canAdd"
        @click="addLink(false)"
      >
        Tambah
      </button>
    </div>

    <div v-if="loading" class="space-y-1" aria-busy="true" :aria-label="isPlaylist ? 'Memuat playlist' : 'Mencari'">
      <p v-if="isPlaylist" class="flex items-center gap-1.5 px-1 text-[13px] text-muted">
        <Icon name="list" :size="14" /> Memuat playlist…
      </p>
      <div v-for="i in 5" :key="i" class="flex animate-pulse gap-3 p-1.5">
        <div class="h-12 w-20 rounded-[10px] bg-white/[0.08]" />
        <div class="flex-1 space-y-2 py-1.5">
          <div class="h-3 w-3/4 rounded-full bg-white/[0.08]" />
          <div class="h-3 w-1/3 rounded-full bg-white/[0.08]" />
        </div>
      </div>
    </div>

    <p v-else-if="error" class="fill-glass rounded-[18px] p-3 text-sm text-muted">
      {{ isPlaylist ? 'Playlist tidak bisa dibuka' : 'Pencarian gagal' }}: {{ error }}
    </p>

    <div v-else-if="!results.length && !isLink && !q.trim()" class="space-y-2 pt-1">
      <template v-if="recent.length">
        <h2 class="px-1 text-[15px] font-semibold">Baru diputar</h2>
        <ul class="space-y-0.5">
          <li
            v-for="it in recent"
            :key="it.videoId"
            class="flex items-center gap-3 rounded-[18px] p-1.5 transition-colors hover:bg-white/[0.06]"
          >
            <img :src="it.thumb" alt="" class="h-12 w-20 shrink-0 rounded-[10px] object-cover" loading="lazy" />
            <div class="min-w-0 flex-1">
              <p class="break-words text-[15px] font-medium leading-snug">{{ it.title }}</p>
              <p class="truncate text-[13px] text-muted">{{ it.channel }}</p>
            </div>
            <button
              class="press flex h-11 w-11 shrink-0 items-center justify-center rounded-full transition disabled:opacity-40"
              :class="added.has(it.videoId) ? 'text-accent' : 'text-fg hover:bg-white/10'"
              :aria-label="`Tambah lagi ke antrian: ${it.title}`"
              title="Tambah lagi ke antrian"
              :disabled="!canAdd"
              @click="add(it, false)"
            >
              <Icon :name="added.has(it.videoId) ? 'check' : 'plus'" :size="20" />
            </button>
          </li>
        </ul>
      </template>
      <p v-else class="px-1 py-6 text-center text-[15px] text-muted">Ketik judul, artis, atau tempel link.</p>
    </div>

    <div v-else-if="playlist && !results.length" class="fill-glass rounded-[18px] p-3 text-sm text-muted">
      Playlist ini kosong atau semua videonya privat.
    </div>

    <template v-else>
    <section
      v-if="playlist"
      class="fill-glass flex flex-col gap-3 rounded-[22px] p-3"
      aria-label="Playlist"
    >
      <button
        v-if="canBack"
        class="press -mb-1 flex h-11 items-center gap-1 self-start rounded-full pl-2 pr-3.5 text-sm font-medium text-muted hover:bg-white/10 hover:text-fg"
        @click="back"
      >
        <Icon name="chevronLeft" :size="18" /> Hasil pencarian
      </button>
      <div class="flex items-start gap-3">
        <img :src="results[0].thumb" alt="" class="h-12 w-20 shrink-0 rounded-[10px] object-cover" />
        <div class="min-w-0 flex-1">
          <h2 class="break-words text-[15px] font-semibold leading-snug">{{ playlist.title || 'Playlist' }}</h2>
          <p class="text-[13px] tabular-nums text-muted">
            {{ results.length }} lagu<span v-if="playlistTotal"> · {{ fmtTime(playlistTotal) }}</span>
          </p>
        </div>
      </div>
      <div class="flex gap-2">
        <button
          class="press h-11 flex-1 whitespace-nowrap rounded-full px-3.5 text-sm font-medium text-muted hover:bg-white/10 hover:text-fg disabled:opacity-40"
          :disabled="!canAdd || playlistAdded"
          @click="addAll(true)"
        >
          Putar berikutnya
        </button>
        <button
          class="press flex h-11 flex-1 items-center justify-center gap-1.5 whitespace-nowrap rounded-full bg-accent-fill px-4 text-sm font-semibold text-accent-fg shadow-[inset_0_1px_0_rgb(255_255_255/0.3)]"
          :class="{ 'opacity-40': !canAdd }"
          :disabled="!canAdd || playlistAdded"
          @click="addAll(false)"
        >
          <Icon :name="playlistAdded ? 'check' : 'plus'" :size="18" />
          {{ playlistAdded ? 'Ditambahkan' : 'Tambah semua' }}
        </button>
      </div>
    </section>

    <ul class="space-y-0.5">
      <li
        v-for="row in rows"
        :key="'list' in row ? 'pl:' + row.list.id : row.song.videoId"
        class="rounded-[18px] transition-colors hover:bg-white/[0.06]"
      >
        <button
          v-if="'list' in row"
          class="press flex w-full items-center gap-3 rounded-[18px] p-1.5 text-left"
          :aria-label="`Buka playlist: ${row.list.title}`"
          @click="openPlaylist(row.list)"
        >
          <div class="relative h-12 w-20 shrink-0 overflow-hidden rounded-[10px] bg-white/[0.08]">
            <img v-if="row.list.thumb" :src="row.list.thumb" alt="" class="h-full w-full object-cover" loading="lazy" />
            <Icon v-else name="list" :size="22" class="absolute inset-0 m-auto text-muted" />
          </div>
          <div class="min-w-0 flex-1">
            <p class="break-words text-[15px] font-medium leading-snug">{{ row.list.title }}</p>
            <p class="flex min-w-0 items-center gap-1.5 text-[13px] text-muted">
              <Icon name="list" :size="13" class="opacity-80" /><span class="shrink-0">Playlist</span>
              <span v-if="row.list.channel" class="truncate">· {{ row.list.channel }}</span>
            </p>
          </div>
          <Icon name="chevronRight" :size="20" class="mr-2 text-muted" />
        </button>
        <div v-else class="flex items-center gap-3 p-1.5">
        <div class="relative shrink-0">
          <img :src="row.song.thumb" alt="" class="h-12 w-20 rounded-[10px] object-cover" loading="lazy" />
          <span
            v-if="row.song.duration"
            class="absolute bottom-1 right-1 rounded-md bg-black/70 px-1 text-[10px] font-medium tabular-nums text-white"
          >
            {{ fmtTime(row.song.duration) }}
          </span>
        </div>
        <div class="min-w-0 flex-1">
          <p class="break-words text-[15px] font-medium leading-snug">{{ row.song.title }}</p>
          <p class="flex min-w-0 items-center gap-2 text-[13px] text-muted">
            <span class="truncate">{{ row.song.channel }}</span>
            <span v-if="row.song.views" class="flex shrink-0 items-center gap-1 tabular-nums" :title="fmtViews(row.song.views)">
              <Icon name="eye" :size="13" class="opacity-80" /><span class="sr-only">Ditonton </span>{{ fmtCount(row.song.views) }}
            </span>
          </p>
        </div>
        <div class="flex shrink-0 items-center">
          <button
            class="press flex h-11 w-11 items-center justify-center rounded-full text-muted hover:bg-white/10 hover:text-fg disabled:opacity-40"
            :aria-label="`Putar berikutnya: ${row.song.title}`"
            title="Putar berikutnya"
            :disabled="!canAdd"
            @click="add(row.song, true)"
          >
            <Icon name="playnext" :size="18" />
          </button>
          <button
            class="press flex h-11 w-11 items-center justify-center rounded-full transition disabled:opacity-40"
            :class="added.has(row.song.videoId) ? 'text-accent' : 'text-fg hover:bg-white/10'"
            :aria-label="`Tambah ke antrian: ${row.song.title}`"
            title="Tambah ke antrian"
            :disabled="!canAdd"
            @click="add(row.song, false)"
          >
            <Icon :name="added.has(row.song.videoId) ? 'check' : 'plus'" :size="20" />
          </button>
        </div>
        </div>
      </li>
    </ul>

    <template v-if="!playlist && results.length">
      <div v-if="loadingMore" class="space-y-1" aria-busy="true" aria-label="Memuat hasil lain">
        <div v-for="i in 2" :key="i" class="flex animate-pulse gap-3 p-1.5">
          <div class="h-12 w-20 rounded-[10px] bg-white/[0.08]" />
          <div class="flex-1 space-y-2 py-1.5">
            <div class="h-3 w-3/4 rounded-full bg-white/[0.08]" />
            <div class="h-3 w-1/3 rounded-full bg-white/[0.08]" />
          </div>
        </div>
      </div>
      <div v-else-if="moreError" class="fill-glass flex items-center gap-3 rounded-[18px] p-3">
        <p class="min-w-0 flex-1 text-sm text-muted">Hasil berikutnya gagal dimuat: {{ moreError }}</p>
        <button
          class="press h-9 shrink-0 rounded-full bg-white/[0.07] px-3.5 text-[13px] font-medium text-muted hover:bg-white/10 hover:text-fg"
          @click="loadMore"
        >
          Coba lagi
        </button>
      </div>
      <p v-else-if="!more" class="px-1 py-3 text-center text-[13px] text-muted">
        {{ capped ? 'Belum ketemu? Coba kata kunci lain.' : 'Tidak ada hasil lagi.' }}
      </p>
      <div v-if="more" ref="sentinel" aria-hidden="true" class="h-px" />
    </template>
    </template>
  </div>
</template>
