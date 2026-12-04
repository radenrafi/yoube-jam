import { onScopeDispose, ref, type Ref } from 'vue'

/** Reactive `matchMedia`. */
export function useMedia(query: string): Ref<boolean> {
  const mql = window.matchMedia(query)
  const matches = ref(mql.matches)
  const on = (e: MediaQueryListEvent) => (matches.value = e.matches)
  mql.addEventListener('change', on)
  onScopeDispose(() => mql.removeEventListener('change', on))
  return matches
}
