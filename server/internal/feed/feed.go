// Package feed builds the "For you" songs of one device from what that device
// listened to. The server keeps nothing about anybody: the browser sends a few
// weighted seeds (songs and channels it likes) and the IDs it must not see
// again, and gets back ranked songs. Candidates come from YouTube's own mixes
// (what listeners of a seed play next) and from the popular videos of the
// channels the device plays, so there is no model to train on the host: the
// learning is the browser's taste profile, the ranking is here.
package feed

import (
	"context"
	"log/slog"
	"math"
	"regexp"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode"

	"youbejam/internal/ytdlp"
)

// Limits on a request. A device sends a handful of seeds, never its history.
const (
	MaxSeeds    = 10
	MaxChannels = 6
	MaxExclude  = 200
	MaxAvoid    = 20

	mixSeeds     = 6  // seeds whose mix is fetched
	mixLen       = 40 // songs read from each mix
	poolChannels = 3  // channels whose popular videos are fetched
	poolLen      = 15
	forYouLen    = 30
	shelfLen     = 12
	maxShelves   = 4

	// A song, not a set or a stream: shorter than this is a clip, longer a mix.
	minSeconds = 60
	maxSeconds = 16 * 60

	poolTTL = 30 * time.Minute
)

// Source is where candidates come from; *ytdlp.Client is the real one.
type Source interface {
	Mix(ctx context.Context, videoID string, n int) ([]ytdlp.Video, error)
	ChannelVideos(ctx context.Context, id, order string, offset, n int) ([]ytdlp.Video, bool, error)
}

// Seed is a song the device likes; Weight is 0..1 relative to its other seeds.
type Seed struct {
	VideoID string
	Weight  float64
}

// Channel is a channel the device plays; Weight is 0..1 like Seed's.
type Channel struct {
	ID     string
	Weight float64
}

// Request is everything the server learns about a device, for one call.
type Request struct {
	Seeds    []Seed
	Channels []Channel
	Exclude  []string // video IDs already played, queued or dismissed
	Avoid    []string // channel IDs the device does not want songs from
}

// Why says what put a song in the feed; the client words it, it owns the titles.
type Why struct {
	Kind string `json:"kind"`          // "mix": similar to the seed in Ref; "channel": a channel the device plays
	Ref  string `json:"ref,omitempty"` // seed video ID or channel ID
}

// Item is a suggested song.
type Item struct {
	ytdlp.Video
	Why Why `json:"why"`
}

// Shelf is a row of songs from one source: the mix of one seed, or one channel.
type Shelf struct {
	Kind  string `json:"kind"` // "seed" or "channel"
	Ref   string `json:"ref"`  // seed video ID or channel ID
	Items []Item `json:"items"`
}

// Result is the whole feed.
type Result struct {
	ForYou  []Item  `json:"forYou"`
	Shelves []Shelf `json:"shelves"`
	// Failed counts the sources that errored, so the client can tell "nothing
	// found" from "YouTube did not answer".
	Failed int `json:"failed"`
}

// Service ranks candidates. It is safe for concurrent use.
type Service struct {
	src Source
	log *slog.Logger
	sem chan struct{} // yt-dlp runs at once, across all requests

	mu     sync.Mutex
	pools  map[string]pool
	flight map[string]*call
}

type pool struct {
	at   time.Time
	vids []ytdlp.Video
}

type call struct {
	done chan struct{}
	vids []ytdlp.Video
	err  error
}

// New returns a Service reading from src.
func New(src Source, log *slog.Logger) *Service {
	return &Service{src: src, log: log, sem: make(chan struct{}, 4), pools: map[string]pool{}, flight: map[string]*call{}}
}

