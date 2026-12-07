package room

// Contract test: web/src/api/protocol.ts must mirror this package's wire
// types. It parses the TypeScript file and compares it with the Go side, so a
// rename or new field on one side fails here instead of at runtime.

import (
	"os"
	"reflect"
	"regexp"
	"sort"
	"strings"
	"testing"
	"youbejam/internal/lyrics"
	"youbejam/internal/ytdlp"
)

const (
	protocolTS = "../../../web/src/api/protocol.ts"
	hubGo      = "../hub/hub.go"
)

func readFile(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return string(b)
}

// tsBlock returns the text between the opening line matching header and the
// first following line that is exactly "}" (or the blank line, for unions).
func tsBlock(t *testing.T, src, header, end string) string {
	t.Helper()
	i := strings.Index(src, header)
	if i < 0 {
		t.Fatalf("protocol.ts: %q not found", header)
	}
	rest := src[i+len(header):]
	j := strings.Index(rest, end)
	if j < 0 {
		t.Fatalf("protocol.ts: end of %q not found", header)
	}
	return rest[:j]
}

// tsFields maps field name -> normalised type for `export interface name {}`.
func tsFields(t *testing.T, src, name string) map[string]string {
	t.Helper()
	body := tsBlock(t, src, "export interface "+name+" {", "\n}")
	re := regexp.MustCompile(`(?m)^  (\w+)(\??): ([^/\n]+?)\s*(?://.*)?$`)
	out := map[string]string{}
	for _, m := range re.FindAllStringSubmatch(body, -1) {
		out[m[1]] = strings.TrimSpace(m[3])
	}
	if len(out) == 0 {
		t.Fatalf("protocol.ts: interface %s has no fields", name)
	}
	return out
}

// tsUnion returns the string literals of `export type name = 'a' | 'b'`.
func tsUnion(t *testing.T, src, name string) []string {
	t.Helper()
	re := regexp.MustCompile(`export type ` + name + ` = ([^\n]+)`)
	m := re.FindStringSubmatch(src)
	if m == nil {
		t.Fatalf("protocol.ts: type %s not found", name)
	}
	var out []string
	for _, l := range regexp.MustCompile(`'([^']+)'`).FindAllStringSubmatch(m[1], -1) {
		out = append(out, l[1])
	}
	return out
}

// tsType renders the TypeScript type a Go field is expected to have.
func tsType(rt reflect.Type) string {
	switch rt.Kind() {
	case reflect.String:
		if rt.Name() != "string" {
			return rt.Name() // named string type, e.g. Status
		}
		return "string"
	case reflect.Bool:
		return "boolean"
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Float32, reflect.Float64:
		return "number"
	case reflect.Slice:
		return tsType(rt.Elem()) + "[]"
	case reflect.Ptr:
		return tsType(rt.Elem()) + " | null"
	case reflect.Struct:
		return rt.Name()
	}
	return "?" + rt.Kind().String()
}

func jsonName(f reflect.StructField) string {
	tag, _, _ := strings.Cut(f.Tag.Get("json"), ",")
	return tag
}

