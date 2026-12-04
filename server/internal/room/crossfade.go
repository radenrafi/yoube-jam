package room

import (
	"math"
	"time"

	"youbejam/internal/player"
)

// Crossfade uses two mpv instances ("decks"). The active deck plays the
// current item; the other one either sits idle, holds the next queue item
// preloaded (paused, silent, no video), or is fading out the previous item.
// Only events from the active deck drive room state.

const (
	crossfadeMax     = 12               // seconds, UI upper bound
	crossfadeDefault = 6                // seconds, when nothing was saved
	preloadLead      = 20 * time.Second // preload this long before the fade starts
	skipFadeMax      = 3 * time.Second  // manual next/prev/playNow fade cap
	endMargin        = time.Second      // streams often end a bit before their duration

	// BPM sync: the incoming track plays at the speed that matches its tempo
	// to the outgoing one, for the whole fade, then eases back to 1x.
	tempoRampBack   = 8 * time.Second // easing back to 1x after the fade
	tempoStepEvery  = 100 * time.Millisecond
	tempoSyncEvery  = 500 * time.Millisecond // clock re-anchor while the speed changes
	minBPMDuration  = 30                     // seconds; shorter tracks are not analysed
	tempoNoopWithin = 0.002
)

type deck struct {
	p         *player.MPV
	up        bool           // IPC connected
	loaded    bool           // holds a file we asked for
	loading   bool           // waiting for first playback-restart
	buffering bool           // paused-for-cache
	paused    bool           // mpv "pause" property
	entryID   int64          // mpv playlist entry of its file
	speed     float64        // mpv playback speed last set (1 = normal)
	dj        player.DJGains // DJ EQ filter gains in effect (zero = fresh filter graph)
	djRetry   time.Time      // no DJ EQ retry before this (graph not built yet)
}

func (d *deck) audible() bool { return d.up && d.loaded && !d.loading && !d.paused }

// preload is the next queue item waiting on the standby deck.
type preload struct {
	itemID string
	ready  bool // got playback-restart
	failed bool // load error; don't try again for this item
}

// tempo is the BPM-sync speed shift of the active deck: held at ratio while
// the crossfade runs, then eased to 1 over tempoRampBack.
type tempo struct {
	active    bool
	ratio     float64
	rampStart time.Time // zero while holding
	last      time.Time // previous tick
	stepAt    time.Time
	syncAt    time.Time
}

// fade is a running (or pending) transition. out is the deck fading out, or
// -1. When in is true the active deck fades in alongside. start is zero
// while the incoming deck is still loading.
type fade struct {
	out   int
	in    bool
	from  float64 // gain of the outgoing deck when the fade began
	dur   time.Duration
	start time.Time
}

func (r *Room) cur() *deck   { return r.decks[r.act] }
func (r *Room) other() *deck { return r.decks[1-r.act] }

func (r *Room) crossfadeDur() time.Duration {
	return time.Duration(r.st.Crossfade) * time.Second
}

func (r *Room) skipFade() time.Duration { return min(r.crossfadeDur(), skipFadeMax) }

// setSpeed sets deck i's playback speed (skipping no-op writes).
func (r *Room) setSpeed(i int, v float64) {
	d := r.decks[i]
	if d.speed == v {
		return
	}
	d.speed = v
	if d.up {
		if err := d.p.SetSpeed(v); err != nil {
			r.log.Debug("set speed", "deck", i, "err", err)
		}
	}
}

// tempoRatio is the playback speed for a track of inBPM so that it matches
// outBPM. Half/double time is used when it needs the smaller change, so the
// result stays within about 0.7x..1.4x. ok is false when a BPM is unknown.
func tempoRatio(outBPM, inBPM float64) (ratio float64, ok bool) {
	if outBPM <= 0 || inBPM <= 0 {
		return 0, false
	}
	r := outBPM / inBPM
	ratio = r
	for _, m := range [...]float64{2, 0.5} {
		if c := r * m; math.Abs(math.Log(c)) < math.Abs(math.Log(ratio)) {
			ratio = c
		}
	}
	return ratio, true
}

// tempoFor decides the speed of next when it is crossfaded in after cur.
// 0 = leave it at normal speed.
func (r *Room) tempoFor(cur, next Item) float64 {
	if !r.st.BPMSync {
		return 0
	}
	if cur.BPM <= 0 || next.BPM <= 0 {
		r.log.Info("bpm sync skipped: tempo unknown", "from", cur.BPM, "to", next.BPM)
		return 0
	}
	// the outgoing deck may itself still be easing back to 1x
	out := cur.BPM * r.cur().speed
	ratio, _ := tempoRatio(out, next.BPM)
	if math.Abs(ratio-1) < tempoNoopWithin {
		return 0
	}
	r.log.Info("tempo sync", "from", out, "to", next.BPM, "ratio", math.Round(ratio*1000)/1000)
	return ratio
}

