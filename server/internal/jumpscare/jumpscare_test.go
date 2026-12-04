package jumpscare

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestListAndValid(t *testing.T) {
	dir := t.TempDir()
	for _, n := range []string{"b.PNG", "a.jpg", "c.webp", "notes.txt", "x.svg", ".hidden.png", "s.MP3", "t.wav", ".h.mp3"} {
		if err := os.WriteFile(filepath.Join(dir, n), []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Mkdir(filepath.Join(dir, "d.png"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("/etc/hostname", filepath.Join(dir, "link.png")); err != nil {
		t.Fatal(err)
	}
	if got, want := List(dir), []string{"a.jpg", "b.PNG", "c.webp"}; !slices.Equal(got, want) {
		t.Fatalf("List = %v, want %v", got, want)
	}
	for _, bad := range []string{"", "notes.txt", "../a.jpg", "d.png", "link.png", "missing.png"} {
		if Valid(dir, bad) {
			t.Errorf("Valid(%q) = true", bad)
		}
	}
	if !Valid(dir, "a.jpg") {
		t.Error("a.jpg rejected")
	}
	if got, want := Sounds(dir), []string{"s.MP3", "t.wav"}; !slices.Equal(got, want) {
		t.Fatalf("Sounds = %v, want %v", got, want)
	}
	if !ValidSound(dir, "t.wav") || ValidSound(dir, "a.jpg") || ValidSound(dir, "../t.wav") || Valid(dir, "t.wav") {
		t.Error("image and sound names mixed up")
	}
	if got := List(filepath.Join(dir, "nope")); got == nil || len(got) != 0 {
		t.Errorf("missing folder = %#v, want empty non-nil", got)
	}
}
