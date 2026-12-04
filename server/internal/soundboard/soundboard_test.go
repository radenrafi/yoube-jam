package soundboard

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
)

func TestParse(t *testing.T) {
	b, err := os.ReadFile("testdata/index.html")
	if err != nil {
		t.Fatal(err)
	}
	got := parse(string(b))
	if len(got) != 3 {
		t.Fatalf("want 3 sounds (no-button and traversal blocks skipped), got %d: %+v", len(got), got)
	}
	for _, s := range got {
		if s.Title == "" || !ValidPath(s.Path) {
			t.Errorf("bad sound %+v", s)
		}
	}
	if got[0].Title != "FAHHHHHHHHHHHHHH" || got[0].Path != "/media/sounds/fahhhhhhhhhhhhhh.mp3" {
		t.Errorf("first = %+v", got[0])
	}
}

func TestValidPath(t *testing.T) {
	ok := []string{"/media/sounds/vine-boom.mp3", "/media/sounds/a_B.1-2.mp3"}
	bad := []string{"", "/media/sounds/../x.mp3", "/media/sounds/a/b.mp3", "/other/a.mp3",
		"http://evil/media/sounds/a.mp3", "/media/sounds/a.mp3?x=1", "/media/sounds/a.wav", "/media/sounds/a b.mp3"}
	for _, p := range ok {
		if !ValidPath(p) {
			t.Errorf("%q should be valid", p)
		}
	}
	for _, p := range bad {
		if ValidPath(p) {
			t.Errorf("%q should be invalid", p)
		}
	}
}

func TestListCachesAndSearches(t *testing.T) {
	page, _ := os.ReadFile("testdata/index.html")
	var hits atomic.Int32
	var lastQuery atomic.Value
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.URL.Path, "/media/") { // mp3 probes are not list fetches
			hits.Add(1)
			lastQuery.Store(r.URL.RequestURI())
		}
		_, _ = w.Write(page)
	}))
	defer srv.Close()
	c := New(t.TempDir())
	c.BaseURL = srv.URL

	if _, err := c.List(context.Background(), ""); err != nil {
		t.Fatal(err)
	}
	if _, err := c.List(context.Background(), ""); err != nil {
		t.Fatal(err)
	}
	if hits.Load() != 1 {
		t.Errorf("trending fetched %d times, want 1 (cached)", hits.Load())
	}
	if _, err := c.List(context.Background(), "  vine   boom "); err != nil {
		t.Fatal(err)
	}
	if got := lastQuery.Load(); got != "/en/search/?name=vine+boom" {
		t.Errorf("search url = %v", got)
	}
}

func TestFileDownloadsOnceAndRejectsBadPath(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		_, _ = w.Write([]byte("ID3fake"))
	}))
	defer srv.Close()
	dir := t.TempDir()
	c := New(dir)
	c.BaseURL = srv.URL

	f, err := c.File(context.Background(), "/media/sounds/x.mp3")
	if err != nil {
		t.Fatal(err)
	}
	if f != filepath.Join(dir, "x.mp3") {
		t.Errorf("file = %q", f)
	}
	if _, err := c.File(context.Background(), "/media/sounds/x.mp3"); err != nil {
		t.Fatal(err)
	}
	if hits.Load() != 1 {
		t.Errorf("downloaded %d times, want 1", hits.Load())
	}
	if _, err := c.File(context.Background(), "/media/sounds/../x.mp3"); err == nil {
		t.Error("traversal path accepted")
	}
}

func TestFileRejectsOversize(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(make([]byte, maxFileSize+10))
	}))
	defer srv.Close()
	c := New(t.TempDir())
	c.BaseURL = srv.URL
	if _, err := c.File(context.Background(), "/media/sounds/big.mp3"); err == nil {
		t.Error("oversize file accepted")
	}
}
