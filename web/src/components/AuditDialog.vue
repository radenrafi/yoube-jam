<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, ref, watch } from 'vue'
import type { AuditEntry } from '../api/protocol'
import { useRoom } from '../stores/room'
import Icon from './Icon.vue'

const props = defineProps<{ open: boolean }>()
const emit = defineEmits<{ close: [] }>()

const room = useRoom()
const query = ref('')
const onlyDenied = ref(false)
const closeBtn = ref<HTMLButtonElement | null>(null)

const SHOWN = 300

const verbs: Record<string, (d: string) => string> = {
  join: (d) => 'masuk sebagai ' + d,
  leave: () => 'keluar',
  'queue.add': (d) => 'menambah ' + d,
  'queue.remove': (d) => 'menghapus ' + d,
  'queue.move': (d) => 'memindah ' + d,
  'queue.clear': (d) => 'mengosongkan antrian (' + d + ')',
  playNow: (d) => 'memutar sekarang ' + d,
  play: (d) => 'memutar ' + d,
  pause: (d) => 'menjeda ' + d,
  next: () => 'lanjut ke lagu berikutnya',
  prev: () => 'kembali ke lagu sebelumnya',
  seek: (d) => 'loncat ke ' + d,
  'volume.set': (d) => 'volume ' + d,
  'volume.mute': (d) => (d === 'on' ? 'mute' : 'unmute'),
  'crossfade.set': (d) => 'crossfade ' + d,
  'bpmSync.set': (d) => 'sinkron BPM ' + d,
  'eq.preset': (d) => 'preset EQ ' + d,
  'eq.bands': () => 'mengubah band EQ',
  'eq.bypass': (d) => 'bypass EQ ' + d,
  'sound.play': (d) => 'memutar suara ' + d,
  'sound.stop': () => 'menghentikan soundboard',
  'lyrics.set': (d) =>
    d === 'tanpa lirik' ? 'menandai lagu tanpa lirik' : d === 'otomatis' ? 'mengembalikan lirik ke otomatis' : 'memilih lirik ' + d,
  'lyrics.offset': (d) => {
    const v = parseFloat(d) // server sends "+1.5 dtk"
    return !v ? 'mengembalikan timing lirik asli' : 'menggeser lirik ' + d.replace('.', ',').replace('-', '−')
  },
  'jumpscare.send': (d) => 'jumpscare ke ' + d,
  'reload.all': (d) => 'memuat ulang web ' + d,
  'vote.start': (d) => 'mengajukan vote ' + (attempts[d] ?? d),
  'vote.cast': (d) => 'memberi suara ' + d,
  'voteMode.set': (d) => 'mode vote ' + d,
  'christmas.set': (d) => 'tema Natal ' + d,
  'lock.set': (d) => {
    const [key, v] = d.split('=')
    return (v === 'on' ? 'mengunci ' : 'membuka ') + key
  },
  kick: (d) => 'mengeluarkan ' + d,
  'audit.clear': () => 'menghapus log',
}

// a denied attempt carries no detail (nothing ran), so name the action only
const attempts: Record<string, string> = {
  'jumpscare.send': 'mengirim jumpscare',
  'queue.add': 'menambah lagu',
  'queue.remove': 'menghapus lagu',
  'queue.move': 'memindah lagu',
  'queue.clear': 'mengosongkan antrian',
  playNow: 'memutar lagu',
  play: 'memutar',
  pause: 'menjeda',
  seek: 'loncat posisi',
  next: 'lanjut ke lagu berikutnya',
  prev: 'kembali ke lagu sebelumnya',
  'volume.set': 'mengubah volume',
  'volume.mute': 'mute',
  'crossfade.set': 'mengubah crossfade',
  'bpmSync.set': 'mengubah sinkron BPM',
  'eq.preset': 'mengganti preset EQ',
  'eq.bands': 'mengubah band EQ',
  'eq.bypass': 'bypass EQ',
  'sound.play': 'memutar suara',
  'sound.stop': 'menghentikan soundboard',
  'lyrics.set': 'mengganti lirik',
  'lyrics.offset': 'menyinkronkan lirik',
  'vote.cast': 'memberi suara',
  'voteMode.set': 'mengubah mode vote',
  'christmas.set': 'mengubah tema Natal',
}