func sorted(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func diff(t *testing.T, what string, goSide, tsSide map[string]bool) {
	t.Helper()
	for k := range goSide {
		if !tsSide[k] {
			t.Errorf("%s: %q exists in Go but not in protocol.ts", what, k)
		}
	}
	for k := range tsSide {
		if !goSide[k] {
			t.Errorf("%s: %q exists in protocol.ts but not in Go", what, k)
		}
	}
}

func TestContractInterfaces(t *testing.T) {
	src := readFile(t, protocolTS)
	types := map[string]reflect.Type{
		"Item":        reflect.TypeOf(Item{}),
		"Clock":       reflect.TypeOf(Clock{}),
		"Volume":      reflect.TypeOf(Volume{}),
		"EQ":          reflect.TypeOf(EQ{}),
		"Locks":       reflect.TypeOf(Locks{}),
		"Member":      reflect.TypeOf(Member{}),
		"Vote":        reflect.TypeOf(Vote{}),
		"AuditEntry":  reflect.TypeOf(AuditEntry{}),
		"ChatMessage": reflect.TypeOf(ChatMessage{}),
		"State":       reflect.TypeOf(State{}),
		// search replies (searchResult) carry the ytdlp types as they are
		"Video":       reflect.TypeOf(ytdlp.Video{}),
		"PlaylistHit": reflect.TypeOf(ytdlp.PlaylistHit{}),
		"ChannelHit":  reflect.TypeOf(ytdlp.ChannelHit{}),
	}
	for name, rt := range types {
		t.Run(name, func(t *testing.T) {
			ts := tsFields(t, src, name)
			for i := 0; i < rt.NumField(); i++ {
				f := rt.Field(i)
				key := jsonName(f)
				if key == "" || key == "-" {
					continue
				}
				got, ok := ts[key]
				if !ok {
					t.Errorf("%s.%s: json %q missing in protocol.ts", name, f.Name, key)
					continue
				}
				if want := tsType(f.Type); got != want {
					t.Errorf("%s.%s: protocol.ts has %q, Go implies %q", name, key, got, want)
				}
				delete(ts, key)
			}
			for k := range ts {
				t.Errorf("%s: field %q in protocol.ts has no Go counterpart", name, k)
			}
		})
	}
}

func TestContractStatus(t *testing.T) {
	got := map[string]bool{}
	for _, s := range tsUnion(t, readFile(t, protocolTS), "Status") {
		got[s] = true
	}
	want := map[string]bool{}
	for _, s := range []Status{StatusIdle, StatusLoading, StatusPlaying, StatusPaused} {
		want[string(s)] = true
	}
	diff(t, "Status", want, got)
}

func TestContractLockKey(t *testing.T) {
	// LockKey is `keyof Locks`; lock.set accepts exactly these keys.
	src := readFile(t, protocolTS)
	if !strings.Contains(src, "export type LockKey = keyof Locks") {
		t.Fatal("LockKey is no longer keyof Locks; update this test")
	}
	room := readFile(t, "room.go")
	cases := regexp.MustCompile(`(?s)switch p\.Key \{(.*?)default:`).FindStringSubmatch(room)
	if cases == nil {
		t.Fatal("lock.set switch not found in room.go")
	}
	got := map[string]bool{}
	for _, m := range regexp.MustCompile(`case "(\w+)":`).FindAllStringSubmatch(cases[1], -1) {
		got[m[1]] = true
	}
	want := map[string]bool{}
	rt := reflect.TypeOf(Locks{})
	for i := 0; i < rt.NumField(); i++ {
		want[jsonName(rt.Field(i))] = true
	}
	diff(t, "lock.set keys", got, want)
}

func TestContractCommands(t *testing.T) {
	src := readFile(t, protocolTS)
	body := tsBlock(t, src, "export interface Commands {", "\n}")
	ts := map[string]bool{}
	for _, m := range regexp.MustCompile(`(?m)^  '?([\w.]+)'?: `).FindAllStringSubmatch(body, -1) {
		ts[m[1]] = true
	}
	srv := map[string]bool{"ping": true} // ping is answered by the hub
	for k := range commandLock {
		srv[k] = true
	}
	diff(t, "Commands", srv, ts)

	if !strings.Contains(readFile(t, hubGo), `env.Type == "ping"`) {
		t.Error("hub no longer handles ping; drop the ping special case from this test")
	}
}

func TestContractServerMessages(t *testing.T) {
	src := readFile(t, protocolTS)
	body := tsBlock(t, src, "export type ServerMessage =", "\n\n")
	ts := map[string]bool{}
	for _, m := range regexp.MustCompile(`type: '(\w+)'`).FindAllStringSubmatch(body, -1) {
		ts[m[1]] = true
	}
	srv := map[string]bool{}
	re := regexp.MustCompile(`Encode\("(\w+)"`)
	for _, f := range []string{"room.go", "crossfade.go", "audit.go", "vote.go", "chat.go", hubGo} {
		for _, m := range re.FindAllStringSubmatch(readFile(t, f), -1) {
			srv[m[1]] = true
		}
	}
	diff(t, "ServerMessage", srv, ts)
}

func TestContractToastKinds(t *testing.T) {
	ts := map[string]bool{}
	for _, k := range tsUnion(t, readFile(t, protocolTS), "ToastKind") {
		ts[k] = true
	}
	srv := map[string]bool{}
	res := []*regexp.Regexp{
		regexp.MustCompile(`"kind":\s*"(\w+)"`),
		regexp.MustCompile(`toastAll\([^\n]*,\s*"(\w+)"\)`),
	}
	for _, f := range []string{"room.go", "crossfade.go", "audit.go", "vote.go", "chat.go"} {
		code := readFile(t, f)
		for _, re := range res {
			for _, m := range re.FindAllStringSubmatch(code, -1) {
				srv[m[1]] = true
			}
		}
	}
	// Every kind the server emits must be known to the client. The reverse is
	// not required: the client may declare kinds the server never sends yet.
	for _, k := range sorted(srv) {
		if !ts[k] {
			t.Errorf("toast kind %q is emitted by the server but missing from ToastKind", k)
		}
	}
}

func TestContractPatchKeys(t *testing.T) {
	// Every State json key is a valid patch key, and persistKeys are a subset.
	rt := reflect.TypeOf(State{})
	keys := map[string]bool{}
	var st State
	for i := 0; i < rt.NumField(); i++ {
		k := jsonName(rt.Field(i))
		keys[k] = true
		if st.field(k) == nil {
			t.Errorf("State.field(%q) returns nil: add it to the switch in types.go", k)
		}
	}
	for _, k := range persistKeys {
		if !keys[k] {
			t.Errorf("persistKeys has %q which is not a State field", k)
		}
	}
}

// ChannelSort must list exactly the orders the channel command knows.
func TestContractChannelSort(t *testing.T) {
	ts := map[string]bool{}
	for _, k := range tsUnion(t, readFile(t, protocolTS), "ChannelSort") {
		ts[k] = true
	}
	srv := map[string]bool{ytdlp.ChannelPopular: true, ytdlp.ChannelLatest: true}
	diff(t, "ChannelSort", srv, ts)
}

// LyricsMode must list exactly the modes lyrics.set accepts.
func TestContractLyricsMode(t *testing.T) {
	ts := map[string]bool{}
	for _, k := range tsUnion(t, readFile(t, protocolTS), "LyricsMode") {
		ts[k] = true
	}
	srv := map[string]bool{lyrics.ModePick: true, lyrics.ModeNone: true, lyrics.ModeAuto: true}
	diff(t, "LyricsMode", srv, ts)
}
