<script setup lang="ts">
// Lyrics laid over the video frame (same 16:9 slot). The video underneath stays
// mounted and visible-sized so the synced IFrame never stops. Synced lyrics
// follow the room clock; tapping a line seeks (when playback isn't locked).
// In sync mode a tap instead says "this line is being sung now" and shifts the
// room's lyrics timing to match.
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { fmtOffset, useLyrics, useLyricsSync } from '../composables/lyrics'
import { useRoom } from '../stores/room'
import Icon from './Icon.vue'
import LyricsPicker from './LyricsPicker.vue'
import LyricsSyncBar from './LyricsSyncBar.vue'

const room = useRoom()
const lyr = useLyrics()
const { status, synced, plain, activeIndex, source, recordId, artist, track, videoId, offset, effectiveOffset } = lyr
const canSeek = computed(() => room.can('playback'))
// Changing the room's lyrics shares the playback lock.
const canChange = computed(() => room.can('playback') && !!videoId.value)
const pickerOpen = ref(false)

const sync = useLyricsSync(lyr)
const syncing = sync.active
const canSync = computed(() => canChange.value && status.value === 'ready' && synced.value.length > 0 && recordId.value > 0)
watch(canSync, (ok) => !ok && sync.close())
const canTap = computed(() => canSeek.value || syncing.value)

function onKey(ev: KeyboardEvent) {
  if (ev.key === 'Escape' && !pickerOpen.value) sync.close()
}
watch(syncing, (on) => {
  if (on) window.addEventListener('keydown', onKey)
  else window.removeEventListener('keydown', onKey)
})
onBeforeUnmount(() => window.removeEventListener('keydown', onKey))

function tap(t: number) {
  if (syncing.value) sync.tapLine(t)
  else seekTo(t + effectiveOffset.value)
}

const scroller = ref<HTMLDivElement>()
const lineEls: (HTMLElement | null)[] = []

const reduceMotion =
  typeof window !== 'undefined' && window.matchMedia('(prefers-reduced-motion: reduce)').matches

// Reading on your own pauses auto-follow for a few seconds.
const PAUSE_MS = 4000
let pausedUntil = 0
let resumeTimer: number | undefined

function center(i: number, smooth: boolean) {
  const box = scroller.value
  const el = lineEls[i]
  if (!box || !el) return
  const top = el.offsetTop - (box.clientHeight - el.offsetHeight) / 2
  box.scrollTo({ top, behavior: smooth && !reduceMotion ? 'smooth' : 'auto' })
}

function follow(smooth = true) {
  if (activeIndex.value >= 0 && Date.now() >= pausedUntil) center(activeIndex.value, smooth)
}

function userScrolled() {
  pausedUntil = Date.now() + PAUSE_MS
  window.clearTimeout(resumeTimer)
  resumeTimer = window.setTimeout(() => follow(), PAUSE_MS + 50)
}

watch(activeIndex, () => follow())
// First paint of a track's lyrics: jump to the current line without animating.
watch(
  () => status.value === 'ready' && synced.value.length,
  async (ready) => {
    if (!ready) return
    await nextTick()
    pausedUntil = 0
    follow(false)
  },
)
onMounted(() => void nextTick(() => follow(false)))
onBeforeUnmount(() => window.clearTimeout(resumeTimer))

function seekTo(t: number) {
  if (canSeek.value) room.send('seek', { pos: t })
}

const skeleton = ['w-4/5', 'w-3/5', 'w-11/12', 'w-2/3', 'w-3/4']
</script>