function describe(e: AuditEntry): string {
  if (e.denied) return 'mencoba ' + (attempts[e.action] ?? e.action)
  const f = verbs[e.action]
  return f ? f(e.detail) : e.action
}

const timeFmt = new Intl.DateTimeFormat('id-ID', { hour: '2-digit', minute: '2-digit', second: '2-digit', hour12: false })
const dayFmt = new Intl.DateTimeFormat('id-ID', { day: 'numeric', month: 'short' })
function clock(at: number): string {
  return timeFmt.format(new Date(at)).replaceAll('.', ':')
}
function day(at: number): string {
  const d = new Date(at)
  return new Date().toDateString() === d.toDateString() ? '' : dayFmt.format(d)
}

const deniedCount = computed(() => room.audit.filter((e) => e.denied).length)

/** Newest first, filtered. */
const rows = computed(() => {
  const q = query.value.trim().toLowerCase()
  const out: { e: AuditEntry; text: string }[] = []
  for (let i = room.audit.length - 1; i >= 0 && out.length < SHOWN; i--) {
    const e = room.audit[i]
    if (onlyDenied.value && !e.denied) continue
    const text = describe(e)
    if (q && ![e.actorName, text, e.ip, e.device].join(' ').toLowerCase().includes(q)) continue
    out.push({ e, text })
  }
  return out
})

function clear() {
  if (confirm('Hapus seluruh log aktivitas?')) room.send('audit.clear')
}

function onKey(ev: KeyboardEvent) {
  if (ev.key === 'Escape') emit('close')
}
watch(
  () => props.open,
  async (o) => {
    if (o) {
      window.addEventListener('keydown', onKey)
      await nextTick()
      closeBtn.value?.focus()
    } else {
      window.removeEventListener('keydown', onKey)
    }
  },
)
onBeforeUnmount(() => window.removeEventListener('keydown', onKey))
</script>

