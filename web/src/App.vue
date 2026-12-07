<script setup lang="ts">
import { computed, nextTick, onMounted, ref, watch, onBeforeUnmount, watchEffect } from 'vue'
import AmbientBackdrop from './components/AmbientBackdrop.vue'
import AppHeader from './components/AppHeader.vue'
import AudioPanel from './components/AudioPanel.vue'
import AuditDialog from './components/AuditDialog.vue'
import JumpscareOverlay from './components/JumpscareOverlay.vue'
import MembersPanel from './components/MembersPanel.vue'
import MiniPlayer from './components/MiniPlayer.vue'
import NewsNotice from './components/NewsNotice.vue'
import PlayerStage from './components/PlayerStage.vue'
import QueuePanel from './components/QueuePanel.vue'
import SearchPanel from './components/SearchPanel.vue'
import SoundboardPanel from './components/SoundboardPanel.vue'
import ChatPanel from './components/ChatPanel.vue'
import ChristmasBurst from './components/ChristmasBurst.vue'
import ChristmasGrove from './components/ChristmasGrove.vue'
import SantaFlight from './components/SantaFlight.vue'
import FestiveTrim from './components/FestiveTrim.vue'
import Icon from './components/Icon.vue'
import TabBar, { type TabDef } from './components/TabBar.vue'
import VoteBanner from './components/VoteBanner.vue'
import WhatsNewDialog from './components/WhatsNewDialog.vue'
import { channelRequest } from './composables/channel'
import { motionOK } from './composables/festive'
import { useMedia } from './composables/media'
import { noticeVisible, unseenCount } from './composables/news'
import { loadSoundInfo, soundboardAvailable } from './composables/sounds'
import { useRoom } from './stores/room'

const room = useRoom()
onMounted(() => {
  room.connect()
  loadSoundInfo()
})

// lg (>=1024): stage + side panel. xl (>=1280): queue gets its own column.
const isLg = useMedia('(min-width: 1024px)')
const isXl = useMedia('(min-width: 1280px)')

type Tab = 'queue' | 'search' | 'sound' | 'audio' | 'chat' | 'people'
const TAB_IDS: Tab[] = ['queue', 'search', 'sound', 'audio', 'chat', 'people']
const TAB_KEY = 'yj:tab'
function savedTab(): Tab {
  try {
    const t = localStorage.getItem(TAB_KEY) as Tab | null
    return t && TAB_IDS.includes(t) ? t : 'queue'
  } catch {
    return 'queue'
  }
}
const tab = ref<Tab>(savedTab())

const queueCount = computed(() => room.state?.queue.length ?? 0)
const tabs = computed<TabDef[]>(() => {
  const all: TabDef[] = [
    { id: 'queue', label: 'Antrian', icon: 'list', badge: queueCount.value },
    { id: 'search', label: 'Cari', icon: 'search' },
    { id: 'sound', label: 'Suara', icon: 'waveform' },
    { id: 'audio', label: 'Audio', icon: 'sliders' },
    { id: 'chat', label: 'Chat', icon: 'chat', badge: room.chatUnread.length },
    { id: 'people', label: 'Orang', icon: 'users' },
  ]
  return all.filter((t) => !(t.id === 'queue' && isXl.value) && !(t.id === 'sound' && !soundboardAvailable.value))
})
// On xl the queue has its own column, so a saved "queue" tab shows search.
const activeTab = computed<Tab>({
  get: () => {
    if (tab.value === 'sound' && !soundboardAvailable.value) return 'search'
    return isXl.value && tab.value === 'queue' ? 'search' : tab.value
  },
  set: (t) => {
    tab.value = t
    try {
      localStorage.setItem(TAB_KEY, t)
    } catch {
      /* ignore */
    }
  },
})
function setTab(id: string) {
  activeTab.value = id as Tab
}

