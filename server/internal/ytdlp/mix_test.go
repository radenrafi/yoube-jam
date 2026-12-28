package ytdlp

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMixUsesWatchURLDropsSeedAndUnavailableAndCaches(t *testing.T) {
	dir := t.TempDir()
	argsFile := filepath.Join(dir, "args")
	// the fake yt-dlp records its arguments and prints a mix: the seed first,
	// then a good song, a private one, a live one and another good one
	c, counter := fakeYtdlp(t, `echo "$@" > `+argsFile+`
cat <<'EOF'
{"entries":[
 {"id":"dQw4w9WgXcQ","title":"seed","duration":200},
 {"id":"aaaaaaaaaaa","title":"Good one","channel":"Chan","channel_id":"UCabcdefghijklmnopqrstuv","duration":210},
 {"id":"bbbbbbbbbbb","title":"[Private video]","duration":0},
 {"id":"ccccccccccc","title":"Live now","is_live":true},
 {"id":"ddddddddddd","title":"Good two","channel":"Chan2","duration":190},
 {"id":"not-an-id","title":"junk"}
]}
EOF`)
	got, err := c.Mix(context.Background(), "dQw4w9WgXcQ", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].VideoID != "aaaaaaaaaaa" || got[1].VideoID != "ddddddddddd" {
		t.Fatalf("got %+v", got)
	}
	if got[0].ChannelID != "UCabcdefghijklmnopqrstuv" || got[0].Thumb == "" {
		t.Errorf("fields: %+v", got[0])
	}
	args, _ := os.ReadFile(argsFile)
	if !strings.Contains(string(args), "https://www.youtube.com/watch?v=dQw4w9WgXcQ&list=RDdQw4w9WgXcQ") {
		t.Errorf("a mix opens from the watch URL with the list, got %q", args)
	}
	if _, err := c.Mix(context.Background(), "dQw4w9WgXcQ", 10); err != nil {
		t.Fatal(err)
	}
	if n := runs(t, counter); n != 1 {
		t.Errorf("yt-dlp ran %d times, want 1 (cache)", n)
	}
}

func TestMixRejectsInvalidIDWithoutRunning(t *testing.T) {
	c, counter := fakeYtdlp(t, "echo {}")
	for _, id := range []string{"", "short", "dQw4w9WgXcQ&list=x", "dQw4w9WgXcQ; rm -rf /", "dQw4w9WgXcQx"} {
		if _, err := c.Mix(context.Background(), id, 5); err == nil {
			t.Errorf("%q: want error", id)
		}
	}
	if n := runs(t, counter); n != 0 {
		t.Errorf("yt-dlp ran %d times for invalid ids", n)
	}
}

func TestMixCapsAtN(t *testing.T) {
	c, _ := fakeYtdlp(t, `echo '{"entries":[{"id":"aaaaaaaaaaa","title":"a","duration":100},{"id":"bbbbbbbbbbb","title":"b","duration":100},{"id":"ccccccccccc","title":"c","duration":100}]}'`)
	got, err := c.Mix(context.Background(), "dQw4w9WgXcQ", 2)
	if err != nil || len(got) != 2 {
		t.Fatalf("got %d %v", len(got), err)
	}
}
