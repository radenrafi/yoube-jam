package room

import (
	"slices"
	"testing"
	"time"

	"youbejam/internal/ytgate"
)

// blockedRoom plays song 1 with 2 and 3 queued; *until is what the gate says.
func blockedRoom(fa *fakeAudio) (*Room, *time.Time) {
	r := audioRoom(fa)
	until := new(time.Time)
	r.cfg.Blocked = func() time.Time { return *until }
	r.st.Current = &Item{ID: "1", VideoID: "cur"}
	r.st.Queue = []Item{{ID: "2", VideoID: "nxt"}, {ID: "3", VideoID: "x"}}
	return r, until
}

func wantHeld(t *testing.T, r *Room, id string, queued int) {
	t.Helper()
	if !r.held || r.st.Current == nil || r.st.Current.ID != id || len(r.st.Queue) != queued {
		t.Fatalf("held %v current %+v queue %d, want %s held with %d queued", r.held, r.st.Current, len(r.st.Queue), id, queued)
	}
	if r.status(); r.st.Status != StatusPaused {
		t.Errorf("status = %v, want paused", r.st.Status)
	}
}

func TestLoadErrorWhileBlockedHolds(t *testing.T) {
	r, until := blockedRoom(&fakeAudio{})
	*until = time.Now().Add(time.Minute)
	loadError(r)
	wantHeld(t, r, "1", 2)
}

// The download is what finds out: the song must wait then too.
func TestRetryFindsOutBlocked(t *testing.T) {
	r, until := blockedRoom(&fakeAudio{err: ytgate.ErrBlocked})
	r.setClock(42)
	loadError(r)
	*until = time.Now().Add(time.Minute)
	runAction(t, r)
	wantHeld(t, r, "1", 2)
	if r.st.Clock.Pos != 42 {
		t.Errorf("pos = %v, want 42 kept", r.st.Clock.Pos)
	}
}

func TestEndOfSongWhileBlocked(t *testing.T) {
	fa := &fakeAudio{files: map[string]string{"x": "/a/x.m4a"}}
	r, until := blockedRoom(fa)
	*until = time.Now().Add(time.Minute)
	if err := r.advance(0); err != errHeld {
		t.Fatalf("advance = %v, want errHeld", err)
	}
	wantHeld(t, r, "2", 1)
	// skipping by hand to a song that is on disk plays it (no mpv here: the
	// load itself fails, but it is not held)
	_ = r.advance(0)
	if r.held || r.st.Current.ID != "3" {
		t.Errorf("held %v current %+v, want 3 played from its file", r.held, r.st.Current)
	}
}

func TestPauseEndsStartsHeldSong(t *testing.T) {
	fa := &fakeAudio{}
	r, until := blockedRoom(fa)
	r.prepare()
	*until = time.Now().Add(time.Minute)
	r.checkBlocked()
	if r.st.BlockedUntil != until.UnixMilli() || !r.dirty["blockedUntil"] {
		t.Errorf("BlockedUntil = %d", r.st.BlockedUntil)
	}
	loadError(r)
	r.checkBlocked()
	wantHeld(t, r, "1", 2)

	*until = time.Time{}
	fa.prefetch = nil
	r.checkBlocked()
	r.prepare()
	if r.held || r.st.BlockedUntil != 0 || r.st.Current.ID != "1" {
		t.Errorf("held %v until %d current %+v, want 1 started", r.held, r.st.BlockedUntil, r.st.Current)
	}
	if !slices.Equal(fa.prefetch, []string{"cur", "nxt"}) {
		t.Errorf("prefetch = %v, want both asked again", fa.prefetch)
	}
}
