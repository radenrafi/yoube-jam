package feed

import (
	"context"
	"errors"
	"fmt"
	"hash/fnv"
	"io"
	"log/slog"
	"net/url"
	"sync/atomic"
	"testing"

	"youbejam/internal/ytdlp"
)

// fake is a Source with canned mixes and channel lists.
type fake struct {
	mixes map[string][]ytdlp.Video
	chans map[string][]ytdlp.Video
	calls atomic.Int32
}

func (f *fake) Mix(_ context.Context, id string, n int) ([]ytdlp.Video, error) {
	f.calls.Add(1)
	v, ok := f.mixes[id]
	if !ok {
		return nil, errors.New("no mix")
	}
	return v, nil
}

func (f *fake) ChannelVideos(_ context.Context, id, _ string, _, _ int) ([]ytdlp.Video, bool, error) {
	f.calls.Add(1)
	v, ok := f.chans[id]
	if !ok {
		return nil, false, errors.New("this channel has no video list")
	}
	return v, false, nil
}

func vid(n int, title, ch string, dur float64) ytdlp.Video {
	id := fmt.Sprintf("vid%08d", n) // 11 chars
	return ytdlp.Video{VideoID: id, Title: title, Channel: ch, ChannelID: chanID(ch), Duration: dur}
}

// chanID is a valid, distinct channel ID per channel name.
func chanID(name string) string {
	h := fnv.New64a()
	h.Write([]byte(name))
	return fmt.Sprintf("UC%022d", h.Sum64()%1_000_000_000_000_000_000)
}

func idOf(n int) string { return fmt.Sprintf("vid%08d", n) }

func newSvc(f *fake) *Service {
	return New(f, slog.New(slog.NewTextHandler(io.Discard, nil)))
}

func ids(items []Item) []string {
	var out []string
	for _, it := range items {
		out = append(out, it.VideoID)
	}
	return out
}

func TestMixOrderAndWeights(t *testing.T) {
	// seed A is liked twice as much as B, so its mix leads
	f := &fake{mixes: map[string][]ytdlp.Video{
		idOf(1): {vid(10, "a1", "Alpha", 200), vid(11, "a2", "Beta", 200)},
		idOf(2): {vid(20, "b1", "Gamma", 200), vid(21, "b2", "Delta", 200)},
	}}
	res := newSvc(f).Build(context.Background(), Request{Seeds: []Seed{{idOf(1), 1}, {idOf(2), 0.5}}})
	got := ids(res.ForYou)
	if len(got) != 4 || got[0] != idOf(10) {
		t.Fatalf("got %v", got)
	}
	if res.ForYou[0].Why != (Why{"mix", idOf(1)}) {
		t.Fatalf("why = %+v", res.ForYou[0].Why)
	}
}

func TestSeedItselfAndExcludedNeverReturn(t *testing.T) {
	f := &fake{mixes: map[string][]ytdlp.Video{
		idOf(1): {vid(1, "seed", "Alpha", 200), vid(10, "played", "Beta", 200), vid(11, "fresh", "Gamma", 200)},
	}}
	res := newSvc(f).Build(context.Background(), Request{Seeds: []Seed{{idOf(1), 1}}, Exclude: []string{idOf(10)}})
	got := ids(res.ForYou)
	if len(got) != 1 || got[0] != idOf(11) {
		t.Fatalf("got %v, want only the fresh song", got)
	}
}

func TestSameSongOtherUploadIsDropped(t *testing.T) {
	// the device played the official video; the audio upload is the same song
	f := &fake{mixes: map[string][]ytdlp.Video{
		idOf(1): {
			vid(10, "Daft Punk - Get Lucky (Official Video)", "Daft Punk", 250),
			vid(11, "Daft Punk - Get Lucky (Official Audio) ft. Pharrell", "Daft Punk", 250),
			vid(12, "Daft Punk - Around the World", "Daft Punk", 250),
		},
	}}
	res := newSvc(f).Build(context.Background(), Request{Seeds: []Seed{{idOf(1), 1}}, Exclude: []string{idOf(10)}})
	got := ids(res.ForYou)
	if len(got) != 1 || got[0] != idOf(12) {
		t.Fatalf("got %v, want only Around the World", got)
	}
}

func TestDuplicateUploadsKeepOne(t *testing.T) {
	f := &fake{mixes: map[string][]ytdlp.Video{
		idOf(1): {vid(10, "Song (Official Video)", "A", 200), vid(11, "Song [Lyrics]", "B", 200)},
	}}
	res := newSvc(f).Build(context.Background(), Request{Seeds: []Seed{{idOf(1), 1}}})
	if len(res.ForYou) != 1 || res.ForYou[0].VideoID != idOf(10) {
		t.Fatalf("got %v", ids(res.ForYou))
	}
}

