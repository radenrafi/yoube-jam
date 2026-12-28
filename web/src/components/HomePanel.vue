<script setup lang="ts">
// Beranda: "For you", songs picked from what this device listens to. The taste is
// learned in the browser (composables/taste.ts); the server only ranks.
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import {
  basis,
  dismiss,
  ensureFresh,
  error,
  forYou,
  loadFeed,
  reasonText,
  shelfTitle,
  shelves,
  status,
  type FeedItem,
} from '../composables/feed'
import { forget, learning, profile, setLearning, tasteSize } from '../composables/taste'
import { useRoom } from '../stores/room'
import { fmtTime, toAddItem } from '../util'
import ChannelLink from './ChannelLink.vue'
import Icon from './Icon.vue'
import Toggle from './Toggle.vue'

const props = defineProps<{ active: boolean }>()
const emit = defineEmits<{ search: [] }>()
const room = useRoom()
const canAdd = computed(() => room.can('queue'))

// load when the page is shown (and again when it was away long enough for the taste to move)
watch(
  () => props.active,
  (on) => on && ensureFresh(),
  { immediate: true },
)
// the first connection brings the room's history, which seeds a device with no taste yet
watch(
  () => room.state?.history.length,
  (n, old) => old === undefined && n && props.active && learning.value && basis.value === 'none' && void loadFeed(),
)

const PAGE = 10
const shown = ref(PAGE)
const list = computed(() => forYou.value.slice(0, shown.value))
watch(forYou, () => (shown.value = PAGE))

const added = ref(new Set<string>())
function add(it: FeedItem, next: boolean) {
  room.send('queue.add', { ...toAddItem(it), next })
  added.value = new Set(added.value).add(it.videoId)
}

const loading = computed(() => status.value === 'loading')
const empty = computed(() => !forYou.value.length && !shelves.value.length)

const subtitle = computed(() => {
  if (!learning.value) return 'Belajar dimatikan di perangkat ini.'
  if (basis.value === 'room') return 'Dari lagu yang diputar room. Makin pas seiring kamu mendengar.'
  if (basis.value === 'taste') return 'Dipilih dari apa yang kamu putar di perangkat ini.'
  return 'Putar atau antre beberapa lagu, lalu halaman ini belajar seleramu.'
})

function turnOn() {
  setLearning(true)
  void loadFeed()
}

// taste card
const learned = computed(() => profile.value.liked)
const sure = ref(false)
let sureTimer = 0
function reset() {
  if (!sure.value) {
    sure.value = true
    window.clearTimeout(sureTimer)
    sureTimer = window.setTimeout(() => (sure.value = false), 4000)
    return
  }
  sure.value = false
  forget()
  forYou.value = []
  shelves.value = []
  void loadFeed()
}
onBeforeUnmount(() => window.clearTimeout(sureTimer))
</script>

