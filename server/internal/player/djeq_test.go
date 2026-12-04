package player

import (
	"math"
	"strings"
	"testing"
)

func TestDJArg(t *testing.T) {
	for _, c := range []struct {
		in   float64
		want string
	}{
		{math.Inf(-1), "0"}, // kill = silence
		{0, "0.00dB"},
		{-12, "-12.00dB"},
		{6, "6.00dB"},
		{-0.5, "-0.50dB"},
	} {
		if got := djArg(c.in); got != c.want {
			t.Errorf("djArg(%v) = %q, want %q", c.in, got, c.want)
		}
	}
}

// The band filter instances are the af-command targets used by SetDJ, and
// the limiter must not auto-level (that would change loudness when flat).
func TestDJChain(t *testing.T) {
	for _, s := range []string{"@dj:lavfi=[", "volume@lo=", "volume@mid=", "volume@hi=", "normalize=0", "level=0"} {
		if !strings.Contains(djChain, s) {
			t.Errorf("djChain lacks %q", s)
		}
	}
}
