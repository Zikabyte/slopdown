package ui

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/zikabyte/slopdown/internal/demo"
	"github.com/zikabyte/slopdown/internal/stats"
	"github.com/zikabyte/slopdown/internal/water"
)

var update = flag.Bool("update", false, "rewrite the golden frames in testdata")

// testData is the same sample the --demo flag shows, with a fixed "today" so
// the Slop Index does not drift from day to day.
func testData() Data {
	r := demo.Result(2026)
	period := stats.PeriodDays(r, time.Date(2026, time.December, 13, 12, 0, 0, 0, time.UTC))
	d := NewData(r, stats.DefaultSlopConfig(), water.DefaultMLPerPrompt, period)
	d.Demo = true
	d.Agents = []AgentStatus{{ID: "claude", Name: "Claude Code", Prompts: 930}, {ID: "codex", Name: "Codex", Prompts: 399}}
	return d
}

var frameSizes = [][2]int{{80, 24}, {100, 30}, {120, 40}, {MinWidth, MinHeight}}

// days builds a DayPrompts slice for a year with n prompts on every step-th day.
func days(year, step, n int) []int {
	total := 365
	if year%4 == 0 {
		total = 366
	}
	out := make([]int, total)
	for i := 0; i < total; i += step {
		out[i] = n
	}
	return out
}

// testDatasets are the shapes of data the slides must survive: the demo, an
// empty year, a tiny one, an extreme one and one shaped like a typical real
// user. All are synthetic.
func testDatasets() map[string]Data {
	cfg := stats.DefaultSlopConfig()
	today := time.Date(2026, time.December, 13, 12, 0, 0, 0, time.UTC)
	both := []AgentStatus{{ID: "claude", Name: "Claude Code", Prompts: 1}, {ID: "codex", Name: "Codex"}}

	empty := NewData(stats.Result{Year: 2026, BusiestHour: -1}, cfg, water.DefaultMLPerPrompt, 347)
	empty.Agents = []AgentStatus{{ID: "claude", Name: "Claude Code"}, {ID: "codex", Name: "Codex"}}

	tiny := stats.Result{
		Year: 2026, Hours: 0.1, DayPrompts: days(2026, 1000, 1), Prompts: 1, ActiveDays: 1,
		FavoriteModel: "model-x", ModelShare: 1, TopModels: []stats.ModelShare{{Name: "model-x", Share: 1}},
		Assistants: 1, Sessions: 1, BusiestHour: -1, LongestStreak: 1,
	}
	tinyData := NewData(tiny, cfg, water.DefaultMLPerPrompt, stats.PeriodDays(tiny, today))
	tinyData.Agents = both

	extreme := stats.Result{
		Year: 2024, Hours: 99999.9, DayPrompts: days(2024, 1, 4000), Prompts: 999999, ActiveDays: 366,
		FavoriteModel: "claude-opus-4-1-20250805-experimental-with-a-very-long-name", ModelShare: 0.999,
		TopModels: []stats.ModelShare{
			{Name: "claude-opus-4-1-20250805-experimental-with-a-very-long-name", Share: 0.999},
			{Name: "gpt-5.5-codex-max-preview", Share: 0.0005},
			{Name: "some-unknown-model", Share: 0.0005},
		},
		Assistants: 9999999, TopLanguage: "Brainfuck", LanguageShare: 1, LanguageEdits: 1234567,
		TopLanguages: []stats.LanguageShare{
			{Name: "Brainfuck", Share: 0.9999}, {Name: "Jupyter Notebook With A Very Long Name", Share: 0.00005}, {Name: "R", Share: 0.00005},
		},
		TopWords: []stats.WordCount{
			{Word: "internationalization", Count: 99999}, {Word: "refactoringeverything", Count: 5000}, {Word: "x", Count: 1},
		},
		Sessions: 100, LateNightSessions: 100, BusiestHour: 3,
		Apologies: 99999, Thanks: 99999, AllCaps: 99999, LongestStreak: 366, ShortPrompts: 999999,
	}
	for h := range extreme.HourPrompts {
		extreme.HourPrompts[h] = 1000 * (h + 1)
	}
	extremeData := NewData(extreme, cfg, 50, stats.PeriodDays(extreme, today))
	extremeData.Agents = both
	extremeData.Agents[0].Prompts = 999999

	typical := stats.Result{
		Year: 2026, Hours: 65.1, DayPrompts: days(2026, 11, 14), Prompts: 490, ActiveDays: 32,
		FavoriteModel: "claude-sonnet-5", ModelShare: 0.75,
		TopModels:  []stats.ModelShare{{Name: "claude-sonnet-5", Share: 0.75}},
		Assistants: 6000, TopLanguage: "Dart", LanguageShare: 0.48, LanguageEdits: 1047,
		TopLanguages: []stats.LanguageShare{{Name: "Dart", Share: 0.48}, {Name: "Python", Share: 0.51}},
		TopWords:     []stats.WordCount{{Word: "analyze", Count: 234}, {Word: "provider", Count: 193}},
		Sessions:     20, LateNightSessions: 3, BusiestHour: 10,
		Apologies: 5, AllCaps: 15, LongestStreak: 6, ShortPrompts: 40,
	}
	typical.HourPrompts[10] = 60
	typical.HourPrompts[14] = 20
	typicalData := NewData(typical, cfg, water.DefaultMLPerPrompt, stats.PeriodDays(typical, today))
	typicalData.Agents = []AgentStatus{{ID: "claude", Name: "Claude Code", Prompts: 420}, {ID: "codex", Name: "Codex", Prompts: 70}}

	return map[string]Data{
		"demo": testData(), "empty": empty, "tiny": tinyData, "extreme": extremeData, "typical": typicalData,
	}
}

