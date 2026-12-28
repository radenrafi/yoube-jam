package hub

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"

	"youbejam/internal/room"
)

const testToken = "0123456789abcdef"

func testHub(t *testing.T) *Hub {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	// The room loop is not running: these tests stop at the handshake.
	return New(room.New(ctx, room.Config{Log: log}), testToken, log)
}

func TestIsHost(t *testing.T) {
	h := testHub(t)
	const local, lan = "127.0.0.1:50000", "192.168.1.25:50000"
	tests := []struct {
		name   string
		remote string
		host   string
		query  string
		header http.Header
		want   bool
	}{
		{"localhost", local, "localhost:8765", "", nil, true},
		{"localhost without a port", local, "localhost", "", nil, true},
		{"localhost in capitals", local, "LOCALHOST:8765", "", nil, true},
		{"127.0.0.1", local, "127.0.0.1:8765", "", nil, true},
		{"IPv6 loopback", "[::1]:50000", "[::1]:8765", "", nil, true},
		{"IPv6 loopback without a port", "[::1]:50000", "[::1]", "", nil, true},
		{"dev proxy, opened on the host", local, "localhost:5173", "", http.Header{"X-Forwarded-For": {"127.0.0.1"}}, true},
		{"dev proxy, IPv4 loopback written as IPv6", local, "localhost:5173", "", http.Header{"X-Forwarded-For": {"::ffff:127.0.0.1"}}, true},

		{"guest", lan, "192.168.1.10:8765", "", nil, false},
		{"guest claiming to be localhost", lan, "localhost:8765", "", http.Header{"X-Forwarded-For": {"127.0.0.1"}}, false},

		{"DNS rebinding", local, "evil.example:8765", "", nil, false},
		{"name that only starts like localhost", local, "localhost.evil.example:8765", "", nil, false},
		{"name that only starts like an address", local, "127.0.0.1.evil.example:8765", "", nil, false},
		{"no Host", local, "", "", nil, false},

		{"guest through the dev proxy", local, "192.168.1.10:5173", "", http.Header{"X-Forwarded-For": {"192.168.1.25"}}, false},
		{"guest through the dev proxy, faked Host", local, "localhost:5173", "", http.Header{"X-Forwarded-For": {"::ffff:192.168.1.25"}}, false},
		{"guest through the dev proxy, faked first hop", local, "localhost:5173", "", http.Header{"X-Forwarded-For": {"127.0.0.1, 192.168.1.25"}}, false},
		{"guest through the dev proxy, second header", local, "localhost:5173", "", http.Header{"X-Forwarded-For": {"127.0.0.1", "192.168.1.25"}}, false},
		{"unreadable X-Forwarded-For", local, "localhost:5173", "", http.Header{"X-Forwarded-For": {"unknown"}}, false},
		{"proxy that sends Forwarded", local, "localhost:8765", "", http.Header{"Forwarded": {"for=192.168.1.25"}}, false},

		{"token", lan, "192.168.1.10:8765", "?token=" + testToken, nil, true},
		{"token through the dev proxy", local, "192.168.1.10:5173", "?token=" + testToken, http.Header{"X-Forwarded-For": {"192.168.1.25"}}, true},
		{"wrong token", lan, "192.168.1.10:8765", "?token=nope", nil, false},
		{"empty token", lan, "192.168.1.10:8765", "?token=", nil, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := httptest.NewRequest("GET", "/ws"+tt.query, nil)
			r.RemoteAddr, r.Host = tt.remote, tt.host
			for k, v := range tt.header {
				r.Header[k] = v
			}
			if got := h.IsHost(r); got != tt.want {
				t.Errorf("IsHost = %v, want %v", got, tt.want)
			}
		})
	}
}

// A page of another site, open in the host's browser, must not get a socket:
// it would come from loopback.
func TestWebSocketOrigin(t *testing.T) {
	srv := httptest.NewServer(testHub(t))
	defer srv.Close()
	own := strings.TrimPrefix(srv.URL, "http://")
	tests := []struct {
		name, host, origin string
		want               int
	}{
		{"own page", "", "http://" + own, http.StatusSwitchingProtocols},
		{"own page by LAN address", "192.168.1.10:8765", "http://192.168.1.10:8765", http.StatusSwitchingProtocols},
		{"no Origin (not a browser)", "", "", http.StatusSwitchingProtocols},
		{"other site", "", "https://evil.example", http.StatusForbidden},
		{"other port on this machine", "localhost:8765", "http://localhost:5173", http.StatusForbidden},
		{"sandboxed page", "", "null", http.StatusForbidden},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			opts := &websocket.DialOptions{Host: tt.host, HTTPHeader: http.Header{}}
			if tt.origin != "" {
				opts.HTTPHeader.Set("Origin", tt.origin)
			}
			c, res, err := websocket.Dial(ctx, "ws://"+own, opts)
			if c != nil {
				defer c.CloseNow()
			}
			if res == nil {
				t.Fatal(err)
			}
			if res.StatusCode != tt.want {
				t.Errorf("status = %d, want %d", res.StatusCode, tt.want)
			}
		})
	}
}
