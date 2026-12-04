package lyrics

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"sync"
	"sync/atomic"
	"testing"
)

func TestCleanTitle(t *testing.T) {
	cases := []struct{ title, channel, artist, track string }{
		{"Rick Astley - Never Gonna Give You Up (Official Video)", "Rick Astley", "Rick Astley", "Never Gonna Give You Up"},
		{"Coldplay - Yellow (Official Lyric Video) [HD]", "Coldplay VEVO", "Coldplay", "Yellow"},
		{"Yellow", "Coldplay - Topic", "Coldplay", "Yellow"},
		{"Artist - Song ft. Someone Else", "Label", "Artist", "Song"},
		{"Artist feat. Guest - Song", "Label", "Artist", "Song"},
		{"Song (Remix)", "Some Channel", "Some Channel", "Song (Remix)"},
		{"Artist | Song [Official Audio]", "Artist", "Artist", "Song"},
	}
	for _, c := range cases {
		a, tr := CleanTitle(c.title, c.channel)
		if a != c.artist || tr != c.track {
			t.Errorf("CleanTitle(%q,%q) = (%q,%q), want (%q,%q)", c.title, c.channel, a, tr, c.artist, c.track)
		}
	}
}

func TestParseLRC(t *testing.T) {
	in := "[ar:Someone]\n[00:12.50] second\n[00:01.5]first\n[00:30.00][01:00.123]chorus\n[00:40.00]\nnot a line\n[00:50.00]<00:50.00>word <00:50.50>level\n"
	got := ParseLRC(in)
	want := []Line{
		{1.5, "first"},
		{12.5, "second"},
		{30, "chorus"},
		{50, "word level"},
		{60.123, "chorus"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ParseLRC = %v, want %v", got, want)
	}
}

func TestBuildSyncTrust(t *testing.T) {
	rec := record{Duration: 200, PlainLyrics: "plain text", SyncedLyrics: "[00:01.00]hello"}
	if r := build(rec, 202); len(r.Synced) != 1 || r.Plain != "" {
		t.Errorf("within tolerance: want synced only, got %+v", r)
	}
	if r := build(rec, 230); len(r.Synced) != 0 || r.Plain != "plain text" || !r.Found {
		t.Errorf("outside tolerance: want plain only, got %+v", r)
	}
	if r := build(rec, 0); len(r.Synced) != 0 || r.Plain != "plain text" {
		t.Errorf("unknown duration: want plain only, got %+v", r)
	}
	only := record{Duration: 200, SyncedLyrics: "[00:01.00]hello\n[00:02.00]world"}
	if r := build(only, 260); r.Plain != "hello\nworld" || len(r.Synced) != 0 {
		t.Errorf("untrusted synced-only: want derived plain, got %+v", r)
	}
}

func TestPick(t *testing.T) {
	cands := []pair{{"Coldplay", "Yellow"}}
	recs := []record{
		{TrackName: "Other Song", ArtistName: "Coldplay", Duration: 200, PlainLyrics: "x"},
		{TrackName: "Yellow", ArtistName: "Coldplay", Duration: 250, PlainLyrics: "far"},
		{TrackName: "Yellow", ArtistName: "Coldplay", Duration: 269, PlainLyrics: "near"},
		{TrackName: "Yellow", ArtistName: "Coldplay", Duration: 269, Instrumental: true},
	}
	got, ok := pick(recs, cands, "Coldplay Yellow", 270)
	if !ok || got.PlainLyrics != "near" {
		t.Fatalf("pick = %+v ok=%v, want the 269s match", got, ok)
	}
	if _, ok := pick(recs, []pair{{"Coldplay", "Nonexistent"}}, "Coldplay Yellow", 270); ok {
		t.Fatal("pick matched an unrelated track")
	}
	// Same title by another artist and a different length must not win.
	other := []record{{TrackName: "Yellow", ArtistName: "Someone Else", Duration: 180, PlainLyrics: "wrong"}}
	if _, ok := pick(other, cands, "Coldplay Yellow", 270); ok {
		t.Fatal("pick accepted same title by a different artist")
	}
	// Artist unknown to the guess but duration near-exact and title exact: ok.
	if _, ok := pick([]record{{TrackName: "Yellow", ArtistName: "Someone Else", Duration: 271, PlainLyrics: "ok"}}, cands, "Coldplay Yellow", 270); !ok {
		t.Fatal("pick rejected an exact title with matching duration")
	}
}

func TestCandidates(t *testing.T) {
	has := func(cs []pair, a, tr string) bool {
		for _, c := range cs {
			if fold(c.artist) == fold(a) && fold(c.track) == fold(tr) {
				return true
			}
		}
		return false
	}
	cases := []struct {
		title, channel, artist, track string
	}{
		{"Yellow - Coldplay", "Coldplay", "Coldplay", "Yellow"},        // swapped
		{"【MV】Artist - Song 【Official】", "Ch", "Artist", "Song"},       // CJK brackets
		{"Artist ｜ Song | Lyrics", "Artist", "Artist", "Song"},         // full-width bar
		{"Artist, Other & More - Song (Live)", "Ch", "Artist", "Song"}, // multi artist
		{"Artist - Romaji Title / 原題", "Ch", "Artist", "原題"},           // slash split
		{"Artist - Song (From the Movie Foo)", "Ch", "Artist", "Song"}, // trailing bracket
		{"Artist - Song - Remastered 2011", "Ch", "Artist", "Song"},
		{"TUNJUKKAN CINTAMU - NOSSTRESS - OFFICIAL LIVE VIDEO", "NOSSTRESS", "TUNJUKKAN CINTAMU", "NOSSTRESS"}, // noise tail segment    // plain remaster
	}
	for _, c := range cases {
		if got := candidates(c.title, c.channel); !has(got, c.artist, c.track) {
			t.Errorf("candidates(%q,%q) = %v, missing (%q,%q)", c.title, c.channel, got, c.artist, c.track)
		}
	}
}

func TestTrackSim(t *testing.T) {
	cases := []struct {
		a, b string
		want int
	}{
		{"Beyoncé", "Beyonce", 3},
		{"Ａｂｃ", "abc", 3},
		{"Never Gonna Give You Up", "Never Gonna Give You Up - Remastered", 2},
		{"Give You Up Never Gonna", "Never Gonna Give You Up", 1},
		{"Yellow", "Red", 0},
	}
	for _, c := range cases {
		if got := trackSim(c.a, c.b); got != c.want {
			t.Errorf("trackSim(%q,%q) = %d, want %d", c.a, c.b, got, c.want)
		}
	}
}

func TestLookupSwappedTitleViaSearch(t *testing.T) {
	c, done := testClient(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/api/get":
			http.NotFound(w, r)
		case r.URL.Query().Get("artist_name") == "Coldplay" && r.URL.Query().Get("track_name") == "Yellow":
			_ = json.NewEncoder(w).Encode([]record{{TrackName: "Yellow", ArtistName: "Coldplay", Duration: 269, PlainLyrics: "look at the stars"}})
		default:
			_, _ = w.Write([]byte("[]"))
		}
	}))
	defer done()
	res := c.Lookup(context.Background(), "swap", "Yellow - Coldplay (Official Video)", "Random Uploader", 269)
	if !res.Found || res.Plain != "look at the stars" {
		t.Fatalf("got %+v", res)
	}
}