// fetch returns the cached pool for key or loads it, once per key at a time.
func (s *Service) fetch(ctx context.Context, key string, load func(context.Context) ([]ytdlp.Video, error)) ([]ytdlp.Video, error) {
	s.mu.Lock()
	if p, ok := s.pools[key]; ok && time.Since(p.at) < poolTTL {
		s.mu.Unlock()
		return p.vids, nil
	}
	if c, ok := s.flight[key]; ok {
		s.mu.Unlock()
		select {
		case <-c.done:
			return c.vids, c.err
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	c := &call{done: make(chan struct{})}
	s.flight[key] = c
	s.mu.Unlock()

	// The load must outlive the caller that started it: others wait on it.
	lctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 50*time.Second)
	defer cancel()
	select {
	case s.sem <- struct{}{}:
		c.vids, c.err = load(lctx)
		<-s.sem
	case <-lctx.Done():
		c.err = lctx.Err()
	}

	s.mu.Lock()
	delete(s.flight, key)
	if c.err == nil {
		for k, p := range s.pools {
			if time.Since(p.at) >= poolTTL {
				delete(s.pools, k)
			}
		}
		s.pools[key] = pool{at: time.Now(), vids: c.vids}
	}
	s.mu.Unlock()
	close(c.done)
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}
	return c.vids, c.err
}

// cand is a song being considered.
type cand struct {
	v     ytdlp.Video
	score float64
	// top is the biggest single contribution, so the song is explained by what
	// pulled it in hardest.
	top  float64
	why  Why
	from map[string]float64 // seed ID -> contribution, for the seed shelves
}

func (c *cand) add(w float64, why Why) {
	c.score += w
	if w > c.top {
		c.top, c.why = w, why
	}
	if why.Kind == "mix" {
		if c.from == nil {
			c.from = map[string]float64{}
		}
		c.from[why.Ref] += w
	}
}

