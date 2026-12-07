package ytdlp

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const chanID = "UCSJ4gkVC6NrvII8umztf0Ow"

func TestParseChannelRef(t *testing.T) {
	cases := []struct {
		in, id, handle string
		ok             bool
	}{
		{chanID, chanID, "", true},
		{"https://www.youtube.com/channel/" + chanID, chanID, "", true},
		{"youtube.com/channel/" + chanID + "/videos", chanID, "", true},
		{"https://m.youtube.com/@LofiGirl", "", "@LofiGirl", true},
		{"https://www.youtube.com/@LofiGirl/videos?view=0", "", "@LofiGirl", true},
		{"https://www.youtube.com/@ab", "", "", false},                        // handle too short
		{"https://www.youtube.com/channel/UCshort", "", "", false},            // not an id
		{"https://www.youtube.com/watch?v=dQw4w9WgXcQ", "", "", false},        // a video
		{"https://evil.example/@LofiGirl", "", "", false},                     // not YouTube
		{"https://www.youtube.com/@Lofi Girl; rm -rf", "", "", false},         // junk in the handle
		{"https://www.youtube.com/playlist?list=PLxxxxxxxxxx", "", "", false}, // a playlist
		{"", "", "", false},
	}
	for _, c := range cases {
		id, handle, ok := ParseChannelRef(c.in)
		if id != c.id || handle != c.handle || ok != c.ok {
			t.Errorf("ParseChannelRef(%q) = %q %q %v, want %q %q %v", c.in, id, handle, ok, c.id, c.handle, c.ok)
		}
	}
}

func TestParseChannelHits(t *testing.T) {
	const js = `{"entries":[
		{"id":"dQw4w9WgXcQ","title":"a video"},
		{"id":"UCSJ4gkVC6NrvII8umztf0Ow","title":"Lofi Girl","uploader_id":"@LofiGirl","channel_follower_count":15800000,
		 "thumbnails":[{"url":"https://a/s88"},{"url":"//yt3.ggpht.com/s176"}]},
		{"id":"UCi5YpRRZmwegT235crEZ2YQ","channel":"Lofi Girl - Topic","uploader_id":null,"channel_follower_count":null},
		{"id":"PLUXly-LenAlKmPyHRyrosRF6ivqab-QvP","title":"a playlist"},
		{"id":"UC_3LN2xxmK9CMYFh3WrxRVQ","title":"third"}]}`
	got, err := parseChannelHits([]byte(js), 2)
	if err != nil || len(got) != 2 {
		t.Fatalf("got %v %v", got, err)
	}
	want := ChannelHit{ID: "UCSJ4gkVC6NrvII8umztf0Ow", Title: "Lofi Girl", Handle: "@LofiGirl", Thumb: "https://yt3.ggpht.com/s176", Subs: 15800000}
	if got[0] != want {
		t.Errorf("first: %+v", got[0])
	}
	// the Topic channel (no videos to list) and the playlist are skipped
	if got[1].Title != "third" || got[1].Handle != "" || got[1].Subs != 0 || got[1].Thumb != "" {
		t.Errorf("second: %+v", got[1])
	}
}

// Flat entries carry the channel id and (approximate) upload time; a live
// entry has a null timestamp and a junk channel id is dropped.
func TestVideoChannelAndUploaded(t *testing.T) {
	var es []rawEntry
	err := json.Unmarshal([]byte(`[
		{"id":"aaaaaaaaaaa","title":"A","channel":"Ch","channel_id":"`+chanID+`","timestamp":1670371200},
		{"id":"bbbbbbbbbbb","title":"B","uploader":"Up","channel_id":"nope","timestamp":null}]`), &es)
	if err != nil {
		t.Fatal(err)
	}
	a, b := es[0].video(), es[1].video()
	if a.ChannelID != chanID || a.Uploaded != 1670371200 {
		t.Errorf("a: %+v", a)
	}
	if b.ChannelID != "" || b.Uploaded != 0 || b.Channel != "Up" {
		t.Errorf("b: %+v", b)
	}
}