// Every slide, with every kind of data, at every animation step and size,
// must fill the frame exactly: no line wider than the terminal and no
// missing lines, and no panic on odd numbers.
func TestSlidesFillTheFrame(t *testing.T) {
	slides := Deck()
	for dname, d := range testDatasets() {
		for i, s := range slides {
			for _, sz := range frameSizes {
				for _, at := range []float64{0, 0.1, 0.25, 0.5, 0.75, 0.9, 1} {
					name := fmt.Sprintf("%s/%s/%dx%d/t=%v", dname, s.Name(), sz[0], sz[1], at)
					out := Plain(RenderFrame(slides, d, i, sz[0], sz[1], at))
					lines := strings.Split(out, "\n")
					if len(lines) != sz[1] {
						t.Errorf("%s: %d lines, want %d", name, len(lines), sz[1])
					}
					for n, l := range lines {
						if w := len([]rune(l)); w != sz[0] {
							t.Errorf("%s: line %d is %d cells wide, want %d", name, n, w, sz[0])
							break
						}
					}
				}
			}
		}
	}
}

// The background must be continuous: a character drawn with no color active
// would show the terminal's own background as a hole in the picture.
func TestSlidesPaintEveryCell(t *testing.T) {
	slides := Deck()
	for dname, d := range testDatasets() {
		for i, s := range slides {
			for _, at := range []float64{0.3, 1} {
				out := RenderFrame(slides, d, i, 80, 24, at)
				for n, l := range strings.Split(out, "\n") {
					if x := unstyledCell(l); x >= 0 {
						t.Errorf("%s/%s t=%v: line %d has a cell with no color at byte %d", dname, s.Name(), at, n, x)
						break
					}
				}
			}
		}
	}
}

// unstyledCell returns the byte offset of the first visible character that is
// drawn while no SGR style is active, or -1.
func unstyledCell(l string) int {
	active := false
	for i := 0; i < len(l); i++ {
		if l[i] != 0x1b {
			if !active {
				return i
			}
			continue
		}
		j := i + 2 // skip ESC [
		for j < len(l) && l[j] != 'm' {
			j++
		}
		params := l[i+2 : j]
		active = params != "" && params != "0"
		i = j
	}
	return -1
}

// Golden frames let a reviewer read each slide in the pull request.
func TestGoldenFrames(t *testing.T) {
	d := testData()
	slides := Deck()
	for i, s := range slides {
		for _, at := range []float64{0.3, 0.6, 1} {
			out := Plain(RenderFrame(slides, d, i, 80, 24, at)) + "\n"
			path := filepath.Join("testdata", fmt.Sprintf("%02d_%s_t%03d.golden", i+1, s.Name(), int(at*100)))
			if *update {
				if err := os.MkdirAll("testdata", 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, []byte(out), 0o644); err != nil {
					t.Fatal(err)
				}
				continue
			}
			want, err := os.ReadFile(path)
			if err != nil {
				t.Fatalf("%v (run go test ./internal/ui -update)", err)
			}
			if strings.ReplaceAll(string(want), "\r\n", "\n") != out {
				t.Errorf("%s changed; review it and run go test ./internal/ui -update", path)
			}
		}
	}
}

// Slide 4 shows the runners-up when the terminal is tall enough and keeps just
// the winner on a short one or when there is only one language.
func TestLanguageSlideShowsTheRunnersUp(t *testing.T) {
	slides := Deck()
	idx := -1
	for i, sl := range slides {
		if sl.Name() == "language" {
			idx = i
		}
	}
	if idx < 0 {
		t.Fatal("no language slide in the deck")
	}
	d := testData()
	tall := Plain(RenderFrame(slides, d, idx, 80, 24, 1))
	for _, want := range []string{"#2", "#3", "Go", "Python", "31% of edits", "14% of edits"} {
		if !strings.Contains(tall, want) {
			t.Errorf("80x24: missing %q", want)
		}
	}
	short := Plain(RenderFrame(slides, d, idx, 80, 16, 1))
	if strings.Contains(short, "#2") {
		t.Error("80x16: the runners-up should be dropped on a short terminal")
	}
	d.Result.TopLanguages = d.Result.TopLanguages[:1]
	if alone := Plain(RenderFrame(slides, d, idx, 80, 24, 1)); strings.Contains(alone, "#2") {
		t.Error("one language: there is no runner-up to show")
	}
}

// The welcome slide credits the author once the explanation is on screen, at
// every size, and not during the boot log.
func TestWelcomeCreditsTheAuthor(t *testing.T) {
	slides := Deck()
	for _, sz := range frameSizes {
		done := Plain(RenderFrame(slides, testData(), 0, sz[0], sz[1], 1))
		if !strings.Contains(done, "Vibed by Zikabyte") {
			t.Errorf("%dx%d: the credit is missing from the finished welcome slide", sz[0], sz[1])
		}
		boot := Plain(RenderFrame(slides, testData(), 0, sz[0], sz[1], 0.3))
		if strings.Contains(boot, "Vibed by") {
			t.Errorf("%dx%d: the credit should wait for the explanation", sz[0], sz[1])
		}
	}
}

func TestOutroShowsTheStatusAndTheNextYear(t *testing.T) {
	d := testData()
	d.Status = "Saved slopdown-2026-x.png"
	slides := Deck()
	out := Plain(RenderFrame(slides, d, len(slides)-1, 80, 24, 1))
	if !strings.Contains(out, "Saved slopdown-2026-x.png") {
		t.Error("the status line is missing")
	}
	for _, want := range []string{"[1] Instagram", "[2] LinkedIn", "[3] X", "1080×1920", "S T A Y   T U N E D"} {
		if !strings.Contains(out, want) {
			t.Errorf("closing slide is missing %q", want)
		}
	}
}
