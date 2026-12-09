package ytdlp

import (
	"context"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestParseVideoID(t *testing.T) {
	ok := map[string]string{
		"dQw4w9WgXcQ": "dQw4w9WgXcQ",
		"https://www.youtube.com/watch?v=dQw4w9WgXcQ":   "dQw4w9WgXcQ",
		"https://youtube.com/watch?v=dQw4w9WgXcQ&t=42":  "dQw4w9WgXcQ",
		"youtu.be/dQw4w9WgXcQ":                          "dQw4w9WgXcQ",
		"https://youtu.be/dQw4w9WgXcQ?si=abc":           "dQw4w9WgXcQ",
		"https://m.youtube.com/watch?v=dQw4w9WgXcQ":     "dQw4w9WgXcQ",
		"https://music.youtube.com/watch?v=dQw4w9WgXcQ": "dQw4w9WgXcQ",
		"https://www.youtube.com/shorts/dQw4w9WgXcQ":    "dQw4w9WgXcQ",
		"https://www.youtube.com/live/dQw4w9WgXcQ":      "dQw4w9WgXcQ",
		"  https://www.youtube.com/embed/dQw4w9WgXcQ ":  "dQw4w9WgXcQ",
	}
	for in, want := range ok {
		if got, ok := ParseVideoID(in); !ok || got != want {
			t.Errorf("%q: got %q %v", in, got, ok)
		}
	}
	for _, in := range []string{"", "hello world", "https://example.com/watch?v=dQw4w9WgXcQ", "https://youtube.com/watch?v=short"} {
		if got, ok := ParseVideoID(in); ok {
			t.Errorf("%q: unexpected %q", in, got)
		}
	}
}

func TestParsePlaylistID(t *testing.T) {
	const pl = "PLFgquLnL59alCl_2TQvOiD5Vgm1hCaGSI"
	ok := []string{
		"https://www.youtube.com/playlist?list=" + pl,
		"youtube.com/playlist?list=" + pl,
		"https://www.youtube.com/watch?v=dQw4w9WgXcQ&list=" + pl + "&index=3",
		"https://music.youtube.com/playlist?list=" + pl,
		"https://youtu.be/dQw4w9WgXcQ?list=" + pl,
		"https://m.youtube.com/playlist?list=" + pl,
	}
	for _, in := range ok {
		if got, ok := ParsePlaylistID(in); !ok || got != pl {
			t.Errorf("%q: got %q %v", in, got, ok)
		}
	}
	for _, in := range []string{"", "dQw4w9WgXcQ", "https://www.youtube.com/watch?v=dQw4w9WgXcQ",
		"https://example.com/playlist?list=" + pl, "https://youtube.com/playlist?list=x"} {
		if got, ok := ParsePlaylistID(in); ok {
			t.Errorf("%q: unexpected %q", in, got)
		}
	}
	// the single video is still reachable from a watch+list link
	if got, ok := ParseVideoID("https://www.youtube.com/watch?v=dQw4w9WgXcQ&list=" + pl); !ok || got != "dQw4w9WgXcQ" {
		t.Errorf("watch+list video: got %q %v", got, ok)
	}
}

func TestParsePlaylistHits(t *testing.T) {
	const js = `{"entries":[
		{"id":"dQw4w9WgXcQ","title":"a video"},
		{"id":"PLUXly-LenAlKmPyHRyrosRF6ivqab-QvP","title":"Lo-fi Cafe","channel":"KATCH","thumbnails":[{"url":"a"},{"url":"b"}]},
		{"id":"UCabcdefghijklmnopqrstuv","title":"","uploader":"x"},
		{"id":"RDCLAK5uy_kb7EBi6y3GrtJri4_ZH56Ms786DFEimbM","title":"Lofi Loft","uploader":"YT Music"},
		{"id":"PLvQF1BNiNSQW6eBxY4PX0NdwQnEUqMDHO","title":"third"}]}`
	got, err := parsePlaylistHits([]byte(js), 2)
	if err != nil || len(got) != 2 {
		t.Fatalf("got %v %v", got, err)
	}
	if got[0].Channel != "KATCH" || got[0].Thumb != "b" || got[1].Channel != "YT Music" || got[1].Thumb != "" {
		t.Errorf("fields: %+v", got)
	}
}

func fakeYtdlp(t *testing.T, body string) (*Client, string) {
	t.Helper()
	dir := t.TempDir()
	counter := filepath.Join(dir, "count")
	script := filepath.Join(dir, "yt-dlp")
	src := "#!/bin/sh\necho x >> " + counter + "\n" + body + "\n"
	if err := os.WriteFile(script, []byte(src), 0o755); err != nil {
		t.Fatal(err)
	}
	return New(script, ""), counter
}

func runs(t *testing.T, counter string) int {
	t.Helper()
	b, err := os.ReadFile(counter)
	if os.IsNotExist(err) {
		return 0
	}
	if err != nil {
		t.Fatal(err)
	}
	return strings.Count(string(b), "x")
}

func TestVideoURL(t *testing.T) {
	c, counter := fakeYtdlp(t, "printf 'WARNING: x\\n\\nhttps://v.example/video.mp4\\nhttps://a.example/audio\\n'")
	for i := 0; i < 2; i++ {
		got, err := c.VideoURL(context.Background(), "dQw4w9WgXcQ")
		if err != nil || got != "https://v.example/video.mp4" {
			t.Fatalf("got %q %v", got, err)
		}
	}
	if n := runs(t, counter); n != 1 {
		t.Errorf("yt-dlp ran %d times, want 1 (cache)", n)
	}
}

func TestVideoURLInvalidID(t *testing.T) {
	c, counter := fakeYtdlp(t, "echo https://x")
	for _, id := range []string{"", "short", "dQw4w9WgXcQ; rm -rf", "dQw4w9WgXcQx"} {
		if _, err := c.VideoURL(context.Background(), id); err == nil {
			t.Errorf("%q: want error", id)
		}
	}
	if n := runs(t, counter); n != 0 {
		t.Errorf("yt-dlp ran %d times for invalid ids", n)
	}
}

func TestVideoURLFailure(t *testing.T) {
	c, counter := fakeYtdlp(t, "echo 'ERROR: Video unavailable' >&2; exit 1")
	_, err := c.VideoURL(context.Background(), "dQw4w9WgXcQ")
	if err == nil || !strings.Contains(err.Error(), "Video unavailable") {
		t.Fatalf("got %v", err)
	}
	if _, err := c.VideoURL(context.Background(), "dQw4w9WgXcQ"); err == nil {
		t.Fatal("want error again")
	}
	if n := runs(t, counter); n != 2 {
		t.Errorf("yt-dlp ran %d times, want 2 (errors not cached)", n)
	}
}

func TestVideoURLNoHTTPLine(t *testing.T) {
	c, _ := fakeYtdlp(t, "echo nothing")
	if _, err := c.VideoURL(context.Background(), "dQw4w9WgXcQ"); err == nil {
		t.Fatal("want error")
	}
}

func TestSearchPages(t *testing.T) {
	args := filepath.Join(t.TempDir(), "args")
	// 3 entries: two videos and a channel (dropped, but counted for "more")
	c, counter := fakeYtdlp(t, `echo "$@" >> `+args+`
printf '{"entries":[{"id":"aaaaaaaaaaa","title":"A"},{"id":"UCchannelxxxxxxxxxxxxxx","title":"Ch"},{"id":"bbbbbbbbbbb","title":"B"}]}'`)
	ctx := context.Background()

	vids, more, err := c.Search(ctx, "dewa 19", 0, 3)
	if err != nil || len(vids) != 2 || !more {
		t.Fatalf("page 1: %v %v %v", vids, more, err)
	}
	if _, more, _ := c.Search(ctx, "dewa 19", 3, 4); more {
		t.Error("short page reported more")
	}
	// same query and offset again: served from cache
	if _, _, err := c.Search(ctx, "Dewa 19", 0, 3); err != nil {
		t.Fatal(err)
	}
	if n := runs(t, counter); n != 2 {
		t.Errorf("yt-dlp ran %d times, want 2 (cache per offset)", n)
	}

	b, err := os.ReadFile(args)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(b)), "\n")
	if len(lines) != 2 {
		t.Fatalf("calls: %q", lines)
	}
	if strings.Contains(lines[0], "--playlist-items") || !strings.HasSuffix(lines[0], "ytsearch3:dewa 19") {
		t.Errorf("first page args: %q", lines[0])
	}
	if !strings.Contains(lines[1], "--playlist-items 4-7") || !strings.HasSuffix(lines[1], "ytsearch7:dewa 19") {
		t.Errorf("second page args: %q", lines[1])
	}
}

