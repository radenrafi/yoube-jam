<script setup lang="ts">
// Glass capsule with a sliding "drop" for the selected tab.
// variant="dock": floating bottom tab bar (mobile).
// variant="segmented": compact header control (desktop side panel).
import { computed } from 'vue'
import Icon from './Icon.vue'

export interface TabDef {
  id: string
  label: string
  icon: string
  badge?: number
}

const props = defineProps<{ tabs: TabDef[]; modelValue: string; variant: 'dock' | 'segmented' }>()
const emit = defineEmits<{ 'update:modelValue': [id: string] }>()

const index = computed(() => Math.max(0, props.tabs.findIndex((t) => t.id === props.modelValue)))
const dock = computed(() => props.variant === 'dock')
// Six tabs don't fit the 380px side panel with the icon beside the label.
const stacked = computed(() => dock.value || props.tabs.length > 5)

function onKey(e: KeyboardEvent) {
  const dir = e.key === 'ArrowRight' ? 1 : e.key === 'ArrowLeft' ? -1 : 0
  if (!dir) return
  e.preventDefault()
  const n = props.tabs.length
  const next = props.tabs[(index.value + dir + n) % n]
  emit('update:modelValue', next.id)
  ;(e.currentTarget as HTMLElement).querySelector<HTMLElement>(`[data-tab="${next.id}"]`)?.focus()
}
</script>

<template>
  <div
    role="tablist"
    class="relative flex"
    :class="dock ? 'glass-dock h-16 rounded-full p-1.5' : ['fill-glass rounded-full p-1', stacked ? 'h-14' : 'h-11']"
    @keydown="onKey"
  >
    <!-- the drop -->
    <span
      class="pointer-events-none absolute rounded-full bg-white/[0.14] shadow-[inset_0_1px_0_rgb(255_255_255/0.22),inset_0_0_0_0.5px_rgb(255_255_255/0.12),0_4px_12px_-4px_rgb(0_0_0/0.4)] transition-transform duration-500 ease-drop"
      :class="dock ? 'inset-y-1.5 left-1.5' : 'inset-y-1 left-1'"
      :style="{
        width: `calc((100% - ${dock ? 0.75 : 0.5}rem) / ${tabs.length})`,
        transform: `translateX(${index * 100}%)`,
      }"
    />
    <button
      v-for="t in tabs"
      :key="t.id"
      :data-tab="t.id"
      role="tab"
      type="button"
      :aria-selected="t.id === modelValue"
      :tabindex="t.id === modelValue ? 0 : -1"
      class="press relative z-[1] flex flex-1 items-center justify-center rounded-full"
      :class="[
        stacked ? 'flex-col gap-0.5 text-[11px] font-medium' : 'gap-1.5 text-[13px] font-medium',
        t.id === modelValue ? 'text-fg' : 'text-muted hover:text-fg',
      ]"
      @click="emit('update:modelValue', t.id)"
    >
      <span class="relative" :class="t.id === modelValue && dock ? 'text-accent' : ''">
        <Icon :name="t.icon" :size="dock ? 22 : stacked ? 18 : 16" />
        <span
          v-if="t.badge && stacked"
          class="absolute -right-2.5 -top-1.5 min-w-4 rounded-full bg-white px-1 text-center text-[10px] font-semibold leading-4 text-[#16141c] tabular-nums"
        >
          {{ t.badge > 99 ? '99+' : t.badge }}
        </span>
      </span>
      {{ t.label }}
      <span
        v-if="t.badge && !stacked"
        class="rounded-full bg-white/[0.12] px-1.5 text-[11px] font-semibold leading-[18px] text-muted tabular-nums"
      >
        {{ t.badge > 99 ? '99+' : t.badge }}
      </span>
    </button>
  </div>
</template>
