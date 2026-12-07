// Opening a channel from anywhere a channel name shows (search rows, the
// queue, the playing song). The name's link asks; App.vue brings the search
// tab forward and SearchPanel.vue opens the view.
import { shallowRef } from 'vue'

export type ChannelRequest =
  | { kind: 'channel'; id: string; title: string } // open the channel's videos
  | { kind: 'search'; q: string } // run a keyword search instead

/** The latest request; a new object each time, so asking twice fires twice. */
export const channelRequest = shallowRef<ChannelRequest | null>(null)

const ID = /^UC[A-Za-z0-9_-]{22}$/
const TOPIC = /\s+-\s+Topic$/

/**
 * What a tap on a channel name does, or null when it can do nothing.
 *
 * YouTube's auto-generated "Artist - Topic" channels list no videos at all,
 * so their name searches the artist instead. Any other channel needs its id;
 * songs queued before ids were kept have none and stay plain text.
 */
export function channelTarget(name: string, id?: string): ChannelRequest | null {
  if (TOPIC.test(name)) {
    const q = name.replace(TOPIC, '').trim()
    return q ? { kind: 'search', q } : null
  }
  return id && ID.test(id) ? { kind: 'channel', id, title: name } : null
}

export function requestChannel(t: ChannelRequest) {
  channelRequest.value = { ...t }
}
