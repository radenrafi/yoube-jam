<script setup lang="ts">
// Sync mode controls, floating at the bottom of the lyrics pane: nudge the
// room's lyrics timing earlier or later, back to 0, or finish. Tapping a line
// (handled by LyricsPane) does the coarse jump; these do the fine tuning.
import { fmtOffset, OFFSET_STEP } from '../composables/lyrics'
import Icon from './Icon.vue'

defineProps<{ value: number }>()
const emit = defineEmits<{ step: [dir: 1 | -1]; reset: []; close: [] }>()

const step = String(OFFSET_STEP).replace('.', ',')
</script>

<template>
  <div
    class="glass-clear absolute bottom-3 left-1/2 z-20 flex max-w-[calc(100%-1rem)] -translate-x-1/2 items-center gap-0.5 rounded-full p-1"
    role="group"
    aria-label="Sinkron lirik"
  >
    <button
      class="press flex h-11 w-11 shrink-0 items-center justify-center rounded-full text-fg hover:bg-white/[0.12]"
      :aria-label="`Lirik lebih awal ${step} detik`"
      title="Lirik lebih awal"
      @click="emit('step', -1)"
    >
      <Icon name="minus" :size="20" />
    </button>
    <output
      class="min-w-[4.75rem] text-center text-[13px] font-semibold tabular-nums text-fg"
      aria-live="polite"
      :title="value > 0 ? 'Lirik digeser lebih lambat' : value < 0 ? 'Lirik digeser lebih awal' : 'Timing asli'"
    >
      {{ fmtOffset(value) }}
    </output>
    <button
      class="press flex h-11 w-11 shrink-0 items-center justify-center rounded-full text-fg hover:bg-white/[0.12]"
      :aria-label="`Lirik lebih lambat ${step} detik`"
      title="Lirik lebih lambat"
      @click="emit('step', 1)"
    >
      <Icon name="plus" :size="20" />
    </button>
    <button
      class="press flex h-11 w-11 shrink-0 items-center justify-center rounded-full text-muted hover:bg-white/[0.12] hover:text-fg disabled:opacity-40 disabled:hover:bg-transparent"
      aria-label="Kembalikan timing asli"
      title="Kembalikan timing asli"
      :disabled="value === 0"
      @click="emit('reset')"
    >
      <Icon name="refresh" :size="18" />
    </button>
    <button
      class="press ml-0.5 h-11 shrink-0 rounded-full bg-accent-fill px-4 text-[15px] font-semibold text-accent-fg shadow-[inset_0_1px_0_rgb(255_255_255/0.3)]"
      @click="emit('close')"
    >
      Selesai
    </button>
  </div>
</template>