// Build ranks songs for req. It returns what it found even when some sources
// failed; Result.Failed says how many did.
func (s *Service) Build(ctx context.Context, req Request) Result {
	req = clean(req)

	type mixRes struct {
		seed Seed
		vids []ytdlp.Video
		err  error
	}
	type poolRes struct {
		ch   Channel
		vids []ytdlp.Video
		err  error
	}
	seeds := req.Seeds[:min(len(req.Seeds), mixSeeds)]
	chans := req.Channels[:min(len(req.Channels), poolChannels)]
	mixes := make([]mixRes, len(seeds))
	pools := make([]poolRes, len(chans))

	var wg sync.WaitGroup
	for i, sd := range seeds {
		wg.Add(1)
		go func() {
			defer wg.Done()
			v, err := s.fetch(ctx, "mix:"+sd.VideoID, func(c context.Context) ([]ytdlp.Video, error) {
				return s.src.Mix(c, sd.VideoID, mixLen)
			})
			mixes[i] = mixRes{sd, v, err}
		}()
	}
	for i, ch := range chans {
		wg.Add(1)
		go func() {
			defer wg.Done()
			v, err := s.fetch(ctx, "chan:"+ch.ID, func(c context.Context) ([]ytdlp.Video, error) {
				v, _, err := s.src.ChannelVideos(c, ch.ID, ytdlp.ChannelPopular, 0, poolLen)
				return v, err
			})
			pools[i] = poolRes{ch, v, err}
		}()
	}
	wg.Wait()

	var res Result
	exclude := toSet(req.Exclude)
	avoid := toSet(req.Avoid)
	for _, sd := range seeds {
		exclude[sd.VideoID] = struct{}{} // the song the mix is made from
	}

	// Titles of excluded songs, so the same song uploaded again (audio vs
	// official video) is not suggested either.
	seenKeys := map[string]struct{}{}
	byID := map[string]*cand{}
	var order []*cand
	pick := func(v ytdlp.Video) *cand {
		if !ytdlp.ValidVideoID(v.VideoID) {
			return nil
		}
		if _, ex := exclude[v.VideoID]; ex {
			seenKeys[titleKey(v)] = struct{}{}
			return nil
		}
		if _, no := avoid[v.ChannelID]; no && v.ChannelID != "" {
			return nil
		}
		if !song(v) {
			return nil
		}
		if c, ok := byID[v.VideoID]; ok {
			return c
		}
		c := &cand{v: v}
		byID[v.VideoID] = c
		order = append(order, c)
		return c
	}

	affinity := map[string]float64{}
	for _, ch := range req.Channels {
		affinity[ch.ID] = ch.Weight
	}
	for _, m := range mixes {
		if m.err != nil {
			res.Failed++
			s.log.Debug("feed mix", "seed", m.seed.VideoID, "err", m.err)
			continue
		}
		for p, v := range m.vids {
			if c := pick(v); c != nil {
				c.add(m.seed.Weight*math.Exp(-float64(p)/20), Why{"mix", m.seed.VideoID})
			}
		}
	}
	for _, pl := range pools {
		if pl.err != nil {
			// Auto-generated "Artist - Topic" channels have no video list:
			// not an error worth reporting, their songs still arrive by mix.
			s.log.Debug("feed channel", "channel", pl.ch.ID, "err", pl.err)
			continue
		}
		for p, v := range pl.vids {
			if c := pick(v); c != nil {
				c.add(pl.ch.Weight*0.55*math.Exp(-float64(p)/12), Why{"channel", pl.ch.ID})
			}
		}
	}
	// a song by a channel the device plays is worth more wherever it came from
	for _, c := range order {
		if w, ok := affinity[c.v.ChannelID]; ok && c.v.ChannelID != "" {
			c.score += 0.3 * w
			if c.why.Kind == "mix" && 0.3*w > c.top {
				c.why = Why{"channel", c.v.ChannelID}
			}
		}
	}

	// Same song under another upload (or another title decoration): keep the
	// stronger one, and none when the device already has it.
	best := map[string]*cand{}
	for _, c := range order {
		k := titleKey(c.v)
		if _, seen := seenKeys[k]; seen {
			c.score = -1
			continue
		}
		if o, ok := best[k]; ok {
			if c.score > o.score {
				o.score = -1
				best[k] = c
			} else {
				c.score = -1
			}
			continue
		}
		best[k] = c
	}
	live := order[:0:0]
	for _, c := range order {
		if c.score > 0 {
			live = append(live, c)
		}
	}
	sort.SliceStable(live, func(i, j int) bool { return live[i].score > live[j].score })

	used := map[string]struct{}{}
	for _, c := range diversify(live, forYouLen) {
		used[c.v.VideoID] = struct{}{}
		res.ForYou = append(res.ForYou, Item{c.v, c.why})
	}

	// Shelves: the strongest seeds' own mixes, then the strongest channels'
	// popular videos, without what the main list already shows.
	seedShelves := 0
	for _, sd := range seeds {
		if seedShelves == 2 {
			break
		}
		var items []Item
		perChan := map[string]int{}
		for _, c := range seedOrder(live, sd.VideoID) {
			if _, u := used[c.v.VideoID]; u {
				continue
			}
			if c.v.ChannelID != "" && perChan[c.v.ChannelID] >= 2 {
				continue
			}
			perChan[c.v.ChannelID]++
			items = append(items, Item{c.v, Why{"mix", sd.VideoID}})
			if len(items) == shelfLen {
				break
			}
		}
		if len(items) >= 4 {
			for _, it := range items {
				used[it.VideoID] = struct{}{}
			}
			res.Shelves = append(res.Shelves, Shelf{"seed", sd.VideoID, items})
			seedShelves++
		}
	}
	for _, pl := range pools {
		if len(res.Shelves) >= maxShelves {
			break
		}
		var items []Item
		for _, v := range pl.vids {
			c, ok := byID[v.VideoID]
			if !ok || c.score <= 0 {
				continue
			}
			if _, u := used[v.VideoID]; u {
				continue
			}
			items = append(items, Item{c.v, Why{"channel", pl.ch.ID}})
			if len(items) == shelfLen {
				break
			}
		}
		if len(items) >= 4 {
			for _, it := range items {
				used[it.VideoID] = struct{}{}
			}
			res.Shelves = append(res.Shelves, Shelf{"channel", pl.ch.ID, items})
		}
	}
	return res
}

// seedOrder lists the candidates the mix of one seed contributed, in that
// seed's own order of relevance.
func seedOrder(live []*cand, seed string) []*cand {
	var out []*cand
	for _, c := range live {
		if c.from[seed] > 0 {
			out = append(out, c)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].from[seed] > out[j].from[seed] })
	return out
}

// diversify picks n songs from the ranked list, discounting each song for
// every song of the same channel, and of the same seed, already picked. A
// plain top-n would be one channel's songs, or the first seed's whole mix.
func diversify(ranked []*cand, n int) []*cand {
	var out []*cand
	chans := map[string]int{}
	seeds := map[string]int{}
	left := slices.Clone(ranked)
	for len(out) < n && len(left) > 0 {
		bi, bs := 0, math.Inf(-1)
		for i, c := range left {
			s := c.score * math.Pow(0.6, float64(chans[c.v.ChannelID])) * math.Pow(0.8, float64(seeds[c.why.Ref]))
			if c.v.ChannelID == "" {
				s = c.score * math.Pow(0.8, float64(seeds[c.why.Ref]))
			}
			if s > bs {
				bi, bs = i, s
			}
		}
		c := left[bi]
		left = slices.Delete(left, bi, bi+1)
		out = append(out, c)
		if c.v.ChannelID != "" {
			chans[c.v.ChannelID]++
		}
		seeds[c.why.Ref]++
	}
	return out
}

