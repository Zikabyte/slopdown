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
	period := stats.PeriodDays(2026, time.Date(2026, time.December, 13, 12, 0, 0, 0, time.UTC))
	d := NewData(r, stats.DefaultSlopConfig(), water.DefaultMLPerPrompt, period)
	d.Demo = true
	d.Agents = []AgentStatus{{ID: "claude", Name: "Claude Code", Prompts: 930}, {ID: "codex", Name: "Codex", Prompts: 399}}
	return d
}

var frameSizes = [][2]int{{80, 24}, {100, 30}, {120, 40}, {MinWidth, MinHeight}}

// Every slide, at every animation step and size, must fill the frame exactly:
// no line wider than the terminal and no missing lines.
func TestSlidesFillTheFrame(t *testing.T) {
	d := testData()
	slides := Deck()
	for i, s := range slides {
		for _, sz := range frameSizes {
			for _, at := range []float64{0, 0.25, 0.5, 0.75, 1} {
				name := fmt.Sprintf("%s/%dx%d/t=%v", s.Name(), sz[0], sz[1], at)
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

// The background must be continuous: a character drawn with no color active
// would show the terminal's own background as a hole in the picture.
func TestSlidesPaintEveryCell(t *testing.T) {
	d := testData()
	slides := Deck()
	for i, s := range slides {
		out := RenderFrame(slides, d, i, 80, 24, 1)
		for n, l := range strings.Split(out, "\n") {
			if at := unstyledCell(l); at >= 0 {
				t.Errorf("%s: line %d has a cell with no color at byte %d", s.Name(), n, at)
				break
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
