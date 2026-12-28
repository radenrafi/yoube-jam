package room

import (
	"context"
	"errors"
	"slices"
	"time"

	"youbejam/internal/ytgate"
)

// AudioFiles is the host's store of downloaded song audio
// (audiofile.Service).
//
// YouTube serves a share of its stream URLs only for their first bytes and
// then answers HTTP 403 (seen in December 2026: about one URL in four, any
// song, at random). mpv opens the URL once and a refused one fails the song,
// while the download gets a fresh URL on each try (audiofile.attempts). So
// once a song's file is on disk mpv plays that instead, and a song that fails
// to load waits for its file and is tried again from it.
type AudioFiles interface {
	// Find returns the finished file of a song, "" when there is none yet.
	// It does not block.
	Find(videoID string) string
	// Prefetch starts the download without waiting for it.
	Prefetch(videoID string, duration float64)
	// Get waits for the file, downloading it first when needed.
	Get(ctx context.Context, videoID string, duration float64) (string, error)
}

// audioWait is the longest a failed song waits for its file before it is
// skipped.
const audioWait = 2 * time.Minute

// source is what mpv opens for it: the downloaded audio when it is there,
// else the YouTube URL. With host video on it is always the URL (the file
// has no picture); the file is then only the retry.
func (r *Room) source(it Item) string {
	if r.cfg.Audio != nil && !r.cfg.Video {
		if p := r.cfg.Audio.Find(it.VideoID); p != "" {
			return p
		}
	}
	return ytURL(it.VideoID)
}

// prepare has the playing and the next song downloaded, so mpv can play them
// from disk: the next one is normally there long before its crossfade. Their
// tempo is measured from the same file.
func (r *Room) prepare() {
	var want [2]string
	var items []Item
	if c := r.st.Current; c != nil {
		want[0] = c.VideoID
		items = append(items, *c)
	}
	if len(r.st.Queue) > 0 {
		want[1] = r.st.Queue[0].VideoID
		items = append(items, r.st.Queue[0])
	}
	if want == r.audioWant {
		return
	}
	for _, it := range items {
		if slices.Contains(r.audioWant[:], it.VideoID) {
			continue
		}
		if r.cfg.Audio != nil {
			r.cfg.Audio.Prefetch(it.VideoID, it.Duration)
		}
		r.wantBPM(it)
	}
	r.audioWant = want
}

// retryFromFile answers a failed load of the current song on deck dk: it
// waits for the song's audio file, then plays that from where the song was.
// It reports false when there is nothing to retry (no store, already
// retried, or the file itself failed).
func (r *Room) retryFromFile(dk *deck, ferr string) bool {
	cur := r.st.Current
	if cur == nil || r.cfg.Audio == nil || r.retried || dk.local {
		return false
	}
	r.retried = true
	it, pos, gen := *cur, r.st.Clock.Pos, r.loadGen
	dk.loaded, dk.loading = false, true // shown as loading while the file comes
	r.log.Info("load failed, retrying from the audio file", "video", it.VideoID, "err", ferr)
	go func() {
		ctx, cancel := context.WithTimeout(r.ctx, audioWait)
		defer cancel()
		path, err := r.cfg.Audio.Get(ctx, it.VideoID, it.Duration)
		r.do(func() {
			if r.loadGen != gen || r.st.Current == nil || r.st.Current.ID != it.ID {
				return // skipped, stopped or replaced meanwhile
			}
			if err == nil {
				d := r.cur()
				err = r.load(it, pos, d.up && d.paused, path)
				if err == nil {
					r.log.Info("playing from the audio file", "video", it.VideoID)
					return
				}
			}
			if errors.Is(err, ytgate.ErrBlocked) {
				r.toastAll(r.hold(it, pos).Error(), "error")
				return
			}
			r.log.Info("audio file unavailable", "video", it.VideoID, "err", err)
			r.loadFailed(ferr)
		})
	}()
	return true
}

// loadFailed tells everyone the current song can not be played and moves on.
func (r *Room) loadFailed(ferr string) {
	title := "video"
	if r.st.Current != nil {
		title = r.st.Current.Title
	}
	msg := "Gagal memutar " + title
	if ferr != "" {
		msg += ": " + ferr
	}
	r.toastAll(msg+". Lanjut ke lagu berikutnya.", "error")
	r.cur().loaded = false
	if err := r.advance(0); err != nil {
		r.toastAll(err.Error(), "error")
	}
}

// errHeld is what whoever started a song hears when it has to wait.
var errHeld = errors.New("YouTube sedang membatasi internet host. Lagu ini menunggu dan diputar otomatis begitu bisa.")

// blocked reports whether YouTube is refusing the host's address. The refusal
// hits every song, so nothing may be asked of YouTube and skipping to the next
// song would only burn through the queue.
func (r *Room) blocked() bool {
	return r.cfg.Blocked != nil && !r.cfg.Blocked().IsZero()
}

// hold makes it the current song without playing it; checkBlocked starts it at
// pos once YouTube may be asked again. It returns errHeld.
func (r *Room) hold(it Item, pos float64) error {
	r.loadGen++
	r.endFade(false)
	r.dropPreload()
	r.stopDeck(r.act)
	r.gainAct = 1
	r.tempo = tempo{}
	r.st.Current = &it
	r.mark("current")
	r.setClock(pos)
	r.held = true
	r.log.Info("song held, YouTube refuses the host", "video", it.VideoID)
	return errHeld
}

// checkBlocked shows clients when the pause starts and ends. At its end the
// songs that were refused are asked for again and a held one starts.
func (r *Room) checkBlocked() {
	var ms int64
	if r.blocked() {
		ms = r.cfg.Blocked().UnixMilli()
	}
	if ms != r.st.BlockedUntil {
		r.st.BlockedUntil = ms
		r.mark("blockedUntil")
		if ms == 0 {
			r.audioWant = [2]string{} // flush runs prepare again
		}
	}
	if ms == 0 && r.held && r.st.Current != nil {
		if err := r.playItem(*r.st.Current, r.st.Clock.Pos); err != nil {
			r.toastAll(err.Error(), "error")
		}
	}
}