// a channel name was tapped (queue, playing song): its videos open in the
// search tab, so bring that forward; SearchPanel opens the view itself
watch(channelRequest, (r) => {
  if (!r) return
  activeTab.value = 'search'
  sheetOpen.value = false
})

const search = ref<InstanceType<typeof SearchPanel>>()
async function goSearch() {
  activeTab.value = 'search'
  await nextTick()
  search.value?.focus()
}

// mobile player sheet
const sheetOpen = ref(false)
const mini = ref<InstanceType<typeof MiniPlayer>>()
function closeSheet() {
  sheetOpen.value = false
  mini.value?.focus()
}
function openQueue() {
  sheetOpen.value = false
  activeTab.value = 'queue'
}
watch(isLg, (lg) => {
  if (lg) sheetOpen.value = false
})

const auditOpen = ref(false)

// Christmas theme (host switch, whole room): swaps the colour tokens in
// style.css, marks lights still when this device opted out, and puts a hat on
// the favicon.
const christmas = computed(() => !!room.state?.christmas)
const iconLink = document.querySelector<HTMLLinkElement>('link[rel="icon"]')
const plainIcon = iconLink?.href ?? ''
const xmasIcon =
  "data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' viewBox='0 0 32 32'%3E%3Crect y='4' width='28' height='28' rx='7' fill='%23c8102e'/%3E%3Cpath d='M10.5 12v13l10-6.5z' fill='white'/%3E%3Cpath d='M15 7.5C17 2.5 24 0 28.5 4.5L26 9z' fill='%23e0233a'/%3E%3Crect x='13' y='6.5' width='15' height='4.5' rx='2.25' fill='%23f4f8ff'/%3E%3Ccircle cx='29' cy='5' r='2.6' fill='%23f4f8ff'/%3E%3C/svg%3E"
watchEffect(() => {
  const root = document.documentElement
  if (christmas.value) root.dataset.theme = 'christmas'
  else delete root.dataset.theme
  if (christmas.value && !motionOK.value) root.dataset.festive = 'still'
  else delete root.dataset.festive
  if (iconLink) iconLink.href = christmas.value ? xmasIcon : plainIcon
})

// chat counts as read only while its tab is really on screen
const pageHidden = ref(document.hidden)
const onVisibility = () => (pageHidden.value = document.hidden)
document.addEventListener('visibilitychange', onVisibility)
onBeforeUnmount(() => document.removeEventListener('visibilitychange', onVisibility))
watchEffect(() =>
  room.setChatVisible(activeTab.value === 'chat' && !pageHidden.value && !(sheetOpen.value && !isLg.value)),
)
function openChat() {
  sheetOpen.value = false
  activeTab.value = 'chat'
}

// name dialog
const editingName = ref(!room.name)
const nameInput = ref(room.name)
const nameErr = ref('')
const nameTakenMsg = (n: string) => `Nama "${n.trim()}" sudah dipakai, coba yang lain.`
function saveName() {
  if (!nameInput.value.trim()) return
  if (room.isNameTaken(nameInput.value)) {
    nameErr.value = nameTakenMsg(nameInput.value)
    return
  }
  room.setName(nameInput.value)
  editingName.value = false
}
watch(nameInput, () => (nameErr.value = ''))
// the server turned the name down (raced with someone, or taken while we were away)
watch(
  () => room.nameTaken,
  (n) => {
    if (!n) return
    nameInput.value = n
    editingName.value = true
    void nextTick(() => (nameErr.value = nameTakenMsg(n)))
  },
)
const reload = () => location.reload()

// "Yang baru": the notice card waits until the room is on screen and nothing
// more urgent (name dialog, reload offer) is showing
const newsOpen = ref(false)
const showNewsNotice = computed(
  () =>
    noticeVisible.value &&
    unseenCount.value > 0 &&
    !!room.state &&
    room.connected &&
    !room.kicked &&
    !room.updateReady &&
    !editingName.value &&
    !newsOpen.value,
)

