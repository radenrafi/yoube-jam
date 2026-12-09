package room

import (
	"context"
	"math"
	"testing"
	"time"

	"youbejam/internal/bpm"
)

func TestTempoRatio(t *testing.T) {
	cases := []struct {
		out, in float64
		want    float64 // 0 = no sync
	}{
		{120, 120, 1},
		{120, 125, 0.96},
		{126, 120, 1.05},
		{120, 100, 1.2}, // no limit on the difference
		{128, 100, 1.28},
		{140, 70, 1},      // double time
		{80, 158, 1.0127}, // half time (158/2 = 79)
		{100, 150, 1.3333},
		{0, 120, 0},
		{120, 0, 0},
	}
	for _, c := range cases {
		got, ok := tempoRatio(c.out, c.in)
		if c.want == 0 {
			if ok {
				t.Errorf("tempoRatio(%v,%v)=%v, want no sync", c.out, c.in, got)
			}
			continue
		}
		if !ok || math.Abs(got-c.want) > 0.001 {
			t.Errorf("tempoRatio(%v,%v)=%v,%v want %v", c.out, c.in, got, ok, c.want)
		}
	}
}

func testRoom() *Room {
	r := New(context.Background(), Config{})
	r.out = nopOut{}
	return r
}

type nopOut struct{}

func (nopOut) Broadcast([]byte)    {}
func (nopOut) Send(string, []byte) {}
func (nopOut) Close(string)        {}

func TestNextSync(t *testing.T) {
	r := testRoom()
	cur := Item{ID: "a", VideoID: "a", BPM: 120}
	r.st.Current = &cur
	r.st.Queue = []Item{{ID: "b", VideoID: "b", BPM: 125}}

	r.updateNextSync()
	if r.st.NextSync == nil || math.Abs(*r.st.NextSync-0.96) > 0.001 {
		t.Fatalf("NextSync=%v want ~0.96", r.st.NextSync)
	}
	if !r.dirty["nextSync"] {
		t.Error("nextSync not marked dirty")
	}
	clear(r.dirty)
	r.updateNextSync()
	if r.dirty["nextSync"] {
		t.Error("unchanged NextSync marked dirty again")
	}

	r.st.BPMSync = false
	r.updateNextSync()
	if r.st.NextSync != nil || !r.dirty["nextSync"] {
		t.Errorf("sync off: NextSync=%v dirty=%v", r.st.NextSync, r.dirty["nextSync"])
	}

	r.st.BPMSync = true
	r.st.Queue[0].BPM = 0 // unknown
	r.updateNextSync()
	if r.st.NextSync != nil {
		t.Errorf("unknown BPM: NextSync=%v", r.st.NextSync)
	}

	r.st.Queue[0].BPM = 125
	r.st.Crossfade = 0
	r.updateNextSync()
	if r.st.NextSync != nil {
		t.Errorf("crossfade off: NextSync=%v", r.st.NextSync)
	}
}

func TestTempoFor(t *testing.T) {
	r := testRoom()
	cur, next := Item{BPM: 120}, Item{BPM: 125}

	if got := r.tempoFor(cur, next); math.Abs(got-0.96) > 0.001 {
		t.Errorf("got %v want 0.96", got)
	}
	// the outgoing deck still eases back: match its effective tempo
	r.cur().speed = 1.05
	if got := r.tempoFor(cur, next); math.Abs(got-1.008) > 0.001 {
		t.Errorf("eased deck: got %v want 1.008", got)
	}
	r.cur().speed = 1
	if got := r.tempoFor(cur, Item{BPM: 100}); math.Abs(got-1.2) > 0.001 {
		t.Errorf("large gap: got %v want 1.2", got)
	}
	if got := r.tempoFor(cur, Item{}); got != 0 {
		t.Errorf("unknown bpm: got %v", got)
	}
	if got := r.tempoFor(cur, Item{BPM: 120.1}); got != 0 {
		t.Errorf("already matched: got %v", got)
	}
	r.st.BPMSync = false
	if got := r.tempoFor(cur, next); got != 0 {
		t.Errorf("sync off: got %v", got)
	}
}

func TestTickTempoHoldsThenEasesBack(t *testing.T) {
	r := testRoom()
	r.st.Status = StatusPlaying
	r.cur().speed = 0.96
	r.tempo = tempo{active: true, ratio: 0.96, last: time.Now()}

	// holding while the crossfade runs
	r.fade = fade{out: 1 - r.act, in: true, dur: time.Second, start: time.Now()}
	r.tickTempo()
	if r.cur().speed != 0.96 || !r.tempo.rampStart.IsZero() {
		t.Fatalf("not holding: speed=%v rampStart=%v", r.cur().speed, r.tempo.rampStart)
	}

	// fade over: ramp starts, halfway the speed is midway (smoothstep(.5)=.5)
	r.fade = fade{out: -1}
	r.tickTempo()
	if r.tempo.rampStart.IsZero() {
		t.Fatal("ramp did not start")
	}
	r.tempo.rampStart = time.Now().Add(-tempoRampBack / 2)
	r.tempo.stepAt = time.Time{}
	r.tickTempo()
	if got := r.cur().speed; math.Abs(got-0.98) > 0.002 {
		t.Errorf("mid-ramp speed=%v want ~0.98", got)
	}
	if rate := r.st.Clock.Rate; rate != 0 && math.Abs(rate-0.98) > 0.01 {
		t.Errorf("clock rate=%v", rate)
	}

	// paused: the ramp waits
	r.st.Status = StatusPaused
	before := r.tempo.rampStart
	time.Sleep(20 * time.Millisecond)
	r.tickTempo()
	if !r.tempo.rampStart.After(before) {
		t.Error("ramp advanced while paused")
	}

	// done: back to 1x, clock rate cleared
	r.st.Status = StatusPlaying
	r.tempo.rampStart = time.Now().Add(-tempoRampBack - time.Second)
	r.tickTempo()
	if r.cur().speed != 1 || r.tempo.active || r.st.Clock.Rate != 0 {
		t.Errorf("not finished: speed=%v active=%v rate=%v", r.cur().speed, r.tempo.active, r.st.Clock.Rate)
	}
}

