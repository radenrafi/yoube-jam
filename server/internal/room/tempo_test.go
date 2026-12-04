package room

import (
	"context"
	"math"
	"testing"
	"time"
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