// Only the very last query shape ("keywords only") finds the record: every
// earlier composition must fail without ending the lookup.
func TestLookupLooserQueries(t *testing.T) {
	var qs []string
	c, done := testClient(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/get" {
			http.NotFound(w, r)
			return
		}
		qs = append(qs, r.URL.RawQuery)
		if r.URL.Query().Get("q") == "tunjukkan cintamu nosstress" {
			_ = json.NewEncoder(w).Encode([]record{{TrackName: "Tunjukkan Cintamu", ArtistName: "Nosstress", Duration: 200, PlainLyrics: "ok"}})
			return
		}
		_, _ = w.Write([]byte("[]"))
	}))
	defer done()
	res := c.Lookup(context.Background(), "loose", "Tunjukkan Cintamu • Nosstress", "Ch", 200)
	if !res.Found || res.Plain != "ok" {
		t.Fatalf("got %+v after queries %v", res, qs)
	}
	if len(qs) < 3 {
		t.Fatalf("expected several different queries, got %v", qs)
	}
}

func testClient(h http.Handler) (*Client, func()) {
	srv := httptest.NewServer(h)
	c := New()
	c.BaseURL = srv.URL
	return c, srv.Close
}

func TestLookupGetThenCache(t *testing.T) {
	var hits atomic.Int32
	c, done := testClient(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		if r.URL.Path != "/api/get" || r.Header.Get("User-Agent") != "yoube-jam" {
			t.Errorf("unexpected request %s ua=%q", r.URL, r.Header.Get("User-Agent"))
		}
		_ = json.NewEncoder(w).Encode(record{TrackName: "Song", Duration: 100, SyncedLyrics: "[00:01.00]hi"})
	}))
	defer done()

	res := c.Lookup(context.Background(), "vid", "Artist - Song", "Ch", 100)
	if !res.Found || len(res.Synced) != 1 {
		t.Fatalf("got %+v", res)
	}
	c.Lookup(context.Background(), "vid", "Artist - Song", "Ch", 100)
	if hits.Load() != 1 {
		t.Fatalf("upstream hits = %d, want 1 (cached)", hits.Load())
	}
}

func TestLookupSearchFallbackAndMiss(t *testing.T) {
	c, done := testClient(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/get":
			http.NotFound(w, r)
		case "/api/search":
			_ = json.NewEncoder(w).Encode([]record{{TrackName: "Song", Duration: 100, PlainLyrics: "la la"}})
		}
	}))
	defer done()
	res := c.Lookup(context.Background(), "a", "Artist - Song", "Ch", 100)
	if !res.Found || res.Plain != "la la" {
		t.Fatalf("got %+v", res)
	}

	c2, done2 := testClient(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/search" {
			_, _ = w.Write([]byte("[]"))
			return
		}
		http.NotFound(w, r)
	}))
	defer done2()
	if res := c2.Lookup(context.Background(), "b", "Artist - Song", "Ch", 100); res.Found {
		t.Fatalf("expected miss, got %+v", res)
	}
}

func TestLookupDedupesConcurrent(t *testing.T) {
	var hits atomic.Int32
	release := make(chan struct{})
	c, done := testClient(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		<-release
		_ = json.NewEncoder(w).Encode(record{TrackName: "Song", Duration: 100, PlainLyrics: "x"})
	}))
	defer done()

	var wg sync.WaitGroup
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			c.Lookup(context.Background(), "same", "Artist - Song", "Ch", 100)
		}()
	}
	// Let every goroutine join the in-flight call before the upstream answers.
	for hits.Load() == 0 {
	}
	close(release)
	wg.Wait()
	if hits.Load() != 1 {
		t.Fatalf("upstream hits = %d, want 1", hits.Load())
	}
}
