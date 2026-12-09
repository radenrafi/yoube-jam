// Package player controls an mpv process over its JSON IPC socket.
package player

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"net"
	"os"
	"os/exec"
	"strconv"
	"sync"
	"sync/atomic"
	"time"
)

// Event is an mpv event or property change. Synthetic events emitted by this
// package: "ready" (mpv (re)started and IPC connected) and "down" (mpv exited).
type Event struct {
	Event         string          `json:"event"`
	Name          string          `json:"name,omitempty"`
	Data          json.RawMessage `json:"data,omitempty"`
	Reason        string          `json:"reason,omitempty"`
	FileError     string          `json:"file_error,omitempty"`
	PlaylistEntry int64           `json:"playlist_entry_id,omitempty"`
	RequestID     int64           `json:"request_id,omitempty"`
	Error         string          `json:"error,omitempty"`
}

type Options struct {
	Binary     string // mpv binary, default "mpv"
	Socket     string // IPC socket path
	Video      bool   // show a video window
	Standby    bool   // with Video: start without an idle window (second deck)
	YtdlPath   string // path to yt-dlp
	YtdlFormat string
	JSRuntime  string // passed to yt-dlp --js-runtimes, empty to skip
	DJEQ       bool   // insert the DJ EQ filter chain (see SetDJ)
	ExtraArgs  []string
	Logger     *slog.Logger
}

type response struct {
	Data  json.RawMessage
	Error string
}

type MPV struct {
	opts   Options
	log    *slog.Logger
	events chan Event

	mu      sync.Mutex
	conn    net.Conn
	pending map[int64]chan response
	reqID   atomic.Int64
	writeMu sync.Mutex
}

var ErrNotConnected = errors.New("mpv not connected")

func New(opts Options) *MPV {
	if opts.Binary == "" {
		opts.Binary = "mpv"
	}
	if opts.Logger == nil {
		opts.Logger = slog.Default()
	}
	return &MPV{
		opts:    opts,
		log:     opts.Logger.With("component", "mpv"),
		events:  make(chan Event, 256),
		pending: map[int64]chan response{},
	}
}

func (m *MPV) Events() <-chan Event { return m.events }

// Run keeps mpv alive until ctx is cancelled, restarting it if it exits.
func (m *MPV) Run(ctx context.Context) {
	backoff := time.Second
	for ctx.Err() == nil {
		start := time.Now()
		err := m.runOnce(ctx)
		if ctx.Err() != nil {
			return
		}
		m.log.Warn("mpv exited, restarting", "err", err)
		m.emit(Event{Event: "down"})
		if time.Since(start) > 30*time.Second {
			backoff = time.Second
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(backoff):
		}
		backoff = min(backoff*2, 30*time.Second)
	}
}

func (m *MPV) args() []string {
	a := []string{
		"--idle=yes",
		"--no-terminal",
		"--input-ipc-server=" + m.opts.Socket,
		"--keep-open=no",
		"--volume=100",
		"--volume-max=100",
		"--title=Yoube Jam",
		"--cache=yes",
	}
	if m.opts.Video {
		if m.opts.Standby {
			a = append(a, "--force-window=no")
		} else {
			a = append(a, "--force-window=yes")
		}
	} else {
		a = append(a, "--no-video", "--force-window=no")
	}
	if m.opts.YtdlFormat != "" {
		a = append(a, "--ytdl-format="+m.opts.YtdlFormat)
	}
	if m.opts.YtdlPath != "" {
		a = append(a, "--script-opts=ytdl_hook-ytdl_path="+m.opts.YtdlPath)
	}
	if m.opts.JSRuntime != "" {
		a = append(a, "--ytdl-raw-options-append=js-runtimes="+m.opts.JSRuntime)
	}
	if m.opts.DJEQ {
		a = append(a, "--af="+djChain)
	}
	return append(a, m.opts.ExtraArgs...)
}

