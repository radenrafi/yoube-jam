import { ref, watch } from 'vue'

// Desktop layout choices of this device.

// Theater ("bioskop"): the video takes the page's place beside the rail.
// Only applies at >=1024px; phones ignore it.
const KEY = 'yj:theater'
function readFlag(): boolean {
  try {
    return localStorage.getItem(KEY) === '1'
  } catch {
    return false
  }
}
export const theater = ref(readFlag())
watch(theater, (v) => {
  try {
    localStorage.setItem(KEY, v ? '1' : '0')
  } catch {
    /* private mode */
  }
})
