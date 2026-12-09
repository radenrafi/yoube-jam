package bpm

import (
	"bufio"
	"context"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"
	"text/tabwriter"
	"time"
)

// TestEval measures tempo detection on real songs (testdata/eval.tsv) through
// the same path the server takes: yt-dlp audio, decode from startFor, analyze.
// It downloads on first use, so it runs only when asked:
//
//	cd server && BPM_EVAL=1 go test ./internal/bpm -run TestEval -v -timeout 30m
//
// Audio is kept in BPM_EVAL_CACHE (default <user cache>/youbejam/bpm-eval), so
// later runs only analyse. BPM_EVAL_ONLY=id1,id2 limits the run to some songs.
// Scores follow MIREX: Acc1 = within 4% of the label, Acc2 = also at 2x, 1/2,
// 3x or 1/3 of it (octave errors). "app" is what the room would show (0 when
// not confident); "mentah" is the estimate before the confidence gate, which
// tells a wrong tempo apart from a right one that was thrown away.
func TestEval(t *testing.T) {
	if os.Getenv("BPM_EVAL") == "" {
		t.Skip("set BPM_EVAL=1 to run the BPM evaluation (downloads audio)")
	}
	ff := lookTool(t, "ffmpeg")
	probe := lookTool(t, "ffprobe")
	ytdlp := lookTool(t, "yt-dlp")
	dir := os.Getenv("BPM_EVAL_CACHE")
	if dir == "" {
		base, err := os.UserCacheDir()
		if err != nil {
			t.Fatal(err)
		}
		dir = filepath.Join(base, "youbejam", "bpm-eval")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	tracks := loadEval(t, "testdata/eval.tsv")
	if only := os.Getenv("BPM_EVAL_ONLY"); only != "" {
		keep := map[string]bool{}
		for _, id := range strings.Split(only, ",") {
			keep[strings.TrimSpace(id)] = true
		}
		var sel []evalTrack
		for _, tr := range tracks {
			if keep[tr.id] {
				sel = append(sel, tr)
			}
		}
		tracks = sel
	}

	res := make([]evalResult, len(tracks))
	var wg sync.WaitGroup
	dl := make(chan struct{}, 3)                 // downloads at once
	cpu := make(chan struct{}, runtime.NumCPU()) // analyses at once
	for i, tr := range tracks {
		wg.Add(1)
		go func() {
			defer wg.Done()
			path := filepath.Join(dir, tr.id+".audio")
			if _, err := os.Stat(path); err != nil {
				dl <- struct{}{}
				err := download(ytdlp, tr.id, path)
				<-dl
				if err != nil {
					res[i] = evalResult{err: "unduh: " + err.Error()}
					return
				}
			}
			cpu <- struct{}{}
			res[i] = evalOne(ff, probe, path)
			<-cpu
		}()
	}
	wg.Wait()
	report(tracks, res)
}

type evalTrack struct {
	id, genre, src, title string
	want                  float64 // 0 = not labelled
}

type evalResult struct {
	err  string
	dur  float64
	app  float64 // what the room shows, 0 = not confident
	raw  float64 // folded estimate before the confidence gate
	conf float64
	took time.Duration
}

func lookTool(t *testing.T, name string) string {
	t.Helper()
	p, err := exec.LookPath(name)
	if err != nil {
		t.Fatalf("%s not installed", name)
	}
	return p
}

func loadEval(t *testing.T, path string) []evalTrack {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var out []evalTrack
	seen := map[string]bool{}
	sc := bufio.NewScanner(f)
	for n := 1; sc.Scan(); n++ {
		line := sc.Text()
		if strings.TrimSpace(line) == "" || strings.HasPrefix(line, "#") {
			continue
		}
		c := strings.Split(line, "\t")
		if len(c) != 5 {
			t.Fatalf("%s:%d: want 5 tab-separated columns, got %d", path, n, len(c))
		}
		want, err := strconv.ParseFloat(c[1], 64)
		if err != nil || want < 0 {
			t.Fatalf("%s:%d: bad bpm %q", path, n, c[1])
		}
		if seen[c[0]] {
			t.Fatalf("%s:%d: %s listed twice", path, n, c[0])
		}
		seen[c[0]] = true
		out = append(out, evalTrack{id: c[0], want: want, genre: c[2], src: c[3], title: c[4]})
	}
	if err := sc.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

// download saves the audio the server would stream (same yt-dlp format).
func download(ytdlp, id, path string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	tmp := path + ".dl"
	cmd := exec.CommandContext(ctx, ytdlp, "--no-warnings", "--ignore-config", "--no-playlist", "--quiet",
		"-f", "ba/b", "-o", tmp, "https://www.youtube.com/watch?v="+id)
	if out, err := cmd.CombinedOutput(); err != nil {
		_ = os.Remove(tmp)
		return fmt.Errorf("%v: %s", err, strings.TrimSpace(string(out)))
	}
	return os.Rename(tmp, path)
}

func evalOne(ff, probe, path string) evalResult {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	out, err := exec.CommandContext(ctx, probe, "-v", "error", "-show_entries", "format=duration",
		"-of", "default=nw=1:nk=1", path).Output()
	if err != nil {
		return evalResult{err: "ffprobe: " + err.Error()}
	}
	dur, _ := strconv.ParseFloat(strings.TrimSpace(string(out)), 64)
	f, err := os.Open(path)
	if err != nil {
		return evalResult{err: err.Error()}
	}
	start := startFor(dur)
	x, err := decode(ctx, ff, f, start)
	if err != nil {
		return evalResult{err: err.Error(), dur: dur}
	}
	t0 := time.Now()
	g, b, conf := analyze(x, start)
	return evalResult{dur: dur, app: g.BPM, raw: math.Round(b*10) / 10, conf: conf, took: time.Since(t0)}
}

// octave is the factor of want that got matches within 4%, 0 for none.
func octave(got, want float64) float64 {
	if got <= 0 || want <= 0 {
		return 0
	}
	for _, f := range []float64{1, 2, 0.5, 3, 1.0 / 3} {
		if math.Abs(got-want*f) <= 0.04*want*f {
			return f
		}
	}
	return 0
}

func verdict(got, want float64) string {
	switch f := octave(got, want); {
	case want == 0:
		return ""
	case got == 0:
		return "-"
	case f == 1:
		return "tepat"
	case f == 0:
		return "salah"
	case f == 2:
		return "oktaf x2"
	case f == 0.5:
		return "oktaf x1/2"
	case f == 3:
		return "x3"
	default:
		return "x1/3"
	}
}

func report(tracks []evalTrack, res []evalResult) {
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "\nvideoId\tlabel\tapp\tmentah\tconf\tapp vs label\tmentah vs label\tgenre\tjudul")
	order := make([]int, len(tracks))
	for i := range order {
		order[i] = i
	}
	sort.SliceStable(order, func(a, b int) bool { return tracks[order[a]].genre < tracks[order[b]].genre })

	type tally struct{ n, det, lab, app1, app2, raw1, raw2 int }
	all := tally{}
	byGenre := map[string]*tally{}
	var failed []string
	var took time.Duration
	for _, i := range order {
		tr, r := tracks[i], res[i]
		if r.err != "" {
			failed = append(failed, tr.id+" "+tr.title+": "+r.err)
			continue
		}
		took += r.took
		g := byGenre[tr.genre]
		if g == nil {
			g = &tally{}
			byGenre[tr.genre] = g
		}
		for _, s := range []*tally{&all, g} {
			s.n++
			if r.app > 0 {
				s.det++
			}
			if tr.want > 0 {
				s.lab++
				if octave(r.app, tr.want) == 1 {
					s.app1++
				}
				if octave(r.app, tr.want) != 0 {
					s.app2++
				}
				if octave(r.raw, tr.want) == 1 {
					s.raw1++
				}
				if octave(r.raw, tr.want) != 0 {
					s.raw2++
				}
			}
		}
		label := "?"
		if tr.want > 0 {
			label = strconv.FormatFloat(tr.want, 'f', -1, 64)
		}
		app := "-"
		if r.app > 0 {
			app = strconv.FormatFloat(r.app, 'f', 1, 64)
		}
		fmt.Fprintf(w, "%s\t%s\t%s\t%.1f\t%.2f\t%s\t%s\t%s\t%s\n", tr.id, label, app, r.raw, r.conf,
			verdict(r.app, tr.want), verdict(r.raw, tr.want), tr.genre, trim(tr.title, 45))
	}
	w.Flush()

	pct := func(a, b int) string {
		if b == 0 {
			return "-"
		}
		return fmt.Sprintf("%d/%d (%.0f%%)", a, b, 100*float64(a)/float64(b))
	}
	fmt.Printf("\nTerdeteksi (conf >= %.2f): %s\n", MinConfidence, pct(all.det, all.n))
	fmt.Printf("Berlabel %d lagu  app: Acc1 %s, Acc2 %s  |  mentah: Acc1 %s, Acc2 %s\n",
		all.lab, pct(all.app1, all.lab), pct(all.app2, all.lab), pct(all.raw1, all.lab), pct(all.raw2, all.lab))
	if all.n > 0 {
		fmt.Printf("Waktu analisis rata-rata: %v per lagu\n", (took / time.Duration(all.n)).Round(time.Millisecond))
	}
	gs := make([]string, 0, len(byGenre))
	for g := range byGenre {
		gs = append(gs, g)
	}
	sort.Strings(gs)
	w = tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "\ngenre\tterdeteksi\tapp Acc1\tmentah Acc1\tmentah Acc2")
	for _, g := range gs {
		s := byGenre[g]
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\n", g, pct(s.det, s.n), pct(s.app1, s.lab), pct(s.raw1, s.lab), pct(s.raw2, s.lab))
	}
	w.Flush()
	if len(failed) > 0 {
		fmt.Printf("\nGagal (%d), tidak dihitung:\n", len(failed))
		for _, f := range failed {
			fmt.Println("  " + f)
		}
	}
}

func trim(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n-1]) + "…"
}
