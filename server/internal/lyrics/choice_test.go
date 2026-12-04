package lyrics

import (
	"context"
	"encoding/json"
	"math"
	"net/http"
	"path/filepath"
	"sync/atomic"
	"testing"
)

// fakeLRCLIB serves one auto-matchable record (wrong song) via /api/get and a
// correct record 42 via /api/get/42 and /api/search.
func fakeLRCLIB(t *testing.T, autoHits *atomic.Int32) (*Client, func()) {
	return testClient(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/get":
			autoHits.Add(1)
			_ = json.NewEncoder(w).Encode(record{ID: 7, TrackName: "Song", ArtistName: "Wrong", Duration: 100, PlainLyrics: "wrong words"})
		case "/api/get/42":
			_ = json.NewEncoder(w).Encode(record{ID: 42, TrackName: "Song", ArtistName: "Right", Duration: 101, SyncedLyrics: "[00:01.00]right words"})
		case "/api/get/43":
			_ = json.NewEncoder(w).Encode(record{ID: 43, TrackName: "Song", ArtistName: "Right", Instrumental: true})
		case "/api/search":
			_ = json.NewEncoder(w).Encode([]record{
				{ID: 9, TrackName: "Unrelated", ArtistName: "Nobody", Duration: 300, PlainLyrics: "x"},
				{ID: 42, TrackName: "Song", ArtistName: "Artist", Duration: 101, SyncedLyrics: "[00:01.00]right words"},
				{ID: 42, TrackName: "Song", ArtistName: "Artist", Duration: 101, SyncedLyrics: "[00:01.00]dupe"},
				{ID: 11, TrackName: "Song", ArtistName: "Artist", Duration: 140, SyncedLyrics: "[00:01.00]long cut"},
				{ID: 12, TrackName: "Song", ArtistName: "Artist", Instrumental: true},
			})
		default:
			http.NotFound(w, r)
		}
	}))
}

func TestChoicePickNoneAutoPersist(t *testing.T) {
	var auto atomic.Int32
	c, done := fakeLRCLIB(t, &auto)
	defer done()
	path := filepath.Join(t.TempDir(), "lyrics.json")
	if err := c.SetStore(path); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()

	if res := c.Lookup(ctx, "v", "Artist - Song", "Ch", 100); res.Source != SourceAuto || res.ID != 7 {
		t.Fatalf("auto: got %+v", res)
	}
	res, err := c.Set(ctx, "v", ModePick, 42, 100)
	if err != nil || res.Source != SourceManual || res.ID != 42 || len(res.Synced) != 1 || res.Artist != "Right" {
		t.Fatalf("pick: got %+v err=%v", res, err)
	}
	if res := c.Lookup(ctx, "v", "Artist - Song", "Ch", 100); res.ID != 42 {
		t.Fatalf("lookup after pick: got %+v", res)
	}

	// A fresh client (restart) reads the saved choice and skips auto-match.
	c2, done2 := fakeLRCLIB(t, &auto)
	defer done2()
	if err := c2.SetStore(path); err != nil {
		t.Fatal(err)
	}
	before := auto.Load()
	if res := c2.Lookup(ctx, "v", "Artist - Song", "Ch", 100); res.Source != SourceManual || res.ID != 42 {
		t.Fatalf("after restart: got %+v", res)
	}
	if auto.Load() != before {
		t.Fatal("manual choice still ran the automatic match")
	}

	if res, err := c2.Set(ctx, "v", ModeNone, 0, 100); err != nil || res.Found || res.Source != SourceNone {
		t.Fatalf("none: got %+v err=%v", res, err)
	}
	if res := c2.Lookup(ctx, "v", "Artist - Song", "Ch", 100); res.Found || res.Source != SourceNone {
		t.Fatalf("lookup after none: got %+v", res)
	}

	if _, err := c2.Set(ctx, "v", ModeAuto, 0, 100); err != nil {
		t.Fatal(err)
	}
	if res := c2.Lookup(ctx, "v", "Artist - Song", "Ch", 100); res.Source != SourceAuto || res.ID != 7 {
		t.Fatalf("back to auto: got %+v", res)
	}
	c3 := New()
	if err := c3.SetStore(path); err != nil || len(c3.choices) != 0 {
		t.Fatalf("auto must drop the saved choice: %v %v", c3.choices, err)
	}
}

func TestChoiceRejectsBadPick(t *testing.T) {
	var auto atomic.Int32
	c, done := fakeLRCLIB(t, &auto)
	defer done()
	ctx := context.Background()
	for _, id := range []int{0, -1, 43, 999} { // invalid, instrumental, missing
		if _, err := c.Set(ctx, "v", ModePick, id, 100); err == nil {
			t.Errorf("pick %d: want error", id)
		}
	}
	if _, err := c.Set(ctx, "v", "bogus", 0, 100); err == nil {
		t.Error("unknown mode accepted")
	}
	if len(c.choices) != 0 {
		t.Fatalf("failed picks were saved: %v", c.choices)
	}
}

