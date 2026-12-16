import { ref } from 'vue'

// "Dengar di sini": shared between VideoPane (drives the IFrame audio) and
// ListenControl (the button in the player stage).
export const listening = ref(false)
export const localVolume = ref(80)
/** True while this device waits for the host's audio file (the IFrame can't play the song). */
export const audioLoading = ref(false)
