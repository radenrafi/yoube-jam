package audio

import "testing"

func TestVolRegex(t *testing.T) {
	for in, want := range map[string][2]string{
		"Volume: 0.40\n":         {"0.40", ""},
		"Volume: 1.00 [MUTED]\n": {"1.00", " [MUTED]"},
	} {
		m := volRe.FindStringSubmatch(in)
		if m == nil || m[1] != want[0] || m[2] != want[1] {
			t.Errorf("%q: %v", in, m)
		}
	}
}