// updateNextSync keeps State.NextSync (shown in the UI) in line with what
// tempoFor would do for the next queue item. It uses the native tempo of the
// current item so it stays stable while a ramp is running.
func (r *Room) updateNextSync() {
	var v *float64
	if r.st.BPMSync && r.st.Crossfade > 0 && r.st.Current != nil && len(r.st.Queue) > 0 {
		if ratio, ok := tempoRatio(r.st.Current.BPM, r.st.Queue[0].BPM); ok && math.Abs(ratio-1) >= tempoNoopWithin {
			x := math.Round(ratio*1000) / 1000
			v = &x
		}
	}
	if old := r.st.NextSync; (old == nil) != (v == nil) || (v != nil && *old != *v) {
		r.st.NextSync = v
		r.mark("nextSync")
	}
}

func (r *Room) setGain(i int, g float64) {
	if d := r.decks[i]; d.up {
		if err := d.p.SetGain(g); err != nil {
			r.log.Debug("set gain", "deck", i, "err", err)
		}
	}
	if i == r.act {
		r.gainAct = g
	}
}

// showVideo makes deck i own the host video window; hideVideo releases it.
func (r *Room) showVideo(i int, track bool) {
	if !r.cfg.Video || !r.decks[i].up {
		return
	}
	_ = r.decks[i].p.SetProp("force-window", true)
	if track {
		_ = r.decks[i].p.SetProp("vid", "auto")
	}
}

func (r *Room) hideVideo(i int) {
	if r.cfg.Video && r.decks[i].up {
		_ = r.decks[i].p.SetProp("force-window", false)
	}
}

// stopDeck stops a non-active deck and closes its window.
func (r *Room) stopDeck(i int) {
	d := r.decks[i]
	d.loaded, d.loading, d.buffering = false, false, false
	if !d.up {
		return
	}
	_ = d.p.Stop()
	r.hideVideo(i)
	_ = d.p.SetGain(1)
	r.setSpeed(i, 1)
}

func (r *Room) dropPreload() {
	if r.pre == nil {
		return
	}
	r.pre = nil
	if r.fade.out != 1-r.act {
		r.stopDeck(1 - r.act)
	}
}

// endFade cuts any transition short: the outgoing deck stops now. With
// restore, the active deck jumps back to full volume.
func (r *Room) endFade(restore bool) {
	if r.fade.out >= 0 {
		out := r.fade.out
		r.fade = fade{out: -1}
		r.stopDeck(out)
		if out == r.act {
			r.cur().loaded = false
		}
	}
	if restore && r.gainAct < 1 {
		r.setGain(r.act, 1)
	}
}

// swapTo makes it the current item. When the current deck is audible and a
// fade length is given, the item starts on the other deck and the two are
// crossfaded; a matching preload is reused either way.
func (r *Room) swapTo(it Item, start float64, dur time.Duration) error {
	r.retried = false
	r.wantBPM(it)
	speed := r.nextTempo // set by autoCrossfade only
	r.nextTempo = 0
	r.tempo = tempo{}
	gain := r.gainAct
	r.endFade(false)
	old, n := r.act, 1-r.act
	od, nd := r.decks[old], r.decks[n]

	reuse := r.pre != nil && r.pre.itemID == it.ID && !r.pre.failed && start == 0 && nd.up && nd.loaded
	cross := dur > 0 && od.audible() && nd.up
	if !reuse && !cross {
		r.dropPreload()
		if gain < 1 {
			r.setGain(r.act, 1)
		}
		return r.load(it, start, false, "")
	}

	if cross && speed > 0 {
		r.setSpeed(n, speed) // before it is unpaused
	}
	ready := false
	if reuse {
		ready = r.pre.ready
		r.pre = nil
		if !cross {
			_ = nd.p.SetGain(1)
		}
		r.showVideo(n, true)
		if err := nd.p.SetPause(false); err != nil {
			reuse = false
		}
	}
	if !reuse {
		r.dropPreload()
		r.pre = nil
		if cross {
			_ = nd.p.SetGain(0)
		} else {
			_ = nd.p.SetGain(1)
		}
		r.showVideo(n, false)
		id, err := nd.p.Load(ytURL(it.VideoID), start, false, "")
		if err != nil {
			r.stopDeck(n)
			if gain < 1 {
				r.setGain(r.act, 1)
			}
			return r.load(it, start, false, "")
		}
		nd.entryID = id
	}

	r.act = n
	if cross && speed > 0 {
		now := time.Now()
		r.tempo = tempo{active: true, ratio: speed, last: now}
	}
	r.st.Current = &it
	r.mark("current")
	r.setClock(start)
	nd.loaded, nd.loading, nd.buffering, nd.paused = true, !ready, false, false

	if cross {
		r.gainAct = 0
		r.fade = fade{out: old, in: true, from: gain, dur: dur}
		if ready {
			r.fade.start = time.Now()
		}
	} else {
		r.gainAct = 1
		r.stopDeck(old)
	}
	return nil
}

// fadeOutStop fades the current deck to silence and then stops it (queue
// ran out). Returns false when there is nothing audible to fade.
func (r *Room) fadeOutStop(dur time.Duration) bool {
	if dur <= 0 || !r.cur().audible() {
		return false
	}
	gain := r.gainAct
	r.endFade(false)
	r.dropPreload()
	r.cur().loaded = false
	r.fade = fade{out: r.act, from: gain, dur: dur, start: time.Now()}
	return true
}

