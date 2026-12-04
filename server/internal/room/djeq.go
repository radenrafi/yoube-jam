package room

import (
	"math"
	"time"

	"youbejam/internal/player"
)

// DJ EQ: one setting for the whole room, applied to both decks so the
// incoming track of a crossfade already sounds the same. Kept across tracks
// and restarts (state.json). The decks run it as a 3-band isolator with a
// limiter (see player.djChain): boosts are real, a kill silences the band.

const (
	djMin = -26.0 // dB, like a DJ mixer's cut
	djMax = 6.0   // dB boost
)

func flatDJ(available bool) DJEQ {
	return DJEQ{Available: available, Min: djMin, Max: djMax}
}

// clampDJ rounds a gain to 0.5 dB within djMin..djMax (NaN = 0).
func clampDJ(g float64) float64 {
	if math.IsNaN(g) {
		return 0
	}
	return math.Round(math.Max(djMin, math.Min(djMax, g))*2) / 2
}

// djTargets turns the DJ EQ setting into band gains; a killed band is -Inf
// (silent) whatever its knob says.
func djTargets(d DJEQ) player.DJGains {
	band := func(g float64, kill bool) float64 {
		if kill {
			return math.Inf(-1)
		}
		return g
	}
	return player.DJGains{
		Low:  band(d.Low, d.KillLow),
		Mid:  band(d.Mid, d.KillMid),
		High: band(d.High, d.KillHigh),
	}
}

// djRetryEvery spaces retries while a deck's filter graph is not built yet
// (mpv builds it when a file's audio starts, and rejects af-command before).
const djRetryEvery = 500 * time.Millisecond

// applyDJ pushes the DJ EQ to every deck holding a file (only changed
// filters). Idle decks have no filter graph; mpv rebuilds the graph at its
// initial gains for every file, so onMpv resets deck.dj and this runs again.
func (r *Room) applyDJ() {
	if !r.st.DJ.Available {
		return
	}
	want := djTargets(r.st.DJ)
	now := time.Now()
	for i, d := range r.decks {
		if !d.up || !d.loaded || d.dj == want || now.Before(d.djRetry) {
			continue
		}
		if err := d.p.SetDJ(want, d.dj); err != nil {
			r.log.Debug("set dj eq", "deck", i, "err", err)
			d.djRetry = now.Add(djRetryEvery)
			continue
		}
		d.dj, d.djRetry = want, time.Time{}
	}
}

// djGraphReset notes that deck d's filter graph starts over at 0 dB.
func (d *deck) djGraphReset() {
	d.dj, d.djRetry = player.DJGains{}, time.Time{}
}

// setDJ stores a new DJ EQ setting from a client and applies it.
func (r *Room) setDJ(low, mid, high float64, killLow, killMid, killHigh bool) {
	d := &r.st.DJ
	d.Low, d.Mid, d.High = clampDJ(low), clampDJ(mid), clampDJ(high)
	d.KillLow, d.KillMid, d.KillHigh = killLow, killMid, killHigh
	r.mark("dj")
	r.applyDJ()
}
