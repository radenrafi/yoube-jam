<script setup lang="ts">
import { computed } from 'vue'
import { listening, localVolume, videoPlayable } from '../composables/listen'
import { useRoom } from '../stores/room'
import Icon from './Icon.vue'

const room = useRoom()
const show = computed(() => !!room.state?.current && videoPlayable.value)
</script>

<template>
  <div v-if="show" class="flex items-center gap-2">
    <button
      class="press flex h-11 shrink-0 items-center gap-2 rounded-full px-4 text-[14px] font-semibold"
      :class="
        listening
          ? 'bg-white text-[#16141c] shadow-[0_6px_16px_-8px_rgb(0_0_0/0.6)]'
          : 'fill-glass text-fg hover:bg-white/[0.12]'
      "
      :aria-pressed="listening"
      :title="listening ? 'Matikan suara di perangkat ini' : 'Putar suara juga di perangkat ini'"
      @click="listening = !listening"
    >
      <Icon name="headphones" :size="18" />
      {{ listening ? 'Mendengar di sini' : 'Dengar di sini' }}
    </button>
    <input
      v-if="listening"
      v-model.number="localVolume"
      type="range"
      min="0"
      max="100"
      class="slider min-w-0 flex-1 lg:w-24 lg:flex-none"
      :style="{ '--pct': localVolume + '%' }"
      aria-label="Volume di perangkat ini"
    />
  </div>
</template>
