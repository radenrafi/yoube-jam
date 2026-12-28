// Package hub manages WebSocket clients and relays messages to the room.
package hub

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"log/slog"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/coder/websocket"

	"youbejam/internal/room"
)

type Hub struct {
	room  *room.Room
	token string
	log   *slog.Logger

	mu      sync.Mutex
	clients map[string]*client
}

type client struct {
	id     string
	ip     string // "" for the host machine (loopback), which may open many tabs
	send   chan []byte
	cancel context.CancelFunc
}

func New(r *room.Room, hostToken string, log *slog.Logger) *Hub {
	return &Hub{room: r, token: hostToken, log: log.With("component", "hub"), clients: map[string]*client{}}
}

func newID() string {
	b := make([]byte, 6)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func isLoopback(remoteAddr string) bool {
	host, _, err := net.SplitHostPort(remoteAddr)
	if err != nil {
		host = remoteAddr
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

// isLocalHost reports whether a Host header names this machine. A page on a
// domain that was pointed at 127.0.0.1 (DNS rebinding) still sends its own name.
func isLocalHost(hostport string) bool {
	host, _, err := net.SplitHostPort(hostport)
	if err != nil {
		host = strings.Trim(hostport, "[]")
	}
	return strings.EqualFold(host, "localhost") || isLoopback(host)
}

// forwardedFromOutside reports whether a proxy on this machine (the Vite dev
// server, a tunnel) relays the request for another device. Clients can fake
// these headers, so they may only ever take the host role away.
func forwardedFromOutside(r *http.Request) bool {
	if len(r.Header.Values("Forwarded")) > 0 {
		return true
	}
	for _, v := range r.Header.Values("X-Forwarded-For") {
		for hop := range strings.SplitSeq(v, ",") {
			if !isLoopback(strings.TrimSpace(hop)) {
				return true
			}
		}
	}
	return false
}

// IsHost reports whether the request carries the host token or comes from a
// browser on the host machine. A loopback address alone does not prove the
// latter: see isLocalHost and forwardedFromOutside. Pages of other sites are
// stopped by the Origin check in ServeHTTP.
func (h *Hub) IsHost(r *http.Request) bool {
	if isLoopback(r.RemoteAddr) && isLocalHost(r.Host) && !forwardedFromOutside(r) {
		return true
	}
	t := r.URL.Query().Get("token")
	return t != "" && subtle.ConstantTimeCompare([]byte(t), []byte(h.token)) == 1
}

func (h *Hub) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// The default options refuse an Origin that differs from Host, so a page of
	// another site open on the host cannot connect. Any LAN IP or hostname works.
	conn, err := websocket.Accept(w, r, nil)
	if err != nil {
		h.log.Warn("websocket refused", "addr", r.RemoteAddr, "err", err)
		return
	}
	conn.SetReadLimit(64 * 1024)

	ip, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		ip = r.RemoteAddr
	}
	ctx, cancel := context.WithCancel(r.Context())
	c := &client{id: newID(), send: make(chan []byte, 128), cancel: cancel}
	if !isLoopback(r.RemoteAddr) {
		c.ip = ip
	}
	h.mu.Lock()
	// One connection per IP: the newest wins, so a phone that reloads or
	// reconnects is never locked out by its own stale socket.
	var old []*client
	for _, o := range h.clients {
		if c.ip != "" && o.ip == c.ip {
			old = append(old, o)
		}
	}
	h.clients[c.id] = c
	h.mu.Unlock()
	for _, o := range old {
		h.closeWith(o, room.Encode("replaced", nil))
	}
	isHost := h.IsHost(r)
	h.log.Info("client connected", "id", c.id, "addr", r.RemoteAddr, "host", isHost)

	defer func() {
		cancel()
		h.mu.Lock()
		delete(h.clients, c.id)
		h.mu.Unlock()
		h.room.Leave(c.id)
		_ = conn.CloseNow()
		h.log.Info("client left", "id", c.id)
	}()

	go h.writeLoop(ctx, conn, c)
	h.room.Join(c.id, isHost, room.ClientInfo{IP: ip, Device: room.ParseDevice(r.UserAgent())})

	for {
		_, data, err := conn.Read(ctx)
		if err != nil {
			return
		}
		var env room.Envelope
		if json.Unmarshal(data, &env) != nil {
			continue
		}
		if env.Type == "ping" {
			// answered here, off the room loop, to keep RTT honest
			var p struct {
				T0 float64 `json:"t0"`
			}
			_ = json.Unmarshal(env.Payload, &p)
			h.trySend(c, room.Encode("pong", map[string]any{"t0": p.T0, "serverTime": time.Now().UnixMilli()}))
			continue
		}
		h.room.Handle(c.id, env)
	}
}

func (h *Hub) writeLoop(ctx context.Context, conn *websocket.Conn, c *client) {
	keepalive := time.NewTicker(20 * time.Second)
	defer keepalive.Stop()
	for {
		select {
		case <-ctx.Done():
			_ = conn.Close(websocket.StatusNormalClosure, "")
			return
		case msg := <-c.send:
			wctx, cancel := context.WithTimeout(ctx, 5*time.Second)
			err := conn.Write(wctx, websocket.MessageText, msg)
			cancel()
			if err != nil {
				c.cancel()
				return
			}
		case <-keepalive.C:
			pctx, cancel := context.WithTimeout(ctx, 10*time.Second)
			err := conn.Ping(pctx)
			cancel()
			if err != nil {
				c.cancel()
				return
			}
		}
	}
}

func (h *Hub) trySend(c *client, msg []byte) {
	select {
	case c.send <- msg:
	default:
		h.log.Warn("client too slow, dropping", "id", c.id)
		c.cancel()
	}
}

func (h *Hub) Broadcast(msg []byte) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, c := range h.clients {
		h.trySend(c, msg)
	}
}

// Clients returns how many clients are connected.
func (h *Hub) Clients() int {
	h.mu.Lock()
	defer h.mu.Unlock()
	return len(h.clients)
}

// BroadcastViz sends band levels (0..100 each) to every client. Unlike
// Broadcast it never drops a slow client: a viz frame is worthless a moment
// later, so a full queue just skips it.
func (h *Hub) BroadcastViz(levels []int) {
	msg := room.Encode("viz", map[string]any{"bands": levels})
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, c := range h.clients {
		select {
		case c.send <- msg:
		default:
		}
	}
}

func (h *Hub) Send(id string, msg []byte) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if c, ok := h.clients[id]; ok {
		h.trySend(c, msg)
	}
}

func (h *Hub) Close(id string) {
	h.mu.Lock()
	c, ok := h.clients[id]
	h.mu.Unlock()
	if !ok {
		return
	}
	h.closeWith(c, room.Encode("kicked", nil))
}

// closeWith sends a final notice, then drops the client once the writer has
// had a moment to flush it.
func (h *Hub) closeWith(c *client, notice []byte) {
	h.trySend(c, notice)
	time.AfterFunc(300*time.Millisecond, c.cancel)
}
