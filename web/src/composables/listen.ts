import { ref } from 'vue'

// "Dengar di sini": shared between VideoPane (drives the IFrame audio) and
// ListenControl (the button in the player stage).
export const listening = ref(false)
export const localVolume = ref(80)
/** False when the video can't play on this device (no API / not embeddable). */
export const videoPlayable = ref(false)
