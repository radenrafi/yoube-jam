package room

import "strings"

// ClientInfo is what the server knows about a connection. It is private to
// the room (never part of State, which every client receives) and only
// reaches hosts through the audit log.
type ClientInfo struct {
	IP     string
	Device string
}

// ParseDevice turns a User-Agent into a short "Browser · OS" label, e.g.
// "Chrome · Android". Unknown parts are dropped; empty when nothing matches.
func ParseDevice(ua string) string {
	if ua == "" {
		return ""
	}
	has := func(s string) bool { return strings.Contains(ua, s) }

	os := ""
	switch {
	case has("Android"):
		os = "Android"
	case has("iPhone"):
		os = "iPhone"
	case has("iPad"):
		os = "iPad"
	case has("Windows"):
		os = "Windows"
	case has("Mac OS X"), has("Macintosh"):
		os = "macOS"
	case has("CrOS"):
		os = "ChromeOS"
	case has("Linux"), has("X11"):
		os = "Linux"
	}

	browser := ""
	switch {
	case has("Edg/"), has("EdgA/"), has("EdgiOS/"):
		browser = "Edge"
	case has("OPR/"), has("Opera"):
		browser = "Opera"
	case has("SamsungBrowser/"):
		browser = "Samsung Internet"
	case has("Firefox/"), has("FxiOS/"):
		browser = "Firefox"
	case has("CriOS/"), has("Chrome/"), has("Chromium/"):
		browser = "Chrome"
	case has("Safari/"):
		browser = "Safari"
	}

	switch {
	case browser != "" && os != "":
		return browser + " · " + os
	case browser != "":
		return browser
	}
	return os
}