function rename() {
  nameInput.value = room.name
  nameErr.value = ''
  editingName.value = true
}
</script>

<template>
  <AmbientBackdrop :active="isLg || !sheetOpen" />

  <div
    class="lg:grid lg:h-dvh lg:grid-cols-[minmax(0,1fr)_380px] lg:grid-rows-[minmax(0,1fr)] lg:gap-3 lg:p-3 xl:grid-cols-[320px_minmax(0,1fr)_380px] xl:gap-4 xl:p-4"
  >
    <!-- xl: queue column -->
    <aside v-if="isXl" class="glass relative flex min-h-0 flex-col overflow-hidden rounded-[28px]" aria-label="Antrian">
      <FestiveTrim cap lights />
      <div
        class="min-h-0 flex-1 overflow-y-auto px-3 pb-4"
        :class="christmas ? 'pt-8 [mask-image:linear-gradient(to_bottom,#000_calc(100%-1.25rem),transparent)]' : 'pt-5'"
      >
        <QueuePanel @search="goSearch" />
      </div>
      <ChristmasGrove v-if="christmas" />
    </aside>

    <!-- the one player: centre column on desktop, sheet on mobile -->
    <PlayerStage :sheet="!isLg" :open="sheetOpen" class="lg:px-3" @close="closeSheet" @queue="openQueue">
      <template v-if="isLg" #header>
        <AppHeader class="mb-2 shrink-0" @rename="rename" />
      </template>
    </PlayerStage>

    <!-- side panel (desktop) / page (mobile) -->
    <div class="lg:flex lg:min-h-0 lg:flex-col">
      <header
        v-if="!isLg"
        class="glass sticky top-0 z-20 rounded-b-[22px] px-4 pt-[env(safe-area-inset-top)]"
      >
        <AppHeader @rename="rename" />
        <FestiveTrim lights hang="below" />
      </header>

      <div
        v-if="!room.connected && !room.kicked"
        class="mx-4 mt-3 rounded-full bg-amber-400/15 px-4 py-2 text-center text-[13px] font-medium text-amber-300 shadow-[inset_0_0_0_0.5px_rgb(251_191_36/0.3)] lg:mx-0 lg:mb-3 lg:mt-0"
        role="status"
      >
        Terputus dari host, mencoba menyambung lagi…
      </div>
      <!-- the host restarted with a newer build while this page stayed open -->
      <div
        v-else-if="room.updateReady && !room.kicked"
        class="fill-glass mx-4 mt-3 flex items-center gap-3 rounded-[18px] py-1.5 pl-4 pr-1.5 lg:mx-0 lg:mb-3 lg:mt-0"
        role="status"
      >
        <p class="min-w-0 flex-1 text-[13px] leading-snug">
          <span class="font-medium">Versi baru tersedia.</span>
          <span class="text-muted"> Musik di speaker tetap jalan.</span>
        </p>
        <button
          type="button"
          class="press h-11 shrink-0 rounded-full bg-white/[0.12] px-4 text-[13px] font-medium hover:bg-white/[0.2]"
          @click="reload"
        >
          Muat ulang
        </button>
      </div>

      <section class="lg:glass lg:relative lg:flex lg:min-h-0 lg:flex-1 lg:flex-col lg:overflow-hidden lg:rounded-[28px]">
        <FestiveTrim v-if="isLg" cap lights />
        <div v-if="isLg" class="shrink-0 p-3" :class="christmas ? 'pt-8' : ''">
          <TabBar variant="segmented" :tabs="tabs" :model-value="activeTab" @update:model-value="setTab" />
        </div>
        <div
          role="tabpanel"
          class="px-4 pb-[calc(10.5rem+env(safe-area-inset-bottom))] pt-4 lg:min-h-0 lg:flex-1 lg:overflow-y-auto lg:px-4 lg:pb-5 lg:pt-1"
        >
          <QueuePanel v-if="!isXl" v-show="activeTab === 'queue'" @search="goSearch" />
          <SearchPanel v-show="activeTab === 'search'" ref="search" />
          <SoundboardPanel v-if="soundboardAvailable" v-show="activeTab === 'sound'" />
          <AudioPanel v-show="activeTab === 'audio'" />
          <ChatPanel
            v-show="activeTab === 'chat'"
            :active="activeTab === 'chat'"
          />
          <MembersPanel v-show="activeTab === 'people'" @rename="rename" @audit="auditOpen = true" @news="newsOpen = true" />
        </div>
      </section>
    </div>
  </div>

  <!-- mobile dock: mini-player above the floating tab capsule -->
  <div
    v-if="!isLg"
    class="pointer-events-none fixed inset-x-0 bottom-0 z-30 isolate space-y-2 px-3 pb-[max(env(safe-area-inset-bottom),0.75rem)]"
  >
    <!-- scroll edge: content fades out before it reaches the dock -->
    <div
      class="absolute inset-x-0 -top-14 bottom-0 -z-10"
      style="background: linear-gradient(to bottom, rgb(11 10 16 / 0), rgb(11 10 16 / 0.92) 28%, #0b0a10 55%)"
    />
    <MiniPlayer ref="mini" class="pointer-events-auto" @open="sheetOpen = true" />
    <TabBar class="pointer-events-auto" variant="dock" :tabs="tabs" :model-value="activeTab" @update:model-value="setTab" />
  </div>

  <VoteBanner />
  <ChristmasBurst v-if="christmas" />
  <SantaFlight v-if="christmas" />

  <!-- toasts (below the vote banner on mobile while one is running) -->
  <div
    class="pointer-events-none fixed inset-x-0 z-50 flex flex-col items-center gap-2 px-4 lg:bottom-6 lg:top-auto"
    :class="room.state?.vote ? 'top-[calc(env(safe-area-inset-top)+13rem)]' : 'top-[calc(env(safe-area-inset-top)+4.5rem)]'"
    aria-live="polite"
  >
    <TransitionGroup
      enter-from-class="-translate-y-2 scale-95 opacity-0 lg:translate-y-2"
      leave-to-class="scale-95 opacity-0"
      enter-active-class="transition duration-300 ease-drop"
      leave-active-class="transition duration-200"
    >
      <div
        v-for="t in room.toasts"
        :key="t.id"
        class="pointer-events-auto max-w-md rounded-full px-4 py-2.5 text-sm font-medium"
        :class="t.kind === 'error' ? 'bg-accent-fill text-accent-fg shadow-[0_12px_30px_-10px_rgb(0_0_0/0.6)]' : 'glass-thick text-fg'"
        :role="t.kind === 'error' ? 'alert' : undefined"
      >
        {{ t.msg }}
      </div>
    </TransitionGroup>
    <Transition
      enter-from-class="-translate-y-2 scale-95 opacity-0 lg:translate-y-2"
      leave-to-class="scale-95 opacity-0"
      enter-active-class="transition duration-300 ease-drop"
      leave-active-class="transition duration-200"
    >
      <button
        v-if="room.chatPreview"
        type="button"
        class="press glass-thick pointer-events-auto flex w-full max-w-sm items-start gap-2.5 rounded-[22px] px-4 py-2.5 text-left"
        @click="openChat"
      >
        <Icon name="chat" :size="18" class="mt-0.5 text-muted" />
        <span class="min-w-0">
          <span class="block truncate text-[12px] font-medium text-muted">{{ room.chatPreview.senderName }}</span>
          <span class="line-clamp-2 text-sm [overflow-wrap:anywhere]">{{ room.chatPreview.text }}</span>
        </span>
      </button>
    </Transition>
    <Transition
      enter-from-class="-translate-y-2 scale-95 opacity-0 lg:translate-y-2"
      leave-to-class="scale-95 opacity-0"
      enter-active-class="transition duration-300 ease-drop"
      leave-active-class="transition duration-200"
    >
      <NewsNotice v-if="showNewsNotice" @open="newsOpen = true" />
    </Transition>
  </div>

  <!-- host audit log -->
  <AuditDialog v-if="room.isHost" :open="auditOpen" @close="auditOpen = false" />
  <WhatsNewDialog :open="newsOpen" @close="newsOpen = false" />

  <JumpscareOverlay />

  <!-- name dialog -->
  <Transition
    enter-from-class="opacity-0"
    leave-to-class="opacity-0"
    enter-active-class="transition duration-300"
    leave-active-class="transition duration-200"
  >
    <div
      v-if="editingName && !room.kicked"
      class="fixed inset-0 z-50 flex items-end justify-center bg-black/45 p-3 pb-[max(env(safe-area-inset-bottom),0.75rem)] sm:items-center"
    >
      <form
        class="glass-thick w-full max-w-sm space-y-4 rounded-[28px] p-5"
        role="dialog"
        aria-modal="true"
        aria-labelledby="name-title"
        @submit.prevent="saveName"
      >
        <div>
          <h2 id="name-title" class="text-[20px] font-semibold tracking-[-0.015em]">Siapa namamu?</h2>
          <p class="mt-0.5 text-[15px] text-muted">Biar yang lain tahu siapa yang menambah lagu.</p>
        </div>
        <input
          v-model="nameInput"
          autofocus
          maxlength="32"
          placeholder="Nama"
          aria-label="Nama"
          :aria-invalid="nameErr ? 'true' : undefined"
          :aria-describedby="nameErr ? 'name-error' : undefined"
          class="fill-glass h-12 w-full rounded-[16px] px-4 text-[16px] outline-none placeholder:text-muted focus:shadow-[inset_0_0_0_1.5px_rgb(255_255_255/0.7)] focus-visible:outline-none"
          :class="nameErr && 'shadow-[inset_0_0_0_1.5px_var(--color-accent)] focus:shadow-[inset_0_0_0_1.5px_var(--color-accent)]'"
        />
        <p v-if="nameErr" id="name-error" role="alert" class="-mt-2 px-1 text-[13px] font-medium text-accent">
          {{ nameErr }}
        </p>
        <div class="flex justify-end gap-2">
          <button
            v-if="room.name"
            type="button"
            class="press h-11 rounded-full px-5 text-[15px] font-medium text-muted hover:bg-white/10 hover:text-fg"
            @click="editingName = false"
          >
            Batal
          </button>
          <button
            type="submit"
            class="press h-11 rounded-full bg-accent-fill px-6 text-[15px] font-semibold text-accent-fg shadow-[inset_0_1px_0_rgb(255_255_255/0.3)] disabled:opacity-40"
            :disabled="!nameInput.trim()"
          >
            Masuk
          </button>
        </div>
      </form>
    </div>
  </Transition>

  <!-- kicked -->
  <div v-if="room.kicked" class="fixed inset-0 z-50 flex items-center justify-center bg-black/50 p-6 text-center">
    <div class="glass-thick w-full max-w-sm space-y-4 rounded-[28px] p-6">
      <template v-if="room.kickReason === 'replaced'">
        <h2 class="text-[20px] font-semibold">Terhubung di tempat lain</h2>
        <p class="text-[15px] text-muted">Satu alamat IP cuma boleh satu koneksi. Tab lain dari perangkat ini baru saja gabung.</p>
      </template>
      <h2 v-else class="text-[20px] font-semibold">Kamu dikeluarkan oleh host</h2>
      <button
        class="press h-11 rounded-full bg-accent-fill px-6 text-[15px] font-semibold text-accent-fg shadow-[inset_0_1px_0_rgb(255_255_255/0.3)]"
        @click="reload"
      >
        Gabung lagi
      </button>
    </div>
  </div>
</template>
