package room

import (
	"errors"
	"strings"
	"unicode"
)

// maxName is the longest member name, in characters.
const maxName = 32

var errName = errors.New("Nama tidak boleh kosong atau hanya berisi karakter yang tidak terlihat")

// cleanName tidies a name sent by a client. Any script, emoji or symbol is
// fine; only a name that would show up blank is refused.
func cleanName(s string) (string, error) {
	s = strings.Join(strings.Fields(s), " ")
	if rs := []rune(s); len(rs) > maxName {
		s = strings.TrimSpace(string(rs[:maxName]))
	}
	if !strings.ContainsFunc(s, visible) {
		return "", errName
	}
	return s, nil
}

// visible reports whether c draws something by itself. Invisible characters
// next to a visible one are left alone: emoji and some scripts need them.
// Mirrored in web/src/composables/name.ts.
func visible(c rune) bool {
	switch c {
	case '\u2800', '\uFFFC', '\U0001D159': // symbols without ink: blank braille, object placeholder, null notehead
		return false
	}
	return !unicode.In(c, unicode.Cc, unicode.Cf, unicode.Z, unicode.M,
		unicode.Other_Default_Ignorable_Code_Point) // the last one has the Hangul fillers (U+3164, …)
}
