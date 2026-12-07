import { computed, onScopeDispose, ref } from 'vue'
import { useRoom } from '../stores/room'
import { fmtTime } from '../util'

/**
 * Playback state and actions shared by every transport: the phone sheet
 * (NowPlaying), the desktop bar (PlayerBar) and the mini-player. Each caller
 * gets its own seek-drag state.
 */
export function useTransport() {
  const room = useRoom()
  const cur = computed(() => room.state?.current ?? null)
  const status = computed(() => room.state?.status ?? 'idle')
  const duration = computed(() => cur.value?.duration ?? 0)
  const canPlay = computed(() => room.can('playback'))
  const canSeek = computed(() => canPlay.value && duration.value > 0)
  /** Play does something: a song is loaded or one is waiting in the queue. */
  const canStart = computed(() => canPlay.value && (!!cur.value || !!room.state?.queue.length))

  // the position follows the pointer while seeking, the host clock otherwise
  const dragging = ref(false)
  const dragValue = ref(0)
  const shown = computed(() => (dragging.value ? dragValue.value : room.position))
  const seeking = computed(() => (dragging.value ? dragValue.value : null))

  let release: number | undefined
  function onInput(pos: number) {
    window.clearTimeout(release)
    dragging.value = true
    dragValue.value = pos
  }
  function onChange(pos: number) {
    room.send('seek', { pos })
    // keep showing the target until the server confirms
    release = window.setTimeout(() => (dragging.value = false), 400)
  }
  onScopeDispose(() => window.clearTimeout(release))

  const elapsed = computed(() => fmtTime(shown.value))
  const remaining = computed(() =>
    duration.value > 0 ? '-' + fmtTime(Math.max(0, duration.value - shown.value)) : cur.value ? 'LIVE' : '0:00',
  )

  function toggle() {
    room.send(status.value === 'playing' ? 'pause' : 'play')
  }
  const prev = () => room.send('prev')
  const next = () => room.send('next')

  return {
    cur,
    status,
    duration,
    canPlay,
    canSeek,
    canStart,
    seeking,
    elapsed,
    remaining,
    onInput,
    onChange,
    toggle,
    prev,
    next,
  }
}