<template>
  <div class="space-y-5">
    <header class="flex items-end justify-between gap-3 px-1">
      <div class="min-w-0">
        <h2 class="text-[22px] font-semibold leading-tight tracking-[-0.02em]">Untuk kamu</h2>
        <p class="text-[13px] text-muted">{{ subtitle }}</p>
      </div>
      <button
        v-if="learning && basis !== 'none'"
        class="press flex h-11 w-11 shrink-0 items-center justify-center rounded-full text-muted hover:bg-white/10 hover:text-fg disabled:opacity-40"
        aria-label="Muat ulang rekomendasi"
        title="Muat ulang"
        :disabled="loading"
        @click="loadFeed"
      >
        <Icon name="refresh" :size="18" :class="loading ? 'animate-spin' : ''" />
      </button>
    </header>

    <div v-if="!learning" class="fill-glass space-y-3 rounded-[22px] p-4">
      <p class="text-[15px]">Lagu dipilih dari apa yang kamu putar, dan selama belajar mati tidak ada yang diingat.</p>
      <button class="press h-11 rounded-full bg-white/[0.12] px-5 text-[15px] font-medium hover:bg-white/[0.2]" @click="turnOn">
        Nyalakan belajar
      </button>
    </div>

    <template v-else>
      <div v-if="loading && empty" class="space-y-1 xl:grid xl:grid-cols-2 xl:gap-x-3 xl:gap-y-1 xl:space-y-0" aria-busy="true" aria-label="Memilih lagu untukmu">
        <div v-for="i in 6" :key="i" class="flex animate-pulse gap-3 p-1.5">
          <div class="h-12 w-20 rounded-[10px] bg-white/[0.08]" />
          <div class="flex-1 space-y-2 py-1.5">
            <div class="h-3 w-3/4 rounded-full bg-white/[0.08]" />
            <div class="h-3 w-1/3 rounded-full bg-white/[0.08]" />
          </div>
        </div>
      </div>

      <div v-else-if="status === 'error' && empty" class="fill-glass flex flex-wrap items-center gap-x-3 gap-y-2 rounded-[18px] p-3">
        <p class="min-w-0 flex-1 text-sm text-muted">Gagal memilih lagu: {{ error }}</p>
        <button class="press h-11 shrink-0 rounded-full bg-white/[0.12] px-4 text-[13px] font-medium hover:bg-white/[0.2]" @click="loadFeed">
          Coba lagi
        </button>
      </div>

      <div v-else-if="basis === 'none'" class="fill-glass space-y-3 rounded-[22px] p-5 text-center">
        <p class="text-[15px]">Belum ada bahan.</p>
        <p class="text-[13px] text-muted">Tambah beberapa lagu dan dengarkan. Lagu yang kamu dengar sampai habis dihitung suka, lagu yang kamu lewati dihitung tidak suka.</p>
        <button class="press h-11 rounded-full bg-white/[0.12] px-5 text-[15px] font-medium hover:bg-white/[0.2]" @click="emit('search')">
          Cari lagu
        </button>
      </div>

      <p v-else-if="empty" class="px-1 py-4 text-center text-[15px] text-muted">Belum ada saran baru. Coba lagi setelah beberapa lagu lagi.</p>

      <template v-else>
        <section aria-label="Lagu untukmu">
          <ul class="space-y-0.5 xl:grid xl:grid-cols-2 xl:gap-x-3 xl:gap-y-0.5 xl:space-y-0" :class="loading ? 'opacity-60 transition-opacity' : ''">
            <li v-for="it in list" :key="it.videoId" class="flex items-center gap-3 rounded-[18px] p-1.5 transition-colors hover:bg-white/[0.06]">
              <div class="relative shrink-0">
                <img :src="it.thumb" alt="" class="h-12 w-20 rounded-[10px] object-cover" loading="lazy" />
                <span
                  v-if="it.duration"
                  class="absolute bottom-1 right-1 rounded-md bg-black/70 px-1 text-[10px] font-medium tabular-nums text-white"
                >
                  {{ fmtTime(it.duration) }}
                </span>
              </div>
              <div class="min-w-0 flex-1">
                <p class="line-clamp-2 break-words text-[15px] font-medium leading-snug">{{ it.title }}</p>
                <p class="flex min-w-0 flex-wrap items-center gap-x-2 text-[13px] text-muted">
                  <ChannelLink v-if="it.channel" :name="it.channel" :id="it.channelId" />
                </p>
                <p class="truncate text-[12px] text-faint">{{ reasonText(it) }}</p>
              </div>
              <div class="flex shrink-0 items-center">
                <button
                  class="press hidden h-11 w-11 items-center justify-center rounded-full text-muted hover:bg-white/10 hover:text-fg disabled:opacity-40 sm:flex"
                  :aria-label="`Putar berikutnya: ${it.title}`"
                  title="Putar berikutnya"
                  :disabled="!canAdd"
                  @click="add(it, true)"
                >
                  <Icon name="playnext" :size="18" />
                </button>
                <button
                  class="press flex h-11 w-11 items-center justify-center rounded-full transition disabled:opacity-40"
                  :class="added.has(it.videoId) ? 'text-accent' : 'text-fg hover:bg-white/10'"
                  :aria-label="`Tambah ke antrian: ${it.title}`"
                  title="Tambah ke antrian"
                  :disabled="!canAdd"
                  @click="add(it, false)"
                >
                  <Icon :name="added.has(it.videoId) ? 'check' : 'plus'" :size="20" />
                </button>
                <button
                  class="press flex h-11 w-9 items-center justify-center rounded-full text-faint hover:bg-white/10 hover:text-fg"
                  :aria-label="`Tidak tertarik: ${it.title}`"
                  title="Tidak tertarik"
                  @click="dismiss(it)"
                >
                  <Icon name="x" :size="16" />
                </button>
              </div>
            </li>
          </ul>
          <button
            v-if="forYou.length > shown"
            class="press mx-auto mt-2 flex h-11 items-center gap-1 rounded-full px-4 text-[13px] font-medium text-muted hover:bg-white/10 hover:text-fg"
            @click="shown += PAGE"
          >
            Lihat lagi <Icon name="chevronDown" :size="16" />
          </button>
        </section>

        <section v-for="s in shelves" :key="s.kind + s.ref" class="space-y-2" :aria-label="shelfTitle(s)">
          <h3 class="truncate px-1 text-[15px] font-semibold">{{ shelfTitle(s) }}</h3>
          <ul
            class="-mx-4 flex snap-x snap-mandatory gap-3 overflow-x-auto px-4 pb-1 [scrollbar-width:none] lg:mx-0 lg:px-0 [&::-webkit-scrollbar]:hidden"
          >
            <li v-for="it in s.items" :key="it.videoId" class="relative w-36 shrink-0 snap-start">
              <button
                class="press group block w-full text-left disabled:opacity-60"
                :aria-label="`Tambah ke antrian: ${it.title}`"
                :disabled="!canAdd"
                @click="add(it, false)"
              >
                <span class="relative block">
                  <img :src="it.thumb" alt="" class="aspect-video w-full rounded-[12px] object-cover" loading="lazy" />
                  <span
                    v-if="it.duration"
                    class="absolute bottom-1 right-1 rounded-md bg-black/70 px-1 text-[10px] font-medium tabular-nums text-white"
                  >
                    {{ fmtTime(it.duration) }}
                  </span>
                  <span
                    class="absolute inset-0 flex items-center justify-center rounded-[12px] bg-black/45 text-white transition-opacity"
                    :class="added.has(it.videoId) ? 'opacity-100' : 'opacity-0 group-hover:opacity-100 group-focus-visible:opacity-100'"
                  >
                    <Icon :name="added.has(it.videoId) ? 'check' : 'plus'" :size="26" />
                  </span>
                </span>
                <span class="mt-1.5 line-clamp-2 break-words text-[13px] font-medium leading-snug">{{ it.title }}</span>
                <span class="block truncate text-[12px] text-muted">{{ it.channel }}</span>
              </button>
              <button
                class="press absolute right-1 top-1 flex h-8 w-8 items-center justify-center rounded-full bg-black/60 text-white/80 hover:bg-black/80 hover:text-white"
                :aria-label="`Tidak tertarik: ${it.title}`"
                title="Tidak tertarik"
                @click="dismiss(it)"
              >
                <Icon name="x" :size="14" />
              </button>
            </li>
          </ul>
        </section>
      </template>
    </template>

    <section class="fill-glass space-y-3 rounded-[22px] p-4" aria-label="Seleramu">
      <div class="flex items-center gap-3">
        <div class="min-w-0 flex-1">
          <h3 class="text-[15px] font-semibold">Seleramu</h3>
          <p class="text-[13px] text-muted">
            <template v-if="!learning">Tidak ada yang kamu putar diingat.</template>
            <template v-else-if="learned">Belajar dari {{ learned }} lagu yang kamu suka. Tersimpan di perangkat ini saja.</template>
            <template v-else>Belum ada yang dipelajari. Terbentuk seiring kamu mendengar dan mengantre lagu, dan tersimpan di perangkat ini saja.</template>
          </p>
        </div>
        <Toggle :model-value="learning" label="Belajar dari apa yang aku putar" @update:model-value="setLearning" />
      </div>
      <div v-if="learning && profile.artists.length" class="flex flex-wrap gap-1.5">
        <span v-for="a in profile.artists" :key="a" class="rounded-full bg-white/[0.1] px-3 py-1 text-[13px]">{{ a }}</span>
      </div>
      <p v-if="learning && profile.tempo" class="text-[13px] text-muted">Kamu paling suka lagu sekitar {{ profile.tempo }} BPM.</p>
      <button
        class="press -ml-4 h-11 rounded-full px-4 text-[13px] font-medium transition-colors disabled:opacity-40"
        :class="sure ? 'bg-white/[0.2] text-fg' : 'text-muted hover:bg-white/10 hover:text-fg'"
        :disabled="!tasteSize"
        @click="reset"
      >
        {{ sure ? 'Ketuk lagi untuk menghapus' : 'Hapus yang sudah dipelajari' }}
      </button>
    </section>
  </div>
</template>
