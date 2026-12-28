package feed

import (
	"net/url"
	"strconv"
	"strings"
)

// ParseQuery reads a request from a URL query:
//
//	s=<videoId>:<weight>,…   seeds (songs the device likes)
//	c=<channelId>:<weight>,… channels the device plays
//	x=<videoId>,…            songs not to suggest again
//	a=<channelId>,…          channels not to suggest from
//
// Anything malformed is dropped, not an error: the feed is a suggestion, and
// Build bounds and validates what is left.
func ParseQuery(q url.Values) Request {
	var r Request
	for _, p := range pairs(q.Get("s")) {
		r.Seeds = append(r.Seeds, Seed{p.id, p.w})
	}
	for _, p := range pairs(q.Get("c")) {
		r.Channels = append(r.Channels, Channel{p.id, p.w})
	}
	r.Exclude = list(q.Get("x"), MaxExclude*2)
	r.Avoid = list(q.Get("a"), MaxAvoid*2)
	return r
}

type pair struct {
	id string
	w  float64
}

func pairs(s string) []pair {
	var out []pair
	for _, f := range list(s, MaxSeeds*3) {
		id, ws, ok := strings.Cut(f, ":")
		w := 1.0
		if ok {
			v, err := strconv.ParseFloat(ws, 64)
			if err != nil {
				continue
			}
			w = v
		}
		out = append(out, pair{id, w})
	}
	return out
}

// list splits on commas, reading at most max entries (the rest is ignored, so
// an endless query costs nothing).
func list(s string, max int) []string {
	if s == "" {
		return nil
	}
	var out []string
	for _, f := range strings.SplitN(s, ",", max+1)[:] {
		if f = strings.TrimSpace(f); f != "" {
			out = append(out, f)
		}
		if len(out) == max {
			break
		}
	}
	return out
}
