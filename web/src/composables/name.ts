// Member names: plain latin letters, digits and a little punctuation, with at
// least one letter, so nobody can join with an invisible name. Mirrors
// server/internal/room/name.go, which has the final say.

const VALID = /^[A-Za-z0-9 ._'-]*[A-Za-z][A-Za-z0-9 ._'-]*$/

export const NAME_RULE = 'Nama harus pakai huruf a-z (boleh ditambah angka, spasi, titik, strip).'

/** The name as the server will store it, or '' when it is not allowed. */
export function cleanName(s: string): string {
  const n = s.replaceAll('’', "'").trim().split(/\s+/).join(' ').slice(0, 32).trim()
  return VALID.test(n) ? n : ''
}