func TestNotASongIsFiltered(t *testing.T) {
	f := &fake{mixes: map[string][]ytdlp.Video{
		idOf(1): {
			vid(10, "short clip", "A", 30),
			vid(11, "10 hours of rain", "A", 200),
			vid(12, "a stream", "A", 0),
			vid(13, "too long set", "A", 4000),
			vid(14, "how to play it - tutorial", "A", 300),
			vid(15, "a real song", "A", 210),
		},
	}}
	res := newSvc(f).Build(context.Background(), Request{Seeds: []Seed{{idOf(1), 1}}})
	if got := ids(res.ForYou); len(got) != 1 || got[0] != idOf(15) {
		t.Fatalf("got %v", got)
	}
}

func TestSeveralSeedsAgreeingRankHigher(t *testing.T) {
	// song 30 sits low in two mixes, song 10 first in one: agreement wins
	f := &fake{mixes: map[string][]ytdlp.Video{
		idOf(1): {vid(10, "x", "A", 200), vid(11, "y", "B", 200), vid(12, "z", "C", 200), vid(30, "both", "D", 200)},
		idOf(2): {vid(20, "p", "E", 200), vid(21, "q", "F", 200), vid(30, "both", "D", 200)},
	}}
	res := newSvc(f).Build(context.Background(), Request{Seeds: []Seed{{idOf(1), 0.6}, {idOf(2), 0.6}}})
	pos := -1
	for i, id := range ids(res.ForYou) {
		if id == idOf(30) {
			pos = i
		}
	}
	if pos < 0 || pos > 2 {
		t.Fatalf("agreed song at %d in %v", pos, ids(res.ForYou))
	}
}

func TestOneChannelCannotFillTheTop(t *testing.T) {
	var list []ytdlp.Video
	for i := 0; i < 8; i++ {
		list = append(list, vid(10+i, fmt.Sprintf("alpha %d", i), "Alpha", 200))
	}
	list = append(list, vid(40, "other one", "Zed", 200), vid(41, "other two", "Yan", 200))
	f := &fake{mixes: map[string][]ytdlp.Video{idOf(1): list}}
	res := newSvc(f).Build(context.Background(), Request{Seeds: []Seed{{idOf(1), 1}}})
	top := map[string]bool{}
	for _, it := range res.ForYou[:5] {
		top[it.ChannelID] = true
	}
	if len(top) < 3 {
		t.Fatalf("top 5 came from %d channels: %v", len(top), ids(res.ForYou[:5]))
	}
}

func TestAvoidedChannelIsDropped(t *testing.T) {
	bad := vid(10, "bad", "Bad", 200)
	f := &fake{mixes: map[string][]ytdlp.Video{idOf(1): {bad, vid(11, "ok", "Good", 200)}}}
	res := newSvc(f).Build(context.Background(), Request{Seeds: []Seed{{idOf(1), 1}}, Avoid: []string{bad.ChannelID}})
	if got := ids(res.ForYou); len(got) != 1 || got[0] != idOf(11) {
		t.Fatalf("got %v", got)
	}
}

func TestChannelPoolAndAffinity(t *testing.T) {
	ch := chanID("Fav")
	f := &fake{
		mixes: map[string][]ytdlp.Video{idOf(1): {vid(10, "m1", "Other", 200), vid(11, "m2", "Fav", 200)}},
		chans: map[string][]ytdlp.Video{ch: {vid(50, "hit one", "Fav", 200), vid(51, "hit two", "Fav", 200)}},
	}
	res := newSvc(f).Build(context.Background(), Request{Seeds: []Seed{{idOf(1), 1}}, Channels: []Channel{{ch, 0.8}}})
	got := ids(res.ForYou)
	if len(got) != 4 {
		t.Fatalf("got %v", got)
	}
	// the mix song by the favourite channel outranks the one just above it in
	// the mix, and still reads as "because you played the seed"
	pos := map[string]int{}
	for i, it := range res.ForYou {
		pos[it.VideoID] = i
		if it.VideoID == idOf(11) && it.Why != (Why{"mix", idOf(1)}) {
			t.Fatalf("m2 why = %+v", it.Why)
		}
	}
	if pos[idOf(11)] > pos[idOf(10)] {
		t.Fatalf("order %v", got)
	}
	// a channel song is explained by its channel
	for _, it := range res.ForYou {
		if it.VideoID == idOf(50) && it.Why != (Why{"channel", ch}) {
			t.Fatalf("hit one why = %+v", it.Why)
		}
	}
}

func TestTopicChannelWithoutListIsNotAnError(t *testing.T) {
	ch := vid(50, "x", "Artist - Topic", 200).ChannelID
	f := &fake{mixes: map[string][]ytdlp.Video{idOf(1): {vid(10, "a", "A", 200)}}}
	res := newSvc(f).Build(context.Background(), Request{Seeds: []Seed{{idOf(1), 1}}, Channels: []Channel{{ch, 1}}})
	if len(res.ForYou) != 1 || res.Failed != 0 {
		t.Fatalf("items %v failed %d", ids(res.ForYou), res.Failed)
	}
}

