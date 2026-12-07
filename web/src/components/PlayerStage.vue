<script setup lang="ts">
// The one and only player: video + now playing + host volume.
// Desktop: the centre column. Mobile (sheet): a full-screen glass sheet that
// slides off-screen when closed but stays mounted, so the synced IFrame and
// "Dengar di sini" never stop.
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { loadLyricsInfo, lyricsAvailable, showLyrics } from '../composables/lyrics'
import AmbientBackdrop from './AmbientBackdrop.vue'
import BpmTag from './BpmTag.vue'
import Icon from './Icon.vue'
import LyricsPane from './LyricsPane.vue'
import MarqueeText from './MarqueeText.vue'
import ListenControl from './ListenControl.vue'
import { useRoom } from '../stores/room'
import { fmtTime } from '../util'
import NowPlaying from './NowPlaying.vue'
import VideoPane from './VideoPane.vue'
import VolumeControl from './VolumeControl.vue'

const props = defineProps<{ sheet: boolean; open: boolean }>()
const emit = defineEmits<{ close: []; queue: [] }>()
const room = useRoom()
const upNext = computed(() => room.state?.queue[0] ?? null)
const queueLen = computed(() => room.state?.queue.length ?? 0)

const lyricsOpen = computed(() => showLyrics.value && lyricsAvailable.value)
onMounted(loadLyricsInfo)

const closeBtn = ref<HTMLButtonElement>()
const hidden = computed(() => props.sheet && !props.open)

// --- drag down to dismiss ---
const dy = ref(0)
let startY = 0
let startT = 0
let dragging = false
function down(e: PointerEvent) {
  if (!props.sheet || e.button !== 0) return
  if ((e.target as HTMLElement).closest('input, a, [data-no-drag]')) return
  if (e.currentTarget !== e.target && (e.target as HTMLElement).closest('button')) return
  dragging = true
  startY = e.clientY
  startT = performance.now()
  ;(e.currentTarget as HTMLElement).setPointerCapture(e.pointerId)
}
function move(e: PointerEvent) {
  if (dragging) dy.value = Math.max(0, e.clientY - startY)
}
function up() {
  if (!dragging) return
  dragging = false
  const v = dy.value / Math.max(1, performance.now() - startT) // px/ms
  if (dy.value > 140 || (dy.value > 40 && v > 0.6)) emit('close')
  dy.value = 0
}

function onKey(e: KeyboardEvent) {
  if (e.key === 'Escape') emit('close')
}
watch(
  () => props.sheet && props.open,
  async (on) => {
    document.documentElement.style.overflow = on ? 'hidden' : ''
    if (on) {
      window.addEventListener('keydown', onKey)
      await nextTick()
      closeBtn.value?.focus({ preventScroll: true })
    } else window.removeEventListener('keydown', onKey)
  },
)
onBeforeUnmount(() => {
  window.removeEventListener('keydown', onKey)
  document.documentElement.style.overflow = ''
})
</script>

