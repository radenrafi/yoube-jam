export function fmtTime(sec: number): string {
  if (!isFinite(sec) || sec < 0) sec = 0
  sec = Math.floor(sec)
  const h = Math.floor(sec / 3600)
  const m = Math.floor((sec % 3600) / 60)
  const s = sec % 60
  const ss = String(s).padStart(2, '0')
  return h > 0 ? `${h}:${String(m).padStart(2, '0')}:${ss}` : `${m}:${ss}`
}

export function fmtFreq(f: number): string {
  return f >= 1000 ? `${f / 1000}k` : String(f)
}

/** Calls fn at most once per `ms`, always delivering the last value. */
export function throttle<A extends unknown[]>(fn: (...a: A) => void, ms: number) {
  let last = 0
  let timer: number | undefined
  let pending: A | null = null
  return (...a: A) => {
    pending = a
    const wait = ms - (Date.now() - last)
    if (wait <= 0) {
      last = Date.now()
      window.clearTimeout(timer)
      timer = undefined
      fn(...a)
      pending = null
    } else if (timer === undefined) {
      timer = window.setTimeout(() => {
        timer = undefined
        last = Date.now()
        if (pending) fn(...pending)
        pending = null
      }, wait)
    }
  }
}

export function looksLikeYouTube(s: string): boolean {
  s = s.trim()
  return /^[A-Za-z0-9_-]{11}$/.test(s) || /(youtube\.com|youtu\.be)\//i.test(s)
}

const compact = new Intl.NumberFormat('id-ID', { notation: 'compact', maximumFractionDigits: 1 })

/** "2,1 M"; '' when unknown. */
export function fmtCount(n: number | undefined): string {
  return n && n > 0 ? compact.format(n) : ''
}

/** "2,1 M x ditonton"; '' when unknown. */
export function fmtViews(n: number | undefined): string {
  return n && n > 0 ? `${compact.format(n)} x ditonton` : ''
}

export function looksLikePlaylist(s: string): boolean {
  s = s.trim()
  return /(youtube\.com|youtu\.be)\//i.test(s) && /[?&]list=[A-Za-z0-9_-]{10,}/.test(s)
}

// Search rows: playlists sit among the songs at fixed slots (2nd, 5th, 8th row).
// Fewer songs than slots: the leftover playlists go to the end.
export const PLAYLIST_SLOTS = [1, 4, 7]
export function interleave<A, B>(songs: A[], lists: B[]): Array<{ song: A } | { list: B }> {
  const rows: Array<{ song: A } | { list: B }> = []
  let s = 0
  let l = 0
  for (let i = 0; s < songs.length || l < lists.length; i++) {
    if (l < lists.length && (PLAYLIST_SLOTS[l] === i || s >= songs.length)) rows.push({ list: lists[l++] })
    else rows.push({ song: songs[s++] })
  }
  return rows
}
