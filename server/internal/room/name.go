package room

import (
	"errors"
	"regexp"
	"strings"
)

// maxName is the longest member name, in characters.
const maxName = 32

// validName allows plain latin letters, digits and a little punctuation, with
// at least one letter. An allow list on purpose: invisible characters (U+3164,
// zero width ones, …) made members with a blank name, and there are too many
// of them to list. Mirrored in web/src/composables/name.ts.
var validName = regexp.MustCompile(`^[A-Za-z0-9 ._'-]*[A-Za-z][A-Za-z0-9 ._'-]*$`)

var errName = errors.New("Nama harus pakai huruf a-z (boleh ditambah angka, spasi, titik, strip)")

// cleanName tidies a name sent by a client, or refuses it.
func cleanName(s string) (string, error) {
	s = strings.ReplaceAll(s, "’", "'") // what phone keyboards type in "Ma'ruf"
	s = strings.Join(strings.Fields(s), " ")
	if rs := []rune(s); len(rs) > maxName {
		s = strings.TrimSpace(string(rs[:maxName]))
	}
	if !validName.MatchString(s) {
		return "", errName
	}
	return s, nil
}
