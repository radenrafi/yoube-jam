// Member names: any script, emoji or symbol, as long as something is visible,
// so nobody can join with a blank name. Mirrors server/internal/room/name.go,
// which has the final say.

/** A character that draws something by itself (not a space, filler, zero width or lone combining mark). */
const VISIBLE = /[^\p{Cc}\p{Cf}\p{Z}\p{M}\p{Default_Ignorable_Code_Point}\u2800\uFFFC\u{1D159}]/u

export const NAME_RULE = 'Nama tidak boleh kosong atau hanya berisi karakter yang tidak terlihat.'

/** The name as the server will store it, or '' when it would show up blank. */
export function cleanName(s: string): string {
  const n = [...s.trim().split(/\s+/).join(' ')].slice(0, 32).join('').trim()
  return VISIBLE.test(n) ? n : ''
}
