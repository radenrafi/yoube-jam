package room

import (
	"strings"
	"testing"
)

func nameRoom() (*Room, *recOut) {
	r := testRoom()
	out := &recOut{}
	r.SetBroadcaster(out)
	r.clients["a"] = ClientInfo{IP: "10.0.0.2"}
	r.clients["b"] = ClientInfo{IP: "10.0.0.3"}
	r.st.Members = []Member{{ID: "a", Name: "Ani"}, {ID: "b", Name: "Tamu"}}
	return r, out
}

func TestNameTaken(t *testing.T) {
	r, out := nameRoom()
	if err := send(r, "b", "join", `{"name":"  ani "}`); err != nil {
		t.Fatal(err)
	}
	if m := r.member("b"); m.Name != "Tamu" {
		t.Fatalf("duplicate name accepted: %q", m.Name)
	}
	if out.count("b", "nameTaken") != 1 {
		t.Fatalf("no nameTaken sent: %v", out.sent)
	}
	if err := send(r, "b", "join", `{"name":"Budi"}`); err != nil || r.member("b").Name != "Budi" {
		t.Fatalf("free name rejected: %v %q", err, r.member("b").Name)
	}
}

func TestNameOwnRecase(t *testing.T) {
	r, out := nameRoom()
	if err := send(r, "a", "join", `{"name":"ANI"}`); err != nil {
		t.Fatal(err)
	}
	if r.member("a").Name != "ANI" || out.count("a", "nameTaken") != 0 {
		t.Fatalf("own name rejected: %q %v", r.member("a").Name, out.sent)
	}
}

func TestNameSameIPReconnect(t *testing.T) {
	r, out := nameRoom()
	// the old connection "a" has not left yet; the same device reconnects as "a2"
	r.clients["a2"] = ClientInfo{IP: "10.0.0.2"}
	r.st.Members = append(r.st.Members, Member{ID: "a2", Name: "Tamu"})
	if err := send(r, "a2", "join", `{"name":"Ani"}`); err != nil {
		t.Fatal(err)
	}
	if r.member("a2").Name != "Ani" || out.count("a2", "nameTaken") != 0 {
		t.Fatalf("reconnect lost its name: %q %v", r.member("a2").Name, out.sent)
	}
}

func TestCleanName(t *testing.T) {
	for in, want := range map[string]string{
		"Budi":                  "Budi",
		"  Budi \t Santoso ":    "Budi Santoso",
		"Budi\nx":               "Budi x",
		strings.Repeat("é", 40): strings.Repeat("é", 32),
		"Ma’ruf":                "Ma’ruf",
		"José":                  "José",
		"さくら":                   "さくら",
		"김민수":                   "김민수",
		"محمد":                  "محمد",
		"🔥":                     "🔥",
		"❤\ufe0f":               "❤\ufe0f",
		"👨\u200d👩\u200d👧":       "👨\u200d👩\u200d👧", // joined emoji keeps its joiners
		"꧁༺Budi༻꧂":              "꧁༺Budi༻꧂",
		"123":                   "123",
		"...":                   "...",
		"":                      "",
		"   ":                   "",
		"\u3164":                "", // Hangul fillers
		"\u115f\u1160\uffa0":    "",
		"\u200b\u200d\ufeff":    "", // zero width
		"\u2800 \u2800":         "", // blank braille
		"\u202e":                "",
		"\u00ad\u2060":          "",
		"\ufe0f":                "",
		"\u0301":                "", // a lone combining accent
		"\U000e0020":            "", // tag characters
	} {
		got, err := cleanName(in)
		if got != want || (err == nil) != (want != "") {
			t.Errorf("cleanName(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
}

func TestBlankNameRefused(t *testing.T) {
	r, _ := nameRoom()
	if err := send(r, "a", "join", `{"name":"\u3164"}`); err == nil {
		t.Fatal("invisible name accepted")
	}
	if n := r.member("a").Name; n != "Ani" {
		t.Fatalf("name changed to %q", n)
	}
}