// TestAudioStreamCloseWhileReading closes a stream while another goroutine is
// blocked reading it, which is what bpm does when it has heard enough (ffmpeg
// copies the stream into its stdin). The kill ends the read with EOF, so Read
// and Close both reap the process at about the same time; exec.Cmd.Wait run
// twice at once blocks one caller forever, which used to freeze a bpm worker
// for good.
func TestAudioStreamCloseWhileReading(t *testing.T) {
	sleep, err := exec.LookPath("sleep")
	if err != nil {
		t.Skip("sleep not installed")
	}
	for i := range 200 {
		ctx, cancel := context.WithCancel(context.Background())
		s, err := startStream(exec.CommandContext(ctx, sleep, "10"))
		if err != nil {
			cancel()
			t.Fatal(err)
		}
		read := make(chan struct{})
		go func() {
			defer close(read)
			_, _ = io.Copy(io.Discard, s)
		}()
		time.Sleep(time.Millisecond) // let the reader block on the pipe
		closed := make(chan struct{})
		go func() {
			defer close(closed)
			_ = s.Close()
		}()
		for _, c := range []chan struct{}{read, closed} {
			select {
			case <-c:
			case <-time.After(5 * time.Second):
				cancel()
				t.Fatalf("round %d: Read or Close never returned", i)
			}
		}
		cancel()
	}
}
