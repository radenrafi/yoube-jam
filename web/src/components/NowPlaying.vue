<script setup lang="ts">
import { computed, ref } from 'vue'
import { useRoom } from '../stores/room'
import { fmtAgo, fmtTime, fmtViews } from '../util'
import ChannelLink from './ChannelLink.vue'
import Icon from './Icon.vue'
import WaveformSeek from './WaveformSeek.vue'

const room = useRoom()
const cur = computed(() => room.state?.current ?? null)
const status = computed(() => room.state?.status ?? 'idle')
const duration = computed(() => cur.value?.duration ?? 0)
const canPlay = computed(() => room.can('playback'))
const canSeek = computed(() => canPlay.value && duration.value > 0)

const dragging = ref(false)
const dragValue = ref(0)
const shown = computed(() => (dragging.value ? dragValue.value : room.position))

let release: number | undefined
function onInput(pos: number) {
  window.clearTimeout(release)
  dragging.value = true
  dragValue.value = pos
}
function onChange(pos: number) {
  room.send('seek', { pos })
  // keep showing the target until the server confirms
  release = window.setTimeout(() => (dragging.value = false), 400)
}

function toggle() {
  if (status.value === 'playing') room.send('pause')
  else room.send('play')
}
</script>

<template>
  <section class="space-y-4">
    <div class="flex min-w-0 items-start gap-3">
      <div class="min-w-0 flex-1">
        <h1 class="text-balance break-words text-[22px] font-semibold leading-tight tracking-[-0.02em] lg:text-[26px]">
          {{ cur?.title ?? 'Tidak ada yang diputar' }}
        </h1>
        <!-- the video's facts, then who added it on a line of its own. Each dot
             hangs in the gap left of its item, so on a narrow screen the dot of
             an item that wraps falls outside the line and is clipped -->
        <template v-if="cur">
          <p class="np-facts -ml-1 mt-1 flex min-w-0 flex-wrap items-center gap-x-4 pl-1 text-[15px] text-muted">
            <ChannelLink :name="cur.channel || 'YouTube'" :id="cur.channelId" />
            <span v-if="cur.views" class="tabular-nums">{{ fmtViews(cur.views) }}</span>
            <span v-if="cur.uploaded" class="tabular-nums">{{ fmtAgo(cur.uploaded) }}</span>
          </p>
          <p v-if="cur.addedBy" class="truncate text-[13px] text-muted">Ditambah {{ cur.addedBy }}</p>
        </template>
        <p v-else class="mt-1 truncate text-[15px] text-muted">Tambahkan lagu dari tab Cari.</p>
      </div>
      <span
        v-if="room.state?.locks.playback"
        class="fill-glass mt-1 flex shrink-0 items-center gap-1 rounded-full px-2.5 py-1 text-xs text-muted"
        title="Kontrol playback dikunci host"
      >
        <Icon name="lock" :size="13" /> dikunci
      </span>
      <span
        v-else-if="room.state?.voteMode && !room.isHost"
        class="fill-glass mt-1 flex shrink-0 items-center gap-1 rounded-full px-2.5 py-1 text-xs text-muted"
        title="Kontrol playback perlu disetujui lewat vote"
      >
        <Icon name="users" :size="13" /> mode vote
      </span>
    </div>

    <div>
      <WaveformSeek :seeking="dragging ? dragValue : null" :disabled="!canSeek" @input="onInput" @change="onChange" />
      <div class="mt-1.5 flex items-center justify-between text-xs font-medium tabular-nums text-faint">
        <span>{{ fmtTime(shown) }}</span>
        <span
          v-if="room.tempo"
          class="flex items-center gap-1.5 text-muted"
          :title="room.tempo.syncing ? `Tempo asli ${Math.round(room.tempo.native)} BPM` : undefined"
        >
          {{ Math.round(room.tempo.now) }} BPM
          <span v-if="room.tempo.syncing" class="text-accent">sinkron</span>
        </span>
        <span>{{ duration > 0 ? '-' + fmtTime(Math.max(0, duration - shown)) : cur ? 'LIVE' : '0:00' }}</span>
      </div>
    </div>

    <div class="flex items-center justify-center gap-6">
      <button
        class="press flex h-14 w-14 items-center justify-center rounded-full text-fg hover:bg-white/10 disabled:opacity-35"
        :disabled="!canPlay"
        aria-label="Sebelumnya"
        @click="room.send('prev')"
      >
        <Icon name="prev" :size="28" />
      </button>
      <button
        class="press flex h-16 w-16 items-center justify-center rounded-full bg-accent-fill text-accent-fg shadow-[inset_0_1px_0_rgb(255_255_255/0.3),0_10px_30px_-8px_var(--play-glow)] hover:scale-105 disabled:opacity-40"
        :disabled="!canPlay || (!cur && !room.state?.queue.length)"
        :aria-label="status === 'playing' ? 'Jeda' : 'Putar'"
        @click="toggle"
      >
        <span
          v-if="status === 'loading'"
          class="h-6 w-6 animate-spin rounded-full border-2 border-current border-t-transparent"
        />
        <Icon v-else :name="status === 'playing' ? 'pause' : 'play'" :size="30" />
      </button>
      <button
        class="press flex h-14 w-14 items-center justify-center rounded-full text-fg hover:bg-white/10 disabled:opacity-35"
        :disabled="!canPlay || !cur"
        aria-label="Berikutnya"
        @click="room.send('next')"
      >
        <Icon name="next" :size="28" />
      </button>
    </div>
  </section>
</template>

<style scoped>
.np-facts {
  overflow-x: clip;
}
.np-facts > * + * {
  position: relative;
}
.np-facts > * + *::before {
  content: '·';
  position: absolute;
  left: -0.5rem;
  transform: translateX(-50%);
}
</style>
