<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import type { Commands } from '../api/protocol'
import { festiveMotion } from '../composables/festive'
import { showViz, vizAvailable } from '../composables/viz'
import { useRoom } from '../stores/room'
import { fmtFreq, throttle } from '../util'
import DjKnob from './DjKnob.vue'
import EqSlider from './EqSlider.vue'
import Icon from './Icon.vue'
import Toggle from './Toggle.vue'
import VolumeControl from './VolumeControl.vue'

const room = useRoom()
const eq = computed(() => room.state?.eq)
const canEq = computed(() => room.can('eq') && !!eq.value?.available)

// --- crossfade: same local-while-dragging pattern as volume ---
const CROSSFADE_MAX = 12
const xfDrag = ref<number | null>(null)
let xfRelease: number | undefined
const xfShown = computed(() => xfDrag.value ?? room.state?.crossfade ?? 0)
const sendXf = throttle((seconds: number) => room.send('crossfade.set', { seconds }), 150)
function onXf(e: Event) {
  const v = Number((e.target as HTMLInputElement).value)
  xfDrag.value = v
  sendXf(v)
  window.clearTimeout(xfRelease)
  xfRelease = window.setTimeout(() => (xfDrag.value = null), 1200)
}

// --- EQ bands ---
const bands = ref<number[]>([])
let bandsHeldUntil = 0
watch(
  () => eq.value?.bands,
  (b) => {
    if (b && Date.now() > bandsHeldUntil) bands.value = [...b]
  },
  { immediate: true },
)
const sendBands = throttle((b: number[]) => room.send('eq.bands', { bands: b }), 150)
function onBand(i: number, v: number) {
  const next = [...bands.value]
  next[i] = v
  bands.value = next
  bandsHeldUntil = Date.now() + 1500
  sendBands(next)
}
function resetBands() {
  const flat = bands.value.map(() => 0)
  bands.value = flat
  bandsHeldUntil = Date.now() + 1500
  room.send('eq.bands', { bands: flat })
}
// --- DJ EQ: knobs held locally while touched, server state otherwise ---
type DJSetting = Commands['dj.set']
const dj = computed(() => room.state?.dj)
const canDj = computed(() => room.can('eq') && !!dj.value?.available)
const djLocal = ref<DJSetting | null>(null)
let djRelease: number | undefined
const djShown = computed<DJSetting>(() => {
  const d = dj.value
  return (
    djLocal.value ?? {
      low: d?.low ?? 0,
      mid: d?.mid ?? 0,
      high: d?.high ?? 0,
      killLow: !!d?.killLow,
      killMid: !!d?.killMid,
      killHigh: !!d?.killHigh,
    }
  )
})
const djBands = [
  { key: 'low', kill: 'killLow', label: 'Low' },
  { key: 'mid', kill: 'killMid', label: 'Mid' },
  { key: 'high', kill: 'killHigh', label: 'High' },
] as const
const djFlat = computed(() => {
  const d = djShown.value
  return !d.low && !d.mid && !d.high && !d.killLow && !d.killMid && !d.killHigh
})
// one throttle for knobs and kills: a trailing send always carries the latest
const sendDj = throttle((d: DJSetting) => room.send('dj.set', d), 100)
function onDj(patch: Partial<DJSetting>) {
  const next = { ...djShown.value, ...patch }
  djLocal.value = next
  sendDj(next)
  window.clearTimeout(djRelease)
  djRelease = window.setTimeout(() => (djLocal.value = null), 1200)
}
function resetDj() {
  onDj({ low: 0, mid: 0, high: 0, killLow: false, killMid: false, killHigh: false })
}

const fmtGain = (g: number) => (g > 0 ? '+' : '') + g.toFixed(Math.abs(g) < 10 ? 1 : 0)
</script>