<template>
  <section
    aria-label="Pemutar"
    :role="sheet && open ? 'dialog' : undefined"
    :aria-modal="sheet && open ? 'true' : undefined"
    :aria-hidden="hidden ? 'true' : undefined"
    :inert="hidden ? true : undefined"
    :class="
      sheet
        ? [
            'fixed inset-0 z-40 overflow-hidden rounded-t-[28px] shadow-[0_-20px_60px_-20px_rgb(0_0_0/0.8),inset_0_1px_0_rgb(255_255_255/0.16)]',
            dy ? '' : 'transition-transform duration-500 ease-glass',
            open ? '' : 'translate-y-[105%]',
          ]
        : 'flex min-h-0 flex-col overflow-y-auto'
    "
    :style="dy ? { transform: `translateY(${dy}px)` } : undefined"
  >
    <AmbientBackdrop v-if="sheet" contained :active="open" />
    <div
      :class="
        sheet
          ? 'relative flex h-full flex-col overflow-y-auto overscroll-contain px-5 pb-[calc(env(safe-area-inset-bottom)+1.5rem)] pt-[env(safe-area-inset-top)]'
          : 'contents'
      "
    >
    <!-- sheet grabber: drag down or tap to close -->
    <div
      v-if="sheet"
      class="flex shrink-0 touch-none flex-col items-center pb-2 pt-2"
      @pointerdown="down"
      @pointermove="move"
      @pointerup="up"
      @pointercancel="up"
    >
      <span class="h-1.5 w-10 rounded-full bg-white/30" />
      <div class="mt-1 flex w-full items-center">
        <button
          ref="closeBtn"
          class="press -ml-2 flex h-11 w-11 items-center justify-center rounded-full text-muted hover:bg-white/10 hover:text-fg"
          aria-label="Tutup pemutar"
          @click="emit('close')"
        >
          <Icon name="chevronDown" :size="26" />
        </button>
      </div>
    </div>

    <slot name="header" />

    <div class="mx-auto flex w-full flex-1 flex-col gap-6 pt-2 lg:max-w-[960px] lg:gap-7 lg:py-2">
      <div
        class="relative mx-auto w-full lg:w-[min(100%,calc((100dvh-26rem)*16/9))]"
        :class="sheet && !lyricsOpen ? 'touch-none' : ''"
        @pointerdown="down"
        @pointermove="move"
        @pointerup="up"
        @pointercancel="up"
      >
        <!-- Santa lands on the top edge of this box -->
        <div data-santa-pad>
          <VideoPane />
        </div>
        <LyricsPane v-if="lyricsOpen" />
        <button
          v-if="lyricsAvailable"
          data-no-drag
          class="press absolute right-3 top-3 z-20 flex h-11 w-11 items-center justify-center rounded-full"
          :class="showLyrics ? 'bg-white text-[#16141c] shadow-[0_6px_16px_-8px_rgb(0_0_0/0.6)]' : 'glass-clear text-fg hover:bg-white/[0.12]'"
          :aria-pressed="showLyrics"
          :aria-label="showLyrics ? 'Sembunyikan lirik' : 'Tampilkan lirik'"
          :title="showLyrics ? 'Sembunyikan lirik' : 'Tampilkan lirik'"
          @click="showLyrics = !showLyrics"
        >
          <Icon name="lyrics" :size="20" />
        </button>
      </div>
      <div class="mx-auto w-full space-y-5 lg:w-[min(100%,calc((100dvh-26rem)*16/9))]">
        <NowPlaying />
        <div class="flex flex-col gap-4 lg:flex-row lg:items-center lg:gap-3">
          <VolumeControl class="lg:min-w-0 lg:flex-1" />
          <ListenControl />
        </div>
      </div>
      <button
        v-if="sheet"
        class="press fill-glass mt-auto flex w-full items-center gap-3 rounded-[22px] p-2 pr-4 text-left hover:bg-white/[0.1]"
        @click="emit('queue')"
      >
        <img v-if="upNext" :src="upNext.thumb" alt="" class="h-11 w-[72px] shrink-0 rounded-[10px] object-cover" />
        <span v-else class="flex h-11 w-11 shrink-0 items-center justify-center rounded-[12px] bg-white/10 text-muted">
          <Icon name="list" :size="20" />
        </span>
        <span class="min-w-0 flex-1">
          <span class="block text-[13px] font-medium text-muted">
            {{ upNext ? `Berikutnya · ${queueLen} lagu` : 'Antrian kosong' }}
          </span>
          <MarqueeText :text="upNext ? upNext.title : 'Buka antrian untuk menambah lagu'" class="text-[15px] font-medium" />
        </span>
        <span class="flex shrink-0 flex-col items-end gap-0.5 text-[13px] text-muted">
          <span v-if="upNext?.duration" class="tabular-nums">{{ fmtTime(upNext.duration) }}</span>
          <BpmTag v-if="upNext?.bpm" :bpm="upNext.bpm" :shift="room.state?.nextSync" />
        </span>
      </button>
    </div>
    </div>
  </section>
</template>