func TestChannelVideos(t *testing.T) {
	args := filepath.Join(t.TempDir(), "args")
	// entries of a channel list name no channel themselves; one is private
	c, counter := fakeYtdlp(t, `echo "$@" >> `+args+`
printf '{"channel":"Lofi Girl","entries":[{"id":"aaaaaaaaaaa","title":"A","timestamp":1607299200},{"id":"bbbbbbbbbbb","title":"[Private video]"},{"id":"ccccccccccc","title":"C"}]}'`)
	ctx := context.Background()

	vids, more, err := c.ChannelVideos(ctx, chanID, ChannelPopular, 0, 3)
	if err != nil || len(vids) != 2 || !more {
		t.Fatalf("popular: %v %v %v", vids, more, err)
	}
	if v := vids[0]; v.Channel != "Lofi Girl" || v.ChannelID != chanID || v.Uploaded != 1607299200 {
		t.Errorf("video: %+v", v)
	}
	if _, more, _ := c.ChannelVideos(ctx, chanID, ChannelLatest, 12, 12); more {
		t.Error("short page reported more")
	}
	// same order and page again: served from cache
	if _, _, err := c.ChannelVideos(ctx, chanID, ChannelPopular, 0, 3); err != nil {
		t.Fatal(err)
	}
	if n := runs(t, counter); n != 2 {
		t.Errorf("yt-dlp ran %d times, want 2 (cache per order and page)", n)
	}

	b, err := os.ReadFile(args)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(b)), "\n")
	if len(lines) != 2 {
		t.Fatalf("calls: %q", lines)
	}
	if !strings.Contains(lines[0], "--playlist-items 1-3") || !strings.HasSuffix(lines[0], "list=UULPSJ4gkVC6NrvII8umztf0Ow") {
		t.Errorf("popular args: %q", lines[0])
	}
	if !strings.Contains(lines[1], "--playlist-items 13-24") || !strings.HasSuffix(lines[1], "list=UULFSJ4gkVC6NrvII8umztf0Ow") {
		t.Errorf("latest args: %q", lines[1])
	}
	if !strings.Contains(lines[0], "youtubetab:approximate_date") {
		t.Errorf("no upload dates asked for: %q", lines[0])
	}
}

// A client's id never reaches yt-dlp unless it is a channel id.
func TestChannelInvalidID(t *testing.T) {
	c, counter := fakeYtdlp(t, `printf '{}'`)
	ctx := context.Background()
	for _, id := range []string{"", "UCshort", "PLUXly-LenAlKmPyHRyrosRF6ivqab-QvP", "UCSJ4gkVC6NrvII8umztf0O/../x"} {
		if _, _, err := c.ChannelVideos(ctx, id, ChannelPopular, 0, 12); err == nil {
			t.Errorf("ChannelVideos(%q): want error", id)
		}
		if _, err := c.ChannelInfo(ctx, id); err == nil {
			t.Errorf("ChannelInfo(%q): want error", id)
		}
	}
	if _, err := c.ResolveHandle(ctx, "@a b"); err == nil {
		t.Error("ResolveHandle: want error")
	}
	if n := runs(t, counter); n != 0 {
		t.Errorf("yt-dlp ran %d times for invalid input", n)
	}
}

func TestChannelInfo(t *testing.T) {
	c, counter := fakeYtdlp(t, `printf '{"channel":"Lofi Girl","uploader_id":"@LofiGirl","channel_follower_count":15800000,"thumbnails":[{"url":"https://yt3/banner=w1060-fcrop","width":1060,"height":175},{"url":"https://yt3/banner=s0"},{"url":"https://yt3/avatar=s900-c-k","width":900,"height":900}]}'`)
	ctx := context.Background()
	h, err := c.ChannelInfo(ctx, chanID)
	want := ChannelHit{ID: chanID, Title: "Lofi Girl", Handle: "@LofiGirl", Thumb: "https://yt3/avatar=s176-c-k", Subs: 15800000}
	if err != nil || h != want {
		t.Fatalf("got %+v %v", h, err)
	}
	if _, err := c.ChannelInfo(ctx, chanID); err != nil || runs(t, counter) != 1 {
		t.Errorf("second call not cached: %v", err)
	}
}

func TestResolveHandle(t *testing.T) {
	args := filepath.Join(t.TempDir(), "args")
	c, _ := fakeYtdlp(t, `echo "$@" >> `+args+`
printf '{"channel_id":"`+chanID+`"}'`)
	id, err := c.ResolveHandle(context.Background(), "@LofiGirl")
	if err != nil || id != chanID {
		t.Fatalf("got %q %v", id, err)
	}
	b, _ := os.ReadFile(args)
	if !strings.HasSuffix(strings.TrimSpace(string(b)), "https://www.youtube.com/@LofiGirl") {
		t.Errorf("args: %q", b)
	}
}