<template>
  <div class="divide-y divide-line">
    <!-- Volume -->
    <section class="space-y-2 pb-5">
      <div class="flex items-center justify-between px-1">
        <h2 class="text-[17px] font-semibold">Volume host</h2>
        <span v-if="room.state?.locks.volume" class="flex items-center gap-1 text-xs text-muted">
          <Icon name="lock" :size="12" /> dikunci host
        </span>
      </div>
      <p v-if="room.state?.volume && !room.state.volume.available" class="px-1 text-sm text-muted">
        Kontrol volume (wpctl) tidak tersedia di host.
      </p>
      <VolumeControl />
    </section>

    <!-- Crossfade -->
    <section class="space-y-2 py-5">
      <div class="flex items-center justify-between px-1">
        <h2 class="text-[17px] font-semibold">Crossfade</h2>
        <span class="text-[15px] tabular-nums" :class="xfShown ? 'text-fg' : 'text-muted'">
          {{ xfShown ? `${xfShown} dtk` : 'Mati' }}
        </span>
      </div>
      <input
        type="range"
        min="0"
        :max="CROSSFADE_MAX"
        step="1"
        :value="xfShown"
        :disabled="!room.can('volume')"
        class="slider w-full"
        :style="{ '--pct': (xfShown / CROSSFADE_MAX) * 100 + '%' }"
        aria-label="Durasi crossfade"
        :aria-valuetext="xfShown ? `${xfShown} detik` : 'Mati'"
        @input="onXf"
      />
      <p class="px-1 text-[13px] leading-relaxed text-muted">
        Lagu berikutnya mulai masuk sebelum lagu sekarang habis. Skip manual memakai fade singkat (maks. 3 detik).
        <span v-if="room.state?.locks.volume" class="inline-flex items-center gap-0.5">
          <Icon name="lock" :size="12" /> Dikunci host.
        </span>
      </p>

      <label class="flex items-center justify-between gap-4 px-1 pt-3">
        <span class="min-w-0">
          <span class="block text-[15px] font-medium">Sinkron BPM</span>
          <span class="block text-[13px] leading-relaxed text-muted">
            {{
              room.state?.crossfade
                ? 'Lagu berikutnya disamakan tempo dengan lagu sekarang saat crossfade, lalu pelan-pelan kembali normal. Selisih tempo besar terdengar lebih jelas berubah.'
                : 'Nyalakan crossfade dulu supaya tempo bisa disamakan.'
            }}
          </span>
        </span>
        <Toggle
          :model-value="!!room.state?.bpmSync"
          :disabled="!room.can('volume') || !room.state?.crossfade"
          label="Sinkron BPM"
          @update:model-value="(on) => room.send('bpmSync.set', { on })"
        />
      </label>
    </section>

    <!-- Tampilan: per perangkat, tidak mengubah apa pun di host -->
    <section v-if="vizAvailable || room.state?.christmas" class="space-y-4 py-5">
      <label v-if="vizAvailable" class="flex items-center justify-between gap-4 px-1">
        <span class="min-w-0">
          <span class="block text-[15px] font-medium">Latar bergerak</span>
          <span class="block text-[13px] leading-relaxed text-muted">
            Kunang-kunang di latar menyala mengikuti suara dari speaker host. Hanya berlaku di perangkat ini.
          </span>
        </span>
        <Toggle v-model="showViz" label="Latar bergerak" />
      </label>
      <label v-if="room.state?.christmas" class="flex items-center justify-between gap-4 px-1">
        <span class="min-w-0">
          <span class="block text-[15px] font-medium">Animasi Natal</span>
          <span class="block text-[13px] leading-relaxed text-muted">
            Salju, lampu berkedip, dan konfeti saat lagu ditambah. Matikan kalau HP terasa berat. Hanya berlaku di
            perangkat ini.
          </span>
        </span>
        <Toggle v-model="festiveMotion" label="Animasi Natal" />
      </label>
    </section>

    <!-- DJ EQ: ffmpeg filters on the mpv decks, music only -->
    <section v-if="dj?.available" class="space-y-4 py-5">
      <div class="flex items-center justify-between gap-2 px-1">
        <h2 class="text-[17px] font-semibold">DJ EQ</h2>
        <div class="flex items-center gap-3">
          <span v-if="room.state?.locks.eq" class="flex items-center gap-1 text-xs text-muted">
            <Icon name="lock" :size="12" /> dikunci
          </span>
          <button
            class="press h-8 rounded-full px-3 text-xs font-medium text-muted hover:bg-white/10 hover:text-fg disabled:opacity-40"
            :disabled="!canDj || djFlat"
            @click="resetDj"
          >
            Reset
          </button>
        </div>
      </div>
      <div class="grid grid-cols-3 justify-items-center">
        <DjKnob
          v-for="b in djBands"
          :key="b.key"
          :value="djShown[b.key]"
          :min="dj.min"
          :max="dj.max"
          :killed="djShown[b.kill]"
          :disabled="!canDj"
          :label="b.label"
          @input="(v) => onDj({ [b.key]: v })"
          @kill="(on) => onDj({ [b.kill]: on })"
        />
      </div>
      <p class="px-1 text-[13px] leading-relaxed text-muted">
        Hanya musik, langsung terdengar tanpa jeda dan tetap untuk lagu berikutnya. Seret knob ke atas atau bawah,
        ketuk dua kali untuk kembali ke 0. Kill mematikan satu band.
      </p>
    </section>

    <!-- EQ -->
    <section class="space-y-4 pt-5" style="display: none">
      <div class="flex items-center justify-between gap-2 px-1">
        <h2 class="text-[17px] font-semibold">{{ dj?.available ? 'Equalizer master' : 'Equalizer' }}</h2>
        <div class="flex items-center gap-3">
          <span v-if="room.state?.locks.eq" class="flex items-center gap-1 text-xs text-muted">
            <Icon name="lock" :size="12" /> dikunci
          </span>
          <label v-if="eq?.available" class="flex items-center gap-2 text-[15px]">
            <span class="text-muted">Bypass</span>
            <Toggle
              :model-value="!!eq?.bypass"
              :disabled="!canEq"
              label="Bypass equalizer"
              @update:model-value="(on) => room.send('eq.bypass', { on })"
            />
          </label>
        </div>
      </div>

      <p v-if="eq && !eq.available" class="fill-glass rounded-[18px] p-3 text-sm text-muted">
        EasyEffects tidak ditemukan di host, EQ tidak tersedia.
      </p>

      <template v-else-if="eq">
        <div class="no-scrollbar -mx-1 flex gap-2 overflow-x-auto px-1 pb-1 lg:flex-wrap">
          <button
            v-for="p in eq.presets"
            :key="p"
            class="press h-9 shrink-0 rounded-full px-3.5 text-sm font-medium disabled:opacity-40"
            :class="
              p === eq.preset
                ? 'bg-accent-fill text-accent-fg shadow-[inset_0_1px_0_rgb(255_255_255/0.3)]'
                : 'fill-glass text-muted hover:text-fg'
            "
            :aria-pressed="p === eq.preset"
            :disabled="!canEq"
            @click="room.send('eq.preset', { name: p })"
          >
            {{ p }}
          </button>
        </div>

        <div class="transition-opacity" :class="{ 'opacity-45': eq.bypass }">
          <div class="mb-2 flex items-center justify-between px-1 text-xs text-muted">
            <span class="tabular-nums">±{{ eq.maxGain }} dB</span>
            <button
              class="press h-8 rounded-full px-3 font-medium hover:bg-white/10 hover:text-fg disabled:opacity-40"
              :disabled="!canEq"
              @click="resetBands"
            >
              Reset
            </button>
          </div>
          <div class="grid grid-cols-10">
            <div v-for="(f, i) in eq.freqs" :key="f" class="flex flex-col items-center gap-1.5">
              <span class="text-[10px] font-medium tabular-nums text-muted">{{ fmtGain(bands[i] ?? 0) }}</span>
              <EqSlider
                :value="bands[i] ?? 0"
                :min="-eq.maxGain"
                :max="eq.maxGain"
                :step="0.5"
                :disabled="!canEq"
                :label="`${fmtFreq(f)} Hz`"
                @input="(v) => onBand(i, v)"
              />
              <span class="text-[10px] font-medium text-faint">{{ fmtFreq(f) }}</span>
            </div>
          </div>
        </div>
        <p class="px-1 text-[13px] leading-relaxed text-muted">
          <template v-if="dj?.available">Berlaku untuk semua suara host, bukan hanya musik.</template>
          Menggeser slider menyimpan preset "Yoube Jam Custom" di EasyEffects. Preset lain yang dipilih memuat isinya
          ke slider bila preset itu memakai EQ 10 band.
        </p>
      </template>
    </section>
  </div>
</template>