// clean bounds a request: valid IDs only, weights in 0..1, strongest first,
// no duplicates. Nothing from the client is used before this.
func clean(r Request) Request {
	var out Request
	seen := map[string]struct{}{}
	for _, s := range r.Seeds {
		w := weight(s.Weight)
		if _, dup := seen[s.VideoID]; dup || w <= 0 || !ytdlp.ValidVideoID(s.VideoID) {
			continue
		}
		seen[s.VideoID] = struct{}{}
		out.Seeds = append(out.Seeds, Seed{s.VideoID, w})
	}
	sort.SliceStable(out.Seeds, func(i, j int) bool { return out.Seeds[i].Weight > out.Seeds[j].Weight })
	out.Seeds = out.Seeds[:min(len(out.Seeds), MaxSeeds)]

	seen = map[string]struct{}{}
	for _, c := range r.Channels {
		w := weight(c.Weight)
		if _, dup := seen[c.ID]; dup || w <= 0 || !ytdlp.ValidChannelID(c.ID) {
			continue
		}
		seen[c.ID] = struct{}{}
		out.Channels = append(out.Channels, Channel{c.ID, w})
	}
	sort.SliceStable(out.Channels, func(i, j int) bool { return out.Channels[i].Weight > out.Channels[j].Weight })
	out.Channels = out.Channels[:min(len(out.Channels), MaxChannels)]

	for _, id := range r.Exclude {
		if ytdlp.ValidVideoID(id) && len(out.Exclude) < MaxExclude {
			out.Exclude = append(out.Exclude, id)
		}
	}
	for _, id := range r.Avoid {
		if ytdlp.ValidChannelID(id) && len(out.Avoid) < MaxAvoid {
			out.Avoid = append(out.Avoid, id)
		}
	}
	return out
}

func weight(w float64) float64 {
	if math.IsNaN(w) || w <= 0 {
		return 0
	}
	return math.Min(w, 1)
}

func toSet(ids []string) map[string]struct{} {
	m := make(map[string]struct{}, len(ids))
	for _, id := range ids {
		m[id] = struct{}{}
	}
	return m
}

var notMusic = regexp.MustCompile(`(?i)\b(reaction|reacts?|tutorial|karaoke|podcast|trailer|gameplay|walkthrough|full album|live ?stream|24/7|asmr|\d+ hours?)\b`)

// song reports whether v looks like one song: a known length of a minute to
// sixteen, not a stream, a set, a reaction or a lesson.
func song(v ytdlp.Video) bool {
	if v.Duration < minSeconds || v.Duration > maxSeconds {
		return false
	}
	return !notMusic.MatchString(v.Title)
}

var (
	bracketed = regexp.MustCompile(`\([^)]*\)|\[[^\]]*\]|【[^】]*】`)
	noiseWord = regexp.MustCompile(`(?i)\b(official|music|video|audio|lyrics?|lyrical|visuali[sz]er|hd|hq|4k|remaster(?:ed)?)\b`)
	// "feat. X" is cut with everything after it: uploads of one song differ in
	// whether (and how) they name the guests
	guests = regexp.MustCompile(`(?i)\b(ft|feat|featuring)\b.*$`)
)

// titleKey is a song's title without what uploads decorate it with, so the
// official video and the audio upload of one song collapse to one key.
func titleKey(v ytdlp.Video) string {
	t := bracketed.ReplaceAllString(v.Title, " ")
	t = guests.ReplaceAllString(t, " ")
	t = noiseWord.ReplaceAllString(t, " ")
	var b strings.Builder
	for _, r := range strings.ToLower(t) {
		if unicode.IsLetter(r) || unicode.IsNumber(r) {
			b.WriteRune(r)
		}
	}
	if b.Len() == 0 {
		return v.VideoID
	}
	return b.String()
}