func TestSearchRanksAndDefaultsQuery(t *testing.T) {
	var auto atomic.Int32
	c, done := fakeLRCLIB(t, &auto)
	defer done()
	q, got, err := c.Search(context.Background(), "", "Artist - Song (Official Video)", "Ch", 100)
	if err != nil {
		t.Fatal(err)
	}
	if q != "Artist Song" {
		t.Errorf("default query = %q", q)
	}
	ids := []int{}
	for _, cd := range got {
		ids = append(ids, cd.ID)
	}
	// 42 (match, synced, close) > 11 (match, long) > 9 (unmatched, kept last);
	// duplicate 42 and instrumental 12 dropped.
	if len(ids) != 3 || ids[0] != 42 || ids[1] != 11 || ids[2] != 9 {
		t.Fatalf("order = %v", ids)
	}
	if !got[0].Synced || got[0].Diff != 1 || got[1].Synced || got[1].Diff != 40 {
		t.Fatalf("sync flags/diff wrong: %+v", got[:2])
	}
}

// syncedLRCLIB auto-matches synced record 8 and serves synced record 42.
func syncedLRCLIB(t *testing.T) (*Client, func()) {
	return testClient(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/get":
			_ = json.NewEncoder(w).Encode(record{ID: 8, TrackName: "Song", ArtistName: "Artist", Duration: 100, SyncedLyrics: "[00:01.00]auto words"})
		case "/api/get/42":
			_ = json.NewEncoder(w).Encode(record{ID: 42, TrackName: "Song", ArtistName: "Right", Duration: 101, SyncedLyrics: "[00:01.00]right words"})
		default:
			http.NotFound(w, r)
		}
	}))
}

func TestOffsetAutoPersistAndReset(t *testing.T) {
	c, done := syncedLRCLIB(t)
	defer done()
	path := filepath.Join(t.TempDir(), "lyrics.json")
	if err := c.SetStore(path); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	look := func(c *Client) Result { return c.Lookup(ctx, "v", "Artist - Song", "Ch", 100) }

	if res := look(c); res.ID != 8 || res.Offset != 0 {
		t.Fatalf("auto: %+v", res)
	}
	got, err := c.SetOffset(ctx, "v", "Artist - Song", "Ch", 100, 8, 2.34)
	if err != nil || got != 2.3 {
		t.Fatalf("set offset: %v %v", got, err)
	}
	if res := look(c); res.Offset != 2.3 || res.Source != SourceAuto {
		t.Fatalf("offset not applied: %+v", res)
	}
	if got, _ := c.SetOffset(ctx, "v", "Artist - Song", "Ch", 100, 8, 500); got != MaxOffset {
		t.Fatalf("clamp: %v", got)
	}

	// Survives a restart.
	c2, done2 := syncedLRCLIB(t)
	defer done2()
	if err := c2.SetStore(path); err != nil {
		t.Fatal(err)
	}
	if res := look(c2); res.Offset != MaxOffset || res.ID != 8 {
		t.Fatalf("after restart: %+v", res)
	}

	// Offset 0 on the automatic match drops the entry.
	if _, err := c2.SetOffset(ctx, "v", "Artist - Song", "Ch", 100, 8, 0); err != nil {
		t.Fatal(err)
	}
	if len(c2.choices) != 0 {
		t.Fatalf("zero offset kept an entry: %v", c2.choices)
	}

	// Changing the lyrics resets the offset.
	if _, err := c2.SetOffset(ctx, "v", "Artist - Song", "Ch", 100, 8, -1.5); err != nil {
		t.Fatal(err)
	}
	if _, err := c2.Set(ctx, "v", ModePick, 42, 100); err != nil {
		t.Fatal(err)
	}
	if res := look(c2); res.ID != 42 || res.Offset != 0 {
		t.Fatalf("pick must reset offset: %+v", res)
	}
	if _, err := c2.SetOffset(ctx, "v", "Artist - Song", "Ch", 100, 42, 1); err != nil {
		t.Fatal(err)
	}
	if res := look(c2); res.Offset != 1 || res.Source != SourceManual {
		t.Fatalf("offset on pick: %+v", res)
	}
	if _, err := c2.Set(ctx, "v", ModeAuto, 0, 100); err != nil {
		t.Fatal(err)
	}
	if res := look(c2); res.ID != 8 || res.Offset != 0 {
		t.Fatalf("auto must reset offset: %+v", res)
	}
}

func TestOffsetRejects(t *testing.T) {
	ctx := context.Background()
	c, done := syncedLRCLIB(t)
	defer done()
	for _, tc := range []struct {
		id  int
		off float64
	}{{0, 1}, {42, 1}, {8, math.NaN()}, {8, math.Inf(1)}} { // bad id, other record, not finite
		if _, err := c.SetOffset(ctx, "v", "Artist - Song", "Ch", 100, tc.id, tc.off); err == nil {
			t.Errorf("id %d offset %v: want error", tc.id, tc.off)
		}
	}

	// Plain-only lyrics have no timing to shift.
	var auto atomic.Int32
	p, done2 := fakeLRCLIB(t, &auto)
	defer done2()
	if _, err := p.SetOffset(ctx, "v", "Artist - Song", "Ch", 100, 7, 1); err == nil {
		t.Error("offset on plain lyrics accepted")
	}
	if _, err := p.Set(ctx, "v", ModeNone, 0, 100); err != nil {
		t.Fatal(err)
	}
	if _, err := p.SetOffset(ctx, "v", "Artist - Song", "Ch", 100, 7, 1); err == nil {
		t.Error("offset on 'none' accepted")
	}
	if len(c.choices) != 0 {
		t.Fatalf("rejected offsets were saved: %v", c.choices)
	}
}