// DJ EQ: one labelled lavfi graph on every deck, a DJ mixer isolator. A
// Linkwitz-Riley crossover (8th order, 48 dB/oct, sums flat) splits the
// audio at 250 Hz and 2.5 kHz, each band has its own volume, and the bands
// are summed back. Gains change at runtime with af-command (no reload, no
// gap), addressed to the band's filter instance (volume@lo/mid/hi): the
// target "all" also hits the aresample mpv inserts, which rejects it. A kill
// is volume 0 (true silence). Boosts are real (no headroom that lowers the
// other bands); the limiter (no auto level, delay compensated) keeps them
// from clipping and leaves normal audio alone.
const djChain = "@dj:lavfi=[" +
	"acrossover=split=250 2500:order=8th[lo][mi][hi];" +
	"[lo]volume@lo=0dB[l];[mi]volume@mid=0dB[m];[hi]volume@hi=0dB[h];" +
	"[l][m][h]amix=inputs=3:normalize=0," +
	"alimiter=limit=1:level=0:attack=5:release=50:latency=1]"

// DJGains are the DJ EQ band gains in dB; math.Inf(-1) is a kill. The zero
// value is a fresh filter graph (all bands at 0 dB).
type DJGains struct{ Low, Mid, High float64 }

// djArg is the volume filter argument for a band gain.
func djArg(db float64) string {
	if math.IsInf(db, -1) {
		return "0"
	}
	return strconv.FormatFloat(db, 'f', 2, 64) + "dB"
}

// SetDJ applies DJ EQ gains (only bands that differ from prev). It stops at
// the first error: before a file's audio starts there is no filter graph and
// every command would fail the same way.
func (m *MPV) SetDJ(g, prev DJGains) error {
	for _, b := range []struct {
		v, old float64
		band   string
	}{
		{g.Low, prev.Low, "lo"},
		{g.Mid, prev.Mid, "mid"},
		{g.High, prev.High, "hi"},
	} {
		if b.v == b.old {
			continue
		}
		if _, err := m.Command("af-command", "dj", "volume", djArg(b.v), "volume@"+b.band); err != nil {
			return err
		}
	}
	return nil
}

func (m *MPV) runOnce(ctx context.Context) error {
	_ = os.Remove(m.opts.Socket)
	cmd := exec.CommandContext(ctx, m.opts.Binary, m.args()...)
	cmd.Stdout = nil
	cmd.Stderr = nil
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("start mpv: %w", err)
	}
	exited := make(chan error, 1)
	go func() { exited <- cmd.Wait() }()

	conn, err := m.dial(ctx, exited)
	if err != nil {
		_ = cmd.Process.Kill()
		<-exited
		return err
	}
	m.mu.Lock()
	m.conn = conn
	m.mu.Unlock()

	readDone := make(chan struct{})
	go func() {
		m.readLoop(conn)
		close(readDone)
	}()

	for i, p := range []string{"pause", "paused-for-cache", "duration", "seeking"} {
		_, _ = m.Command("observe_property", i+1, p)
	}
	m.emit(Event{Event: "ready"})

	select {
	case err = <-exited:
	case <-readDone:
		// socket closed; make sure the process is gone
		_ = cmd.Process.Kill()
		err = <-exited
	}
	m.mu.Lock()
	m.conn = nil
	for id, ch := range m.pending {
		ch <- response{Error: "disconnected"}
		delete(m.pending, id)
	}
	m.mu.Unlock()
	_ = conn.Close()
	return err
}

func (m *MPV) dial(ctx context.Context, exited <-chan error) (net.Conn, error) {
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		select {
		case err := <-exited:
			return nil, fmt.Errorf("mpv exited during startup: %v", err)
		case <-ctx.Done():
			return nil, ctx.Err()
		default:
		}
		c, err := net.Dial("unix", m.opts.Socket)
		if err == nil {
			return c, nil
		}
		time.Sleep(100 * time.Millisecond)
	}
	return nil, errors.New("timeout connecting to mpv IPC socket")
}