<template>
  <div
    role="region"
    aria-label="Lirik"
    data-no-drag
    class="absolute inset-0 z-10 overflow-hidden rounded-[22px] bg-[#0b0a10]/90 shadow-[inset_0_0_0_0.5px_rgb(255_255_255/0.1)] lg:rounded-[28px]"
  >
    <!-- synced -->
    <div
      v-if="status === 'ready' && synced.length"
      ref="scroller"
      class="no-scrollbar relative h-full overflow-y-auto overscroll-contain px-3 [-webkit-mask-image:linear-gradient(to_bottom,transparent,black_16%,black_84%,transparent)] [mask-image:linear-gradient(to_bottom,transparent,black_16%,black_84%,transparent)] lg:px-6"
      @wheel.passive="userScrolled"
      @touchmove.passive="userScrolled"
      @keydown="userScrolled"
    >
      <div aria-hidden="true" class="h-[42%] shrink-0" />
      <button
        v-for="(l, i) in synced"
        :key="i"
        :ref="(el) => (lineEls[i] = el as HTMLElement | null)"
        type="button"
        class="block w-full rounded-[14px] px-3 py-2 text-left text-[22px] font-semibold leading-tight tracking-[-0.02em] text-balance break-words transition-colors duration-200 ease-out lg:text-[26px]"
        :class="[
          i === activeIndex ? 'text-fg' : 'text-muted',
          canTap ? 'cursor-pointer hover:bg-white/[0.06] hover:text-fg' : 'cursor-default',
          syncing && i === activeIndex ? 'shadow-[inset_0_0_0_1px_rgb(255_255_255/0.18)]' : '',
        ]"
        :aria-current="i === activeIndex ? 'true' : undefined"
        :aria-disabled="!canTap"
        :aria-description="syncing ? 'Ketuk saat baris ini dinyanyikan' : undefined"
        :tabindex="canTap ? 0 : -1"
        @click="tap(l.t)"
      >
        {{ l.text }}
      </button>
      <div aria-hidden="true" class="h-[42%] shrink-0" />
    </div>

    <!-- plain text (no trusted timestamps) -->
    <div v-else-if="status === 'ready'" class="no-scrollbar h-full overflow-y-auto overscroll-contain px-5 pb-8 pt-16 lg:px-8">
      <p class="whitespace-pre-line text-balance break-words text-[18px] font-medium leading-relaxed text-fg">{{ plain }}</p>
    </div>

    <!-- loading: skeleton lines, not a spinner -->
    <div v-else-if="status === 'loading'" class="flex h-full flex-col justify-center gap-4 px-6" aria-busy="true" aria-label="Memuat lirik">
      <span
        v-for="(w, i) in skeleton"
        :key="i"
        class="block h-6 animate-pulse rounded-full bg-white/10"
        :class="w"
        :style="{ animationDelay: i * 120 + 'ms' }"
      />
    </div>

    <!-- empty / not found -->
    <div v-else class="flex h-full flex-col items-center justify-center gap-2 px-8 text-center">
      <Icon name="lyrics" :size="28" class="text-muted" />
      <p class="text-[17px] font-semibold">
        {{ status === 'idle' ? 'Belum ada lagu' : source === 'none' ? 'Ditandai tanpa lirik' : 'Lirik tidak ditemukan' }}
      </p>
      <p class="max-w-[28ch] text-[13px] text-muted">
        {{
          status === 'idle'
            ? 'Putar lagu dulu untuk melihat liriknya.'
            : source === 'none'
              ? 'Seseorang di room menandai lagu ini tanpa lirik.'
              : 'Lagu ini belum ada di LRCLIB, atau judul videonya terlalu berbeda.'
        }}
      </p>
      <button
        v-if="status === 'none' && canChange"
        class="press fill-glass mt-2 flex h-11 items-center gap-2 rounded-full px-4 text-[13px] font-medium text-fg hover:bg-white/[0.12]"
        @click="pickerOpen = true"
      >
        <Icon name="search" :size="16" />
        Cari lirik sendiri
      </button>
    </div>

    <!-- top-left, sync mode: what a tap does now -->
    <p
      v-if="syncing"
      class="fill-glass absolute left-3 top-3 flex h-8 max-w-[calc(100%-5rem)] items-center rounded-full px-3 text-[12px] font-medium text-fg"
    >
      Ketuk baris yang sedang dinyanyikan
    </p>

    <!-- top-left: change the room's lyrics, sync them, plain-only note -->
    <div v-else-if="status === 'ready'" class="absolute left-3 top-3 flex max-w-[calc(100%-5rem)] flex-wrap items-center gap-2">
      <button
        v-if="canChange"
        class="press glass-clear flex h-11 items-center gap-1.5 rounded-full pl-3 pr-4 text-[13px] font-medium text-fg hover:bg-white/[0.12]"
        :title="source === 'manual' ? 'Dipilih manual: ' + artist + ' – ' + track : 'Lirik salah? Pilih yang benar'"
        @click="pickerOpen = true"
      >
        <Icon name="edit" :size="16" />
        Ganti lirik
      </button>
      <button
        v-if="canSync"
        class="press glass-clear flex h-11 items-center gap-1.5 rounded-full pl-3 pr-4 text-[13px] font-medium text-fg hover:bg-white/[0.12]"
        :title="offset ? 'Timing lirik digeser ' + fmtOffset(offset) : 'Baris yang menyala tidak pas? Geser timing-nya'"
        @click="sync.open()"
      >
        <Icon name="timer" :size="16" />
        Sinkron
        <span v-if="offset" class="tabular-nums text-muted">{{ fmtOffset(offset) }}</span>
      </button>
      <span
        v-if="!synced.length"
        class="fill-glass flex h-8 items-center rounded-full px-3 text-[12px] font-medium text-muted"
      >
        Tanpa penanda waktu
      </span>
    </div>

    <Transition
      enter-from-class="translate-y-2 opacity-0"
      leave-to-class="translate-y-2 opacity-0"
      enter-active-class="transition duration-300 ease-[cubic-bezier(0.16,1,0.3,1)]"
      leave-active-class="transition duration-150 ease-out"
    >
      <LyricsSyncBar
        v-if="syncing"
        :value="effectiveOffset"
        @step="sync.step"
        @reset="sync.reset"
        @close="sync.close()"
      />
    </Transition>

    <LyricsPicker
      :open="pickerOpen"
      :video-id="videoId"
      :current-id="recordId"
      :source="source"
      :artist="artist"
      :track="track"
      @close="pickerOpen = false"
    />
  </div>
</template>
