<script setup lang="ts">
// iOS-style switch.
defineProps<{ modelValue: boolean; disabled?: boolean; label: string }>()
const emit = defineEmits<{ 'update:modelValue': [v: boolean] }>()
</script>

<template>
  <button
    type="button"
    role="switch"
    :aria-checked="modelValue"
    :aria-label="label"
    :disabled="disabled"
    class="relative h-[31px] w-[51px] shrink-0 rounded-full transition-colors duration-300 disabled:cursor-not-allowed disabled:opacity-40"
    :class="modelValue ? 'bg-accent-fill' : 'bg-white/[0.16]'"
    @click="emit('update:modelValue', !modelValue)"
  >
    <span
      class="absolute left-0.5 top-0.5 h-[27px] w-[27px] rounded-full bg-white shadow-[0_3px_8px_rgb(0_0_0/0.25),0_1px_1px_rgb(0_0_0/0.16)] transition-transform duration-300 ease-drop"
      :class="modelValue ? 'translate-x-5' : ''"
    />
  </button>
</template>