func TestPositionUsesRate(t *testing.T) {
	r := testRoom()
	r.st.Status = StatusPlaying
	r.st.Clock = Clock{Pos: 10, At: nowMs() - 2000, Rate: 0.5}
	if got := r.position(); math.Abs(got-11) > 0.05 {
		t.Errorf("rate 0.5: position=%v want ~11", got)
	}
	r.st.Clock.Rate = 0
	if got := r.position(); math.Abs(got-12) > 0.05 {
		t.Errorf("rate unset: position=%v want ~12", got)
	}
}

func TestApplyBPM(t *testing.T) {
	r := testRoom()
	cur := Item{ID: "1", VideoID: "v1"}
	r.st.Current = &cur
	r.st.Queue = []Item{{ID: "2", VideoID: "v2"}, {ID: "3", VideoID: "v1"}}
	old := r.st.Queue

	r.applyBPM("v1", 123.4)
	if r.st.Current.BPM != 123.4 || r.st.Queue[1].BPM != 123.4 || r.st.Queue[0].BPM != 0 {
		t.Fatalf("current=%v queue=%v", r.st.Current, r.st.Queue)
	}
	if old[1].BPM != 0 {
		t.Error("applyBPM mutated the previously broadcast queue slice")
	}
	if !r.dirty["current"] || !r.dirty["queue"] {
		t.Errorf("dirty=%v", r.dirty)
	}
}

func TestBeatSeek(t *testing.T) {
	grid := func(b, phase float64) bpm.Grid { return bpm.Grid{BPM: b, Exact: b, Phase: phase} }
	// the next outgoing beat (every 0.5 s from 0.1) comes at 100.6, 0.3 s from now
	got := beatSeek(grid(120, 0.1), grid(120, 0.2), 100.3, 1, 1)
	if math.Abs(got-0.4) > 1e-9 {
		t.Fatalf("same tempo: start %.4f, want 0.4000", got)
	}
	// whatever the tempos and speeds, the incoming track is on one of its own
	// beats when the outgoing beat arrives, and never skips more than one beat
	for _, c := range []struct{ ob, ib, op, os, is float64 }{
		{120, 128, 187.31, 1, 120.0 / 128},
		{126, 100, 20.0, 1, 1.26},
		{100, 150, 301.77, 0.97, 2.0 / 3},
		{90, 90, 0.2, 1, 1},
	} {
		og, ig := grid(c.ob, 0.173), grid(c.ib, 0.311)
		start := beatSeek(og, ig, c.op, c.os, c.is)
		to, ti := 60/c.ob, 60/c.ib
		d := (og.Phase + math.Ceil((c.op-og.Phase)/to)*to - c.op) / c.os
		if start < 0 || start >= ti {
			t.Errorf("%+v: start %.3f outside one beat (%.3f)", c, start, ti)
		}
		if beat := (start + c.is*d - ig.Phase) / ti; math.Abs(beat-math.Round(beat)) > 1e-6 {
			t.Errorf("%+v: lands %.4f beats off the grid", c, beat-math.Round(beat))
		}
	}
}

func TestBeatOffset(t *testing.T) {
	grid := func(b, phase float64) bpm.Grid { return bpm.Grid{BPM: b, Exact: b, Phase: phase} }
	og, ig := grid(131, 0.31), grid(131, 0.05)
	// beats together: both decks a whole number of beats from their grids
	if o := beatOffset(og, ig, 100.0+og.Phase, 40.0+ig.Phase); math.Abs(o) > 0.05 {
		t.Errorf("a beat apart by %.3f s was read as %.3f", 60/131.0, o)
	}
	to := 60 / 131.0
	out := og.Phase + 77*to
	// the incoming beat falls 40 ms after the outgoing one
	if o := beatOffset(og, ig, out, ig.Phase+12*to-0.040); math.Abs(o-0.040) > 1e-6 {
		t.Errorf("late by 40 ms read as %.4f", o)
	}
	if o := beatOffset(og, ig, out, ig.Phase+12*to+0.025); math.Abs(o+0.025) > 1e-6 {
		t.Errorf("early by 25 ms read as %.4f", o)
	}
}
