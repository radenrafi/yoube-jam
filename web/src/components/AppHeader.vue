<script setup lang="ts">
import { useRoom } from '../stores/room'
import Icon from './Icon.vue'

const room = useRoom()
const emit = defineEmits<{ rename: [] }>()
</script>

<template>
  <div class="flex h-14 items-center gap-2.5">
    <div
      class="flex h-8 w-8 items-center justify-center rounded-[10px] bg-accent-fill text-accent-fg shadow-[inset_0_1px_0_rgb(255_255_255/0.3),0_6px_16px_-6px_rgb(225_29_72/0.8)]"
    >
      <Icon name="play" :size="15" />
    </div>
    <span class="text-[17px] font-semibold tracking-[-0.01em]">Yoube Jam</span>
    <span
      class="ml-0.5 h-2 w-2 rounded-full"
      :class="room.connected ? 'bg-emerald-400 shadow-[0_0_0_3px_rgb(52_211_153/0.18)]' : 'animate-pulse bg-amber-400'"
      role="status"
      :aria-label="room.connected ? 'Terhubung' : 'Menghubungkan…'"
      :title="room.connected ? 'Terhubung' : 'Menghubungkan…'"
    />
    <div class="flex-1" />
    <span v-if="room.isHost" class="hidden items-center gap-1 text-xs font-medium text-muted sm:flex">
      <Icon name="crown" :size="14" /> host
    </span>
    <button
      class="press fill-glass flex h-9 items-center gap-2 rounded-full py-1 pl-1 pr-3 text-sm font-medium hover:bg-white/[0.12]"
      aria-label="Ganti nama"
      @click="emit('rename')"
    >
      <span class="flex h-7 w-7 items-center justify-center rounded-full bg-white/[0.12] text-xs font-semibold uppercase">
        {{ (room.name || '?').slice(0, 1) }}
      </span>
      <span class="max-w-28 truncate">{{ room.name || 'Nama' }}</span>
    </button>
  </div>
</template>