func TestFailedSeedCountedAndOthersStillServe(t *testing.T) {
	f := &fake{mixes: map[string][]ytdlp.Video{idOf(2): {vid(20, "ok", "A", 200)}}}
	res := newSvc(f).Build(context.Background(), Request{Seeds: []Seed{{idOf(1), 1}, {idOf(2), 1}}})
	if len(res.ForYou) != 1 || res.Failed != 1 {
		t.Fatalf("items %v failed %d", ids(res.ForYou), res.Failed)
	}
}

func TestShelvesDoNotRepeatTheMainList(t *testing.T) {
	var a, b []ytdlp.Video
	for i := 0; i < 40; i++ {
		a = append(a, vid(100+i, fmt.Sprintf("a song %d", i), fmt.Sprintf("ChanA%d", i%9), 200))
		b = append(b, vid(200+i, fmt.Sprintf("b song %d", i), fmt.Sprintf("ChanB%d", i%9), 200))
	}
	f := &fake{mixes: map[string][]ytdlp.Video{idOf(1): a, idOf(2): b}}
	res := newSvc(f).Build(context.Background(), Request{Seeds: []Seed{{idOf(1), 1}, {idOf(2), 0.9}}})
	if len(res.Shelves) == 0 {
		t.Fatal("no shelves")
	}
	seen := map[string]bool{}
	for _, id := range ids(res.ForYou) {
		seen[id] = true
	}
	for _, sh := range res.Shelves {
		for _, id := range ids(sh.Items) {
			if seen[id] {
				t.Fatalf("%s is in the list and in shelf %s", id, sh.Ref)
			}
			seen[id] = true
		}
	}
}

func TestMixIsFetchedOnceAcrossRequests(t *testing.T) {
	f := &fake{mixes: map[string][]ytdlp.Video{idOf(1): {vid(10, "a", "A", 200)}}}
	svc := newSvc(f)
	req := Request{Seeds: []Seed{{idOf(1), 1}}}
	svc.Build(context.Background(), req)
	svc.Build(context.Background(), req)
	if n := f.calls.Load(); n != 1 {
		t.Fatalf("source called %d times", n)
	}
}

func TestCleanBoundsTheRequest(t *testing.T) {
	var r Request
	for i := 0; i < 40; i++ {
		r.Seeds = append(r.Seeds, Seed{idOf(i), float64(i%7) / 6})
	}
	r.Seeds = append(r.Seeds, Seed{"not an id", 1}, Seed{idOf(1), 1})
	for i := 0; i < 500; i++ {
		r.Exclude = append(r.Exclude, idOf(i))
	}
	got := clean(r)
	if len(got.Seeds) != MaxSeeds || len(got.Exclude) != MaxExclude {
		t.Fatalf("seeds %d exclude %d", len(got.Seeds), len(got.Exclude))
	}
	for i := 1; i < len(got.Seeds); i++ {
		if got.Seeds[i].Weight > got.Seeds[i-1].Weight {
			t.Fatal("seeds not strongest first")
		}
	}
	for _, s := range got.Seeds {
		if s.Weight <= 0 || s.Weight > 1 {
			t.Fatalf("weight %v", s.Weight)
		}
	}
}

func TestParseQuery(t *testing.T) {
	q, _ := url.ParseQuery("s=" + idOf(1) + ":0.8," + idOf(2) + ":x," + idOf(3) + "&c=UCxxxxxxxxxxxxxxxxxxxxxx:0.5&x=" + idOf(4) + ",,&a=UCyyyyyyyyyyyyyyyyyyyyyy")
	r := ParseQuery(q)
	if len(r.Seeds) != 2 || r.Seeds[0].Weight != 0.8 || r.Seeds[1].Weight != 1 {
		t.Fatalf("seeds %+v", r.Seeds)
	}
	if len(r.Channels) != 1 || len(r.Exclude) != 1 || len(r.Avoid) != 1 {
		t.Fatalf("%+v", r)
	}
	if got := ParseQuery(url.Values{}); len(got.Seeds) != 0 {
		t.Fatal("empty query gave seeds")
	}
}

func TestTitleKey(t *testing.T) {
	a := titleKey(ytdlp.Video{Title: "Daft Punk - Get Lucky (Official Audio) ft. Pharrell Williams, Nile Rodgers"})
	b := titleKey(ytdlp.Video{Title: "Daft Punk - Get Lucky [Lyrics]"})
	if a == "" || a != b {
		t.Fatalf("a=%q b=%q", a, b)
	}
	c := titleKey(ytdlp.Video{Title: "Song (Official Video)"})
	d := titleKey(ytdlp.Video{Title: "Song [HD]"})
	if c != d || c != "song" {
		t.Fatalf("c=%q d=%q", c, d)
	}
	if k := titleKey(ytdlp.Video{VideoID: "abcdefghijk", Title: "(Official Video)"}); k != "abcdefghijk" {
		t.Fatalf("empty title key %q", k)
	}
}
