// Package jumpscare lists the images and sounds the host dropped into the
// jumpscare folder. Only names returned by List or Sounds are ever served or
// sent to clients.
package jumpscare

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
)

var (
	imageExts = []string{".jpg", ".jpeg", ".png", ".gif", ".webp"}
	soundExts = []string{".mp3", ".m4a", ".wav", ".ogg"}
)

// List returns the image file names in dir, sorted.
func List(dir string) []string { return list(dir, imageExts) }

// Sounds returns the audio file names in dir, sorted.
func Sounds(dir string) []string { return list(dir, soundExts) }

// list skips subfolders, symlinks and dotfiles; an unreadable folder is empty.
func list(dir string, exts []string) []string {
	out := []string{}
	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		n := e.Name()
		if e.Type().IsRegular() && !strings.HasPrefix(n, ".") && slices.Contains(exts, strings.ToLower(filepath.Ext(n))) {
			out = append(out, n)
		}
	}
	return out
}

// Valid reports whether name is one of the images in dir. Matching against the
// listing (never joining a client string first) rules out path traversal.
func Valid(dir, name string) bool { return slices.Contains(List(dir), name) }

// ValidSound is Valid for the sounds in dir.
func ValidSound(dir, name string) bool { return slices.Contains(Sounds(dir), name) }
