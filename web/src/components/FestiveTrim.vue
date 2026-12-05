<script setup lang="ts">
// Christmas trim for a glass surface: snow resting on its top rim and/or a
// string of lights. Drawn only while the host has the theme on. Pure
// decoration: no pointer events, no filters (never glass on glass).
import { useRoom } from '../stores/room'
import ChristmasLights from './ChristmasLights.vue'

withDefaults(defineProps<{ cap?: boolean; lights?: boolean; hang?: 'inside' | 'below' }>(), { hang: 'inside' })
const room = useRoom()
</script>

<template>
  <div
    v-if="room.state?.christmas"
    class="pointer-events-none absolute z-[1]"
    :class="hang === 'below' ? 'inset-x-6 top-full' : 'inset-x-0 top-0'"
    aria-hidden="true"
  >
    <!-- snow drift on the rim; the surface's rounded corners clip its ends -->
    <svg v-if="cap" class="absolute inset-x-0 top-0 h-[10px] w-full" viewBox="0 0 200 12" preserveAspectRatio="none">
      <path
        d="M0 0H200V4.6C196 7.8 191 5.2 186 6.4 180 7.9 176 10.6 170 8.6 164 6.6 160 5.3 153 6.8 146 8.3 141 11 134 8.8 128 6.9 124 4.9 117 5.9 110 7 106 9.8 99 8.4 92 7 88 4.8 81 6 74 7.2 70 10.4 63 8.7 56 7 53 5 46 6.3 39 7.6 35 10.9 28 8.9 21 6.9 18 4.6 11 6.1 6 7.2 3 6.9 0 5.4Z"
        fill="rgb(120 145 190 / 0.35)"
        transform="translate(0 1.3)"
      />
      <path
        d="M0 0H200V4.6C196 7.8 191 5.2 186 6.4 180 7.9 176 10.6 170 8.6 164 6.6 160 5.3 153 6.8 146 8.3 141 11 134 8.8 128 6.9 124 4.9 117 5.9 110 7 106 9.8 99 8.4 92 7 88 4.8 81 6 74 7.2 70 10.4 63 8.7 56 7 53 5 46 6.3 39 7.6 35 10.9 28 8.9 21 6.9 18 4.6 11 6.1 6 7.2 3 6.9 0 5.4Z"
        fill="var(--snow)"
      />
    </svg>
    <ChristmasLights v-if="lights" class="absolute inset-x-0" :class="hang === 'below' ? 'top-0' : 'top-1'" />
  </div>
</template>