func (m *MPV) readLoop(conn net.Conn) {
	sc := bufio.NewScanner(conn)
	sc.Buffer(make([]byte, 64*1024), 4*1024*1024)
	for sc.Scan() {
		line := sc.Bytes()
		var ev Event
		if err := json.Unmarshal(line, &ev); err != nil {
			continue
		}
		if ev.Event == "" {
			// command response
			m.mu.Lock()
			ch, ok := m.pending[ev.RequestID]
			delete(m.pending, ev.RequestID)
			m.mu.Unlock()
			if ok {
				ch <- response{Data: ev.Data, Error: ev.Error}
			}
			continue
		}
		m.emit(ev)
	}
}

func (m *MPV) emit(ev Event) {
	select {
	case m.events <- ev:
	default:
		m.log.Warn("mpv event dropped", "event", ev.Event)
	}
}

// Command sends a raw mpv command and waits for its response.
func (m *MPV) Command(args ...any) (json.RawMessage, error) {
	m.mu.Lock()
	conn := m.conn
	if conn == nil {
		m.mu.Unlock()
		return nil, ErrNotConnected
	}
	id := m.reqID.Add(1)
	ch := make(chan response, 1)
	m.pending[id] = ch
	m.mu.Unlock()

	b, err := json.Marshal(map[string]any{"command": args, "request_id": id})
	if err != nil {
		return nil, err
	}
	b = append(b, '\n')
	m.writeMu.Lock()
	_ = conn.SetWriteDeadline(time.Now().Add(2 * time.Second))
	_, err = conn.Write(b)
	m.writeMu.Unlock()
	if err != nil {
		m.mu.Lock()
		delete(m.pending, id)
		m.mu.Unlock()
		return nil, err
	}
	select {
	case r := <-ch:
		if r.Error != "" && r.Error != "success" {
			return nil, fmt.Errorf("mpv: %s", r.Error)
		}
		return r.Data, nil
	case <-time.After(3 * time.Second):
		m.mu.Lock()
		delete(m.pending, id)
		m.mu.Unlock()
		return nil, errors.New("mpv: command timeout")
	}
}

// Load replaces the current file. extra holds per-file mpv options
// ("key=value,..."), applied to this file only. Returns the playlist entry id.
func (m *MPV) Load(url string, start float64, paused bool, extra string) (int64, error) {
	if _, err := m.Command("set_property", "pause", paused); err != nil {
		return 0, err
	}
	opts := fmt.Sprintf("start=%.3f", start)
	if extra != "" {
		opts += "," + extra
	}
	data, err := m.Command("loadfile", url, "replace", -1, opts)
	if err != nil {
		return 0, err
	}
	var r struct {
		ID int64 `json:"playlist_entry_id"`
	}
	_ = json.Unmarshal(data, &r)
	return r.ID, nil
}

// SetGain sets mpv's own volume from a linear amplitude gain (0..1). mpv maps
// its volume percentage cubically, so the cube root keeps fades even.
func (m *MPV) SetGain(g float64) error {
	g = math.Max(0, math.Min(1, g))
	_, err := m.Command("set_property", "volume", 100*math.Cbrt(g))
	return err
}

// SetSpeed sets mpv's playback speed (1 = normal). mpv keeps the pitch.
func (m *MPV) SetSpeed(v float64) error {
	_, err := m.Command("set_property", "speed", math.Max(0.25, math.Min(4, v)))
	return err
}

func (m *MPV) SetProp(name string, v any) error {
	_, err := m.Command("set_property", name, v)
	return err
}

func (m *MPV) SetPause(p bool) error {
	_, err := m.Command("set_property", "pause", p)
	return err
}

func (m *MPV) Seek(pos float64) error {
	_, err := m.Command("seek", pos, "absolute")
	return err
}

// SeekExact seeks to pos with a sample-accurate (hr) seek, which beat sync needs:
// a plain seek may land on the nearest packet, tens of ms away.
func (m *MPV) SeekExact(pos float64) error {
	_, err := m.Command("seek", pos, "absolute+exact")
	return err
}

func (m *MPV) Stop() error {
	_, err := m.Command("stop")
	return err
}

func (m *MPV) TimePos() (float64, error) {
	data, err := m.Command("get_property", "time-pos")
	if err != nil {
		return 0, err
	}
	var f float64
	if err := json.Unmarshal(data, &f); err != nil {
		return 0, err
	}
	return f, nil
}
