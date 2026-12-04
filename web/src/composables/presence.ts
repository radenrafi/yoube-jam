import { ref } from 'vue'

/** Whether this page is visible AND its window has focus. */
export const focused = ref(false)

/**
 * Keeps `focused` current and reports every change. `report` returns false when
 * it could not send, so the next check retries. Returns a function that forces
 * a new report (after a reconnect the server knows nothing).
 */
export function startPresence(report: (focused: boolean) => boolean): () => void {
  let last: boolean | null = null
  const check = () => {
    // hasFocus() stays true when focus is inside the YouTube iframe
    focused.value = document.visibilityState === 'visible' && document.hasFocus()
    if (focused.value !== last && report(focused.value)) last = focused.value
  }
  window.addEventListener('focus', check)
  // wait a tick: clicking into the iframe blurs the window but keeps focus
  window.addEventListener('blur', () => window.setTimeout(check, 0))
  document.addEventListener('visibilitychange', check)
  // leaving the window while the iframe has focus fires no event here
  window.setInterval(check, 1000)
  check()
  return () => {
    last = null
    check()
  }
}
