package room

import (
	"context"
	"errors"
	"slices"
	"sync"
	"testing"
	"time"

	"youbejam/internal/player"
)

// fakeAudio is an AudioFiles whose files are a map; Get answers from it (or
// with err) and records every call.
type fakeAudio struct {
	mu       sync.Mutex
	files    map[string]string
	err      error
	got      []string
	prefetch []string
}

func (f *fakeAudio) Find(id string) string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.files[id]
}

func (f *fakeAudio) Prefetch(id string, _ float64) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.prefetch = append(f.prefetch, id)
}

func (f *fakeAudio) Get(_ context.Context, id string, _ float64) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.got = append(f.got, id)
	if f.err != nil {
		return "", f.err
	}
	return f.files[id], nil
}

func audioRoom(fa *fakeAudio) *Room {
	r := testRoom()
	r.cfg.Audio = fa
	return r
}

// runAction runs the next closure a goroutine posted with r.do.
func runAction(t *testing.T, r *Room) {
	t.Helper()
	select {
	case f := <-r.actions:
		f()
	case <-time.After(2 * time.Second):
		t.Fatal("no action posted")
	}
}

func loadError(r *Room) {
	r.onMpv(r.act, player.Event{Event: "end-file", Reason: "error", FileError: "loading failed"})
}

func TestSourcePrefersTheFile(t *testing.T) {
	fa := &fakeAudio{files: map[string]string{"aaaaaaaaaaa": "/data/audio/aaaaaaaaaaa.m4a"}}
	r := audioRoom(fa)
	if got := r.source(Item{VideoID: "aaaaaaaaaaa"}); got != "/data/audio/aaaaaaaaaaa.m4a" {
		t.Errorf("source with a file = %q", got)
	}
	if got := r.source(Item{VideoID: "bbbbbbbbbbb"}); got != ytURL("bbbbbbbbbbb") {
		t.Errorf("source without a file = %q", got)
	}
	r.cfg.Video = true // the file has no picture
	if got := r.source(Item{VideoID: "aaaaaaaaaaa"}); got != ytURL("aaaaaaaaaaa") {
		t.Errorf("source with host video = %q", got)
	}
	if got := testRoom().source(Item{VideoID: "aaaaaaaaaaa"}); got != ytURL("aaaaaaaaaaa") {
		t.Errorf("source with no store = %q", got)
	}
}

func TestPrefetchAudioCurrentAndNext(t *testing.T) {
	fa := &fakeAudio{}
	r := audioRoom(fa)
	r.st.Current = &Item{ID: "1", VideoID: "cur"}
	r.st.Queue = []Item{{ID: "2", VideoID: "nxt"}, {ID: "3", VideoID: "later"}}
	r.prepare()
	r.prepare()
	if !slices.Equal(fa.prefetch, []string{"cur", "nxt"}) {
		t.Fatalf("prefetch = %v, want cur, nxt once", fa.prefetch)
	}
	// the next song starts: only the new next one is fetched
	r.st.Current = &r.st.Queue[0]
	r.st.Queue = r.st.Queue[1:]
	r.prepare()
	if !slices.Equal(fa.prefetch, []string{"cur", "nxt", "later"}) {
		t.Errorf("prefetch = %v, want later added", fa.prefetch)
	}
}

// A URL that fails is tried again from the file; the deck here is not up, so
// that load fails too and the room moves on, after one Get.
func TestLoadErrorRetriesFromFile(t *testing.T) {
	fa := &fakeAudio{files: map[string]string{"cur": "/a/cur.m4a"}}
	r := audioRoom(fa)
	r.st.Current = &Item{ID: "1", VideoID: "cur", Title: "Lagu"}
	r.st.Queue = []Item{{ID: "2", VideoID: "nxt"}}

	loadError(r)
	if !r.retried || r.st.Current.ID != "1" || !r.cur().loading {
		t.Fatalf("after the error: retried %v current %v loading %v, want a retry of 1", r.retried, r.st.Current.ID, r.cur().loading)
	}
	runAction(t, r)
	if !slices.Equal(fa.got, []string{"cur"}) {
		t.Errorf("Get calls = %v", fa.got)
	}
	if r.st.Current == nil || r.st.Current.ID != "2" {
		t.Errorf("current = %+v, want the next song after the retry failed", r.st.Current)
	}
}

func TestLoadErrorWithoutFileSkips(t *testing.T) {
	fa := &fakeAudio{err: errors.New("audio is unavailable")}
	r := audioRoom(fa)
	r.st.Current = &Item{ID: "1", VideoID: "cur"}
	r.st.Queue = []Item{{ID: "2", VideoID: "nxt"}}
	loadError(r)
	runAction(t, r)
	if r.st.Current == nil || r.st.Current.ID != "2" {
		t.Errorf("current = %+v, want the next song", r.st.Current)
	}
}

// The file itself failing is not retried: straight to the next song.
func TestLoadErrorOfTheFileSkips(t *testing.T) {
	fa := &fakeAudio{}
	r := audioRoom(fa)
	r.st.Current = &Item{ID: "1", VideoID: "cur"}
	r.st.Queue = []Item{{ID: "2", VideoID: "nxt"}}
	r.cur().local = true
	loadError(r)
	if len(fa.got) != 0 || r.st.Current == nil || r.st.Current.ID != "2" {
		t.Errorf("Get %v current %+v, want no retry and the next song", fa.got, r.st.Current)
	}
}

// A retry that comes back after the room moved on changes nothing.
func TestStaleRetryIgnored(t *testing.T) {
	fa := &fakeAudio{files: map[string]string{"cur": "/a/cur.m4a"}}
	r := audioRoom(fa)
	r.st.Current = &Item{ID: "1", VideoID: "cur"}
	r.st.Queue = []Item{{ID: "2", VideoID: "nxt"}, {ID: "3", VideoID: "x"}}
	loadError(r)
	_ = r.advance(0) // skipped by hand meanwhile (the load fails: no mpv)
	runAction(t, r)
	if r.st.Current == nil || r.st.Current.ID != "2" {
		t.Errorf("current = %+v, want 2 untouched by the stale retry", r.st.Current)
	}
}
