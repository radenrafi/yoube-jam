<script setup lang="ts">
// What is playing: the full title, the video's facts, who added it, and the
// lock or vote badge. Shown in the phone sheet (inside NowPlaying) and in the
// desktop "Sedang diputar" column.
import { computed } from 'vue'
import { useRoom } from '../stores/room'
import { fmtAgo, fmtViews } from '../util'
import ChannelLink from './ChannelLink.vue'
import Icon from './Icon.vue'

// compact: the narrow desktop column, where the title steps down to headline size
defineProps<{ compact?: boolean }>()

const room = useRoom()
const cur = computed(() => room.state?.current ?? null)
</script>

<template>
  <div class="flex min-w-0 items-start gap-3">
    <div class="min-w-0 flex-1">
      <h1
        class="text-balance break-words font-semibold leading-tight"
        :class="compact ? 'text-[20px] tracking-[-0.015em]' : 'text-[22px] tracking-[-0.02em] lg:text-[26px]'"
      >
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
      <p v-else class="mt-1 text-[15px] text-muted" :class="compact ? '' : 'truncate'">Tambahkan lagu dari tab Cari.</p>
    </div>
    <!-- while the song that just came in is lined up beat to beat with the last one -->
    <Transition name="beat">
      <span
        v-if="room.state?.beatSync"
        class="fill-glass mt-1 flex shrink-0 items-center gap-1.5 rounded-full px-2.5 py-1 text-xs text-fg"
        title="Ketukan lagu ini diselaraskan dengan lagu sebelumnya"
      >
        <span class="beat-dot h-1.5 w-1.5 rounded-full bg-fg" aria-hidden="true" />
        Beat sync
      </span>
    </Transition>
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
</template>

<style scoped>
.beat-enter-active,
.beat-leave-active {
  transition:
    opacity 0.4s ease,
    transform 0.4s ease;
}
.beat-enter-from,
.beat-leave-to {
  opacity: 0;
  transform: translateY(-4px);
}
@media (prefers-reduced-motion: no-preference) {
  .beat-dot {
    animation: beat-pulse 0.5s ease-in-out infinite alternate;
  }
}
@keyframes beat-pulse {
  from {
    opacity: 0.35;
  }
  to {
    opacity: 1;
  }
}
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
