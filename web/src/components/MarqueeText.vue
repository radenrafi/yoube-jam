<script setup lang="ts">
import { nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'

// One line of text that, when it does not fit, glides to its end and back
// so the whole title can be read. Static (truncated) under reduced motion.
const props = defineProps<{ text: string }>()

const box = ref<HTMLElement>()
const inner = ref<HTMLElement>()
const over = ref(0) // px the text overflows by
const moving = ref(false)

const PX_PER_S = 40 // reading pace
const REST_MS = 1800 // pause at each end

let anim: Animation | undefined
let ro: ResizeObserver | undefined
let mq: MediaQueryList | undefined

function stop() {
  anim?.cancel()
  anim = undefined
  moving.value = false
}

function update() {
  if (!box.value || !inner.value) return
  const o = inner.value.scrollWidth - box.value.clientWidth
  const next = o > 2 ? Math.ceil(o) : 0
  if (next === over.value && (anim || !next)) return
  over.value = next
  stop()
  if (!next || mq?.matches) return
  const travel = (next / PX_PER_S) * 1000
  const total = 2 * (travel + REST_MS)
  const r = REST_MS / total
  const ease = 'cubic-bezier(0.45, 0, 0.55, 1)'
  const end = `translateX(-${next}px)`
  anim = inner.value.animate(
    [
      { transform: 'translateX(0)', offset: 0 },
      { transform: 'translateX(0)', offset: r, easing: ease },
      { transform: end, offset: 0.5 },
      { transform: end, offset: 0.5 + r, easing: ease },
      { transform: 'translateX(0)', offset: 1 },
    ],
    { duration: total, iterations: Infinity },
  )
  moving.value = true
}

const onMq = () => {
  over.value = -1 // force a re-evaluation
  update()
}

onMounted(() => {
  mq = window.matchMedia('(prefers-reduced-motion: reduce)')
  mq.addEventListener('change', onMq)
  ro = new ResizeObserver(update)
  if (box.value) ro.observe(box.value)
  update()
})
onBeforeUnmount(() => {
  stop()
  ro?.disconnect()
  mq?.removeEventListener('change', onMq)
})

// a new title restarts the glide from the start
watch(
  () => props.text,
  async () => {
    over.value = -1
    stop()
    await nextTick()
    update()
  },
)
</script>

<template>
  <span
    ref="box"
    class="block overflow-hidden whitespace-nowrap"
    :class="{ 'marquee-fade': moving }"
    :title="over > 0 ? text : undefined"
  >
    <!-- inline-block so scrollWidth measures the full text; capped + ellipsis while still -->
    <span
      ref="inner"
      class="inline-block align-top"
      :class="moving ? '' : 'max-w-full overflow-hidden text-ellipsis'"
    >{{ text }}</span>
  </span>
</template>

<style scoped>
/* fade the trailing edge so the moving text slides under the glass */
.marquee-fade {
  mask-image: linear-gradient(90deg, #000 calc(100% - 18px), transparent);
  -webkit-mask-image: linear-gradient(90deg, #000 calc(100% - 18px), transparent);
}
</style>