// tick runs often: steps a running fade, preloads the next item, and starts
// the end-of-track crossfade.
func (r *Room) tick() {
	if f := r.fade; f.out >= 0 && !f.start.IsZero() {
		t := math.Min(1, float64(time.Since(f.start))/float64(f.dur))
		if t >= 1 {
			r.endFade(true)
		} else {
			_ = r.decks[f.out].p.SetGain(f.from * math.Cos(t*math.Pi/2))
			if f.in {
				r.setGain(r.act, math.Sin(t*math.Pi/2))
			}
		}
	}
	r.tickTempo()
	r.applyDJ() // no-op unless a deck's filter graph was rebuilt
	r.autoCrossfade()
}

// tickTempo eases the active deck's speed back to 1 once the crossfade that
// started a tempo shift is over. While paused or loading the ramp waits.
func (r *Room) tickTempo() {
	tp := &r.tempo
	if !tp.active {
		return
	}
	now := time.Now()
	dt := now.Sub(tp.last)
	tp.last = now
	if r.fade.out >= 0 {
		return // holding the matched speed through the fade
	}
	if tp.rampStart.IsZero() {
		tp.rampStart, tp.stepAt, tp.syncAt = now, now, now
	} else if r.st.Status != StatusPlaying {
		tp.rampStart = tp.rampStart.Add(dt)
		return
	}
	t := math.Min(1, float64(now.Sub(tp.rampStart))/float64(tempoRampBack))
	if t >= 1 {
		pos := r.position()
		r.setSpeed(r.act, 1)
		r.tempo = tempo{}
		r.setClock(pos)
		r.syncClock()
		return
	}
	if now.Sub(tp.stepAt) >= tempoStepEvery {
		tp.stepAt = now
		r.setSpeed(r.act, tp.ratio+(1-tp.ratio)*t*t*(3-2*t))
	}
	if now.Sub(tp.syncAt) >= tempoSyncEvery {
		tp.syncAt = now
		r.syncClock()
	}
}

func (r *Room) autoCrossfade() {
	x := r.crossfadeDur()
	c, d := r.st.Current, r.cur()
	if x <= 0 || c == nil || c.Duration <= 0 || !d.audible() || r.st.Status != StatusPlaying ||
		len(r.st.Queue) == 0 || r.fade.out >= 0 || !r.other().up {
		if r.pre != nil && (x <= 0 || len(r.st.Queue) == 0 || r.pre.itemID != r.st.Queue[0].ID) {
			r.dropPreload()
		}
		return
	}
	next := r.st.Queue[0]
	if r.pre != nil && r.pre.itemID != next.ID {
		r.dropPreload()
	}
	x = min(x, time.Duration(c.Duration*float64(time.Second))/2)
	// wall-clock time left: media time runs at the deck's speed
	remaining := time.Duration((c.Duration - r.position()) / math.Max(0.5, d.speed) * float64(time.Second))
	if r.pre == nil && remaining <= x+preloadLead && remaining > time.Second {
		r.preloadNext(next)
		return
	}
	if r.pre != nil && r.pre.ready && !r.pre.failed && remaining <= x+endMargin {
		r.nextTempo = r.tempoFor(*c, next)
		err := r.advance(x)
		r.nextTempo = 0
		if err != nil {
			r.toastAll(err.Error(), "error")
		}
	}
}

func (r *Room) preloadNext(it Item) {
	n := 1 - r.act
	nd := r.decks[n]
	extra := ""
	if r.cfg.Video {
		extra = "vid=no" // no window until it actually plays
	}
	_ = nd.p.SetGain(0)
	id, err := nd.p.Load(ytURL(it.VideoID), 0, true, extra)
	r.pre = &preload{itemID: it.ID, failed: err != nil}
	if err == nil {
		nd.entryID = id
		nd.loaded, nd.loading, nd.paused = true, true, true
	}
}

// onStandby handles events from the non-active deck.
func (r *Room) onStandby(i int, ev player.Event) {
	d := r.decks[i]
	switch ev.Event {
	case "ready", "down":
		if r.fade.out == i {
			r.fade = fade{out: -1}
		}
		if r.pre != nil && i != r.act {
			r.pre = nil
		}
		d.loaded, d.loading, d.buffering = false, false, false
		if ev.Event == "ready" {
			r.hideVideo(i)
		}
	case "playback-restart":
		if r.pre != nil && d.loaded {
			r.pre.ready = true
			d.loading = false
		}
	case "end-file":
		if ev.PlaylistEntry != 0 && ev.PlaylistEntry != d.entryID {
			return
		}
		if r.pre != nil && ev.Reason == "error" {
			r.log.Info("preload failed", "err", ev.FileError)
			r.pre.failed = true
			d.loaded = false
		}
	}
}

func ytURL(id string) string { return "https://www.youtube.com/watch?v=" + id }
