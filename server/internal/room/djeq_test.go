package room

import (
	"context"
	"math"
	"testing"
	"time"

	"youbejam/internal/player"
	"youbejam/internal/store"
)

func TestClampDJ(t *testing.T) {
	for _, c := range []struct{ in, want float64 }{
		{0, 0}, {-3.3, -3.5}, {2.2, 2}, {-100, djMin}, {100, djMax}, {math.NaN(), 0},
	} {
		if got := clampDJ(c.in); got != c.want {
			t.Errorf("clampDJ(%v) = %v, want %v", c.in, got, c.want)
		}
	}
}

func TestDJTargets(t *testing.T) {
	for _, c := range []struct {
		name string
		in   DJEQ
		want player.DJGains
	}{
		{"flat", DJEQ{}, player.DJGains{}},
		{"cuts", DJEQ{Low: -12, Mid: -3}, player.DJGains{Low: -12, Mid: -3}},
		{"boosts are real, other bands untouched", DJEQ{Low: 4, High: 6}, player.DJGains{Low: 4, High: 6}},
		{"kill ignores gain", DJEQ{Low: 6, KillLow: true, Mid: 2}, player.DJGains{Low: math.Inf(-1), Mid: 2}},
	} {
		if got := djTargets(c.in); got != c.want {
			t.Errorf("%s: djTargets = %+v, want %+v", c.name, got, c.want)
		}
	}
}

// mpv rebuilds lavfi graphs at their initial gains on a seek and sends no
// audio-reconfig, so the deck must forget what it applied (or the EQ stays
// flat after a seek while the room thinks it is set).
func TestDJResetOnSeek(t *testing.T) {
	for _, ev := range []string{"seek", "start-file", "audio-reconfig"} {
		r := testRoom()
		i := 1 - r.act
		d := r.decks[i]
		d.dj = player.DJGains{Low: math.Inf(-1), High: 6}
		d.djRetry = time.Now().Add(time.Hour)
		r.onMpv(i, player.Event{Event: ev})
		if d.dj != (player.DJGains{}) || !d.djRetry.IsZero() {
			t.Errorf("%s: deck dj = %+v retry %v, want a fresh graph", ev, d.dj, d.djRetry)
		}
	}
}

func TestDJCommands(t *testing.T) {
	r, _ := auditRoom()
	r.st.DJ = flatDJ(true)
	err := r.handle("g", cmd("dj.set", map[string]any{
		"low": -30, "mid": 2.2, "high": 9, "killLow": false, "killMid": false, "killHigh": true,
	}))
	if err != nil {
		t.Fatal(err)
	}
	d := r.st.DJ
	if d.Low != djMin || d.Mid != 2 || d.High != djMax || !d.KillHigh || d.KillLow {
		t.Errorf("dj.set stored %+v", d)
	}
	if !r.dirty["dj"] {
		t.Error("dj not marked dirty")
	}
	if e := r.auditLog[len(r.auditLog)-1]; e.Action != "dj.set" || e.Detail != "L -26 · M 2 · H kill" {
		t.Errorf("audit entry = %+v", e)
	}

	if err := r.handle("g", cmd("dj.set", map[string]any{})); err != nil {
		t.Fatal(err)
	}
	if got := r.st.DJ; got != flatDJ(true) {
		t.Errorf("empty dj.set left %+v", got)
	}

	r.st.Locks.EQ = true
	if err := r.handle("g", cmd("dj.set", map[string]any{"low": -6})); err == nil {
		t.Error("dj.set allowed despite EQ lock")
	}
}

func TestDJUnavailable(t *testing.T) {
	r, _ := auditRoom() // Config.DJ false
	if err := r.handle("g", cmd("dj.set", map[string]any{"low": -6})); err == nil {
		t.Error("dj.set accepted while DJ EQ is off")
	}
	if r.st.DJ.Low != 0 {
		t.Errorf("state changed: %+v", r.st.DJ)
	}
}

func TestDJPersisted(t *testing.T) {
	st, err := store.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	a := New(context.Background(), Config{Store: st, DJ: true})
	a.st.DJ.Low, a.st.DJ.KillMid = -12, true
	a.save()

	b := New(context.Background(), Config{Store: st, DJ: true})
	b.restore()
	want := flatDJ(true)
	want.Low, want.KillMid = -12, true
	if b.st.DJ != want {
		t.Errorf("restored %+v, want %+v", b.st.DJ, want)
	}

	// availability comes from the flag, not from the saved state
	c := New(context.Background(), Config{Store: st})
	c.restore()
	if c.st.DJ.Available {
		t.Error("restore turned DJ EQ on although -djeq=false")
	}
}