<template>
  <Transition
    enter-from-class="opacity-0"
    leave-to-class="opacity-0"
    enter-active-class="transition duration-300"
    leave-active-class="transition duration-200"
  >
    <div
      v-if="open"
      class="fixed inset-0 z-50 flex items-center justify-center bg-black/50 p-3 sm:p-6"
      @click.self="emit('close')"
    >
      <div
        class="glass-thick flex max-h-[min(46rem,calc(100dvh-1.5rem))] w-full max-w-4xl flex-col overflow-hidden rounded-[28px]"
        role="dialog"
        aria-modal="true"
        aria-labelledby="audit-title"
      >
        <header class="flex items-start gap-3 px-5 pb-3 pt-5">
          <div class="min-w-0 flex-1">
            <h2 id="audit-title" class="text-[20px] font-semibold tracking-[-0.015em]">Log aktivitas</h2>
            <p class="mt-0.5 text-[13px] text-muted">Siapa melakukan apa, dari perangkat mana. Hanya host yang melihat ini.</p>
          </div>
          <button
            ref="closeBtn"
            class="press -mr-2 -mt-1 flex h-11 w-11 shrink-0 items-center justify-center rounded-full text-muted hover:bg-white/10 hover:text-fg"
            aria-label="Tutup log aktivitas"
            @click="emit('close')"
          >
            <Icon name="x" :size="20" />
          </button>
        </header>

        <div class="flex flex-wrap items-center gap-2 px-5 pb-3">
          <label class="relative min-w-0 flex-1 basis-56">
            <Icon name="search" :size="18" class="pointer-events-none absolute left-4 top-1/2 -translate-y-1/2 text-muted" />
            <input
              v-model="query"
              type="search"
              placeholder="Cari nama, aksi, IP, atau perangkat"
              aria-label="Cari log"
              class="fill-glass h-12 w-full rounded-full pl-11 pr-4 text-[16px] outline-none placeholder:text-muted focus:shadow-[inset_0_0_0_1.5px_rgb(255_255_255/0.7)] focus-visible:outline-none"
            />
          </label>
          <button
            class="press h-9 shrink-0 rounded-full px-4 text-[14px] font-medium tabular-nums"
            :class="!onlyDenied ? 'bg-accent-fill text-accent-fg shadow-[inset_0_1px_0_rgb(255_255_255/0.3)]' : 'fill-glass text-muted hover:text-fg'"
            :aria-pressed="!onlyDenied"
            @click="onlyDenied = false"
          >
            Semua {{ room.audit.length }}
          </button>
          <button
            class="press h-9 shrink-0 rounded-full px-4 text-[14px] font-medium tabular-nums"
            :class="onlyDenied ? 'bg-accent-fill text-accent-fg shadow-[inset_0_1px_0_rgb(255_255_255/0.3)]' : 'fill-glass text-muted hover:text-fg'"
            :aria-pressed="onlyDenied"
            @click="onlyDenied = true"
          >
            Ditolak {{ deniedCount }}
          </button>
          <button
            v-if="room.audit.length"
            class="press fill-glass h-9 shrink-0 rounded-full px-4 text-[14px] font-medium text-muted hover:text-fg"
            @click="clear"
          >
            Hapus log
          </button>
        </div>

        <div class="hidden gap-4 border-t border-line px-5 pb-2 pt-3 text-[12px] font-medium text-faint sm:grid sm:grid-cols-[5.5rem_minmax(0,1fr)_minmax(0,1.5fr)_8rem_minmax(0,1fr)]">
          <span>Waktu</span><span>Siapa</span><span>Aksi</span><span>IP</span><span>Perangkat</span>
        </div>

        <p v-if="!rows.length" class="border-t border-line px-5 py-10 text-center text-[15px] text-muted sm:border-t-0">
          {{
            room.audit.length
              ? 'Tidak ada yang cocok dengan filter ini.'
              : 'Belum ada aktivitas. Aksi tamu dan host muncul di sini.'
          }}
        </p>
        <ul v-else class="min-h-0 flex-1 divide-y divide-line overflow-y-auto border-t border-line px-5 sm:border-t-0" role="log" aria-live="polite">
          <li
            v-for="{ e, text } in rows"
            :key="e.id"
            class="grid grid-cols-[minmax(0,1fr)_auto] gap-x-4 gap-y-0.5 py-3 text-[14px] sm:grid-cols-[5.5rem_minmax(0,1fr)_minmax(0,1.5fr)_8rem_minmax(0,1fr)] sm:items-baseline"
          >
            <span class="order-2 text-right text-[12px] font-medium tabular-nums text-faint sm:order-none sm:text-left">
              {{ clock(e.at) }}<span v-if="day(e.at)" class="block">{{ day(e.at) }}</span>
            </span>
            <span class="order-1 min-w-0 font-semibold sm:order-none">
              {{ e.actorName }}<span v-if="e.actorHost" class="ml-1.5 text-[12px] font-medium text-muted">host</span>
            </span>
            <span class="order-3 col-span-2 min-w-0 sm:order-none sm:col-span-1" :class="e.denied ? 'text-amber-300' : 'text-muted'">
              {{ text }}<span v-if="e.denied" class="ml-1 text-[12px] font-medium">· ditolak, dikunci</span>
            </span>
            <span class="order-4 col-span-2 text-[13px] tabular-nums text-faint sm:order-none sm:col-span-1 sm:text-[14px] sm:text-muted">
              {{ e.ip || '-' }}<span class="sm:hidden"> · {{ e.device || 'perangkat tak dikenal' }}</span>
            </span>
            <span class="hidden min-w-0 text-muted sm:block">{{ e.device || '-' }}</span>
          </li>
        </ul>
        <p v-if="room.audit.length > SHOWN && rows.length >= SHOWN" class="border-t border-line px-5 py-2.5 text-[12px] text-faint">
          Menampilkan {{ SHOWN }} aksi terbaru.
        </p>
      </div>
    </div>
  </Transition>
</template>
