package ytdlp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

// mixTTL is how long a mix is reused. YouTube rebuilds it from the seed's
// listening graph, which moves slowly, and every call costs a yt-dlp run.
const mixTTL = 30 * time.Minute

// ValidVideoID reports whether s is a bare 11 character video ID. It is the
// only gate on what reaches a watch URL: build URLs from an ID that passed.
func ValidVideoID(s string) bool { return idRe.MatchString(s) }

// Mix returns up to n songs from YouTube's own "Mix" for a video (the radio
// the site starts from "Start a mix"): what listeners of that song play next,
// most related first. The seed itself is left out, and so are private,
// deleted and live entries.
//
// A mix only opens from a watch URL that carries the list (the plain
// playlist?list=RD… form is "unviewable"), so the video ID must be valid.
func (c *Client) Mix(ctx context.Context, videoID string, n int) ([]Video, error) {
	if !ValidVideoID(videoID) {
		return nil, errors.New("invalid video id")
	}
	if n <= 0 {
		return nil, nil
	}
	key := fmt.Sprintf("%s:%d", videoID, n)
	if v, ok := c.mixes.get(key, mixTTL); ok {
		return v, nil
	}

	ctx, cancel := context.WithTimeout(ctx, 40*time.Second)
	defer cancel()
	out, err := c.run(ctx, "--flat-playlist", "-J", "--playlist-end", fmt.Sprint(n+1),
		"https://www.youtube.com/watch?v="+videoID+"&list=RD"+videoID)
	if err != nil {
		return nil, err
	}
	var res struct {
		Entries []rawEntry `json:"entries"`
	}
	if err := json.Unmarshal(out, &res); err != nil {
		return nil, err
	}
	vids := make([]Video, 0, len(res.Entries))
	for _, e := range res.Entries {
		if !idRe.MatchString(e.ID) || e.ID == videoID || unavailable(e.Title) || e.IsLive || e.LiveStat == "is_live" {
			continue
		}
		vids = append(vids, e.video())
	}
	if len(vids) > n {
		vids = vids[:n]
	}
	c.mixes.put(key, mixTTL, vids)
	return vids, nil
}
