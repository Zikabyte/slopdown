package card

import (
	"crypto/sha256"
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/zikabyte/slopdown/internal/demo"
	"github.com/zikabyte/slopdown/internal/stats"
	"github.com/zikabyte/slopdown/internal/water"
)

var update = flag.Bool("update", false, "rewrite the golden hashes in testdata")

// demoInput is the sample the --demo flag uses, with a fixed "today" so the
// Slop Index does not drift from day to day.
func demoInput() Input {
	r := demo.Result(2026)
	period := stats.PeriodDays(r, time.Date(2026, time.December, 13, 12, 0, 0, 0, time.UTC))
	return Input{
		Result:  r,
		Slop:    stats.DefaultSlopConfig().Score(r, period),
		WaterML: water.Estimate(r.Prompts, water.DefaultMLPerPrompt),
		Demo:    true,
	}
}

func TestFormats(t *testing.T) {
	want := map[string][2]int{"instagram": {1080, 1920}, "linkedin": {1200, 627}, "x": {1600, 900}}
	if len(Formats) != len(want) {
		t.Fatalf("got %d formats, want %d", len(Formats), len(want))
	}
	for _, f := range Formats {
		if size := want[f.ID]; f.W != size[0] || f.H != size[1] {
			t.Errorf("%s is %dx%d, want %dx%d", f.ID, f.W, f.H, size[0], size[1])
		}
		if got, ok := ForKey(f.Key); !ok || got.ID != f.ID {
			t.Errorf("key %q does not find %s", f.Key, f.ID)
		}
		if got, ok := ForKey(f.Alt); !ok || got.ID != f.ID {
			t.Errorf("key %q does not find %s", f.Alt, f.ID)
		}
		if got, ok := ByID(" " + strings.ToUpper(f.ID) + " "); !ok || got.ID != f.ID {
			t.Errorf("ByID does not find %s", f.ID)
		}
	}
	if _, ok := ForKey("9"); ok {
		t.Error("key 9 should not match a format")
	}
	if _, ok := ByID("tiktok"); ok {
		t.Error("tiktok should not be a format")
	}
}

func TestRenderSizeAndSave(t *testing.T) {
	in := demoInput()
	dir := t.TempDir()
	for _, f := range Formats {
		name, err := Save(dir, in, f)
		if err != nil {
			t.Fatalf("%s: %v", f.ID, err)
		}
		if want := fmt.Sprintf("slopdown-2026-%s.png", f.ID); name != want {
			t.Errorf("file name = %q, want %q", name, want)
		}
		file, err := os.Open(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		img, err := png.Decode(file)
		file.Close()
		if err != nil {
			t.Fatalf("%s is not a valid PNG: %v", name, err)
		}
		if b := img.Bounds(); b.Dx() != f.W || b.Dy() != f.H {
			t.Errorf("%s is %dx%d, want %dx%d", name, b.Dx(), b.Dy(), f.W, f.H)
		}
	}
}

func TestSaveReportsAMissingFolder(t *testing.T) {
	_, err := Save(filepath.Join(t.TempDir(), "nope"), demoInput(), Formats[0])
	if err == nil {
		t.Error("saving into a folder that does not exist should fail")
	}
}

func TestRenderRejectsAnEmptySize(t *testing.T) {
	if _, err := Render(demoInput(), Format{ID: "none"}); err == nil {
		t.Error("a card with no size should be an error")
	}
}

// Odd data must not panic or run off the card; the layout shrinks text
// instead. The shapes mirror the datasets the slides are tested with.
func TestRenderOddData(t *testing.T) {
	extreme := stats.Result{
		Year: 2024, Hours: 99999.9, Prompts: 999999, ActiveDays: 366,
		DayPrompts:    make([]int, 366),
		FavoriteModel: "claude-opus-4-1-20250805-experimental-with-a-very-long-name", ModelShare: 0.999,
		TopLanguage: "Jupyter Notebook With A Very Long Name", LanguageShare: 0.99,
		TopWords: []stats.WordCount{
			{Word: "internationalization", Count: 99999}, {Word: "refactoringeverything", Count: 5000}, {Word: "x", Count: 1},
		},
		Apologies: 99999999, Thanks: 99999, AllCaps: 99999, LongestStreak: 366,
	}
	for i := range extreme.DayPrompts {
		extreme.DayPrompts[i] = i * 10
	}
	cases := map[string]Input{
		"empty":   {Result: stats.Result{Year: 2026}},
		"tiny":    {Result: stats.Result{Year: 2026, Hours: 0.1, Prompts: 1, ActiveDays: 1, DayPrompts: []int{1}}, Slop: stats.Slop{Score: 1, Title: "Stack Overflow User", Description: "x"}},
		"extreme": {Result: extreme, Slop: stats.Slop{Score: 100, Title: "Slop King", Description: strings.Repeat("a very long description ", 12)}, WaterML: 5e7},
		"offscale": {
			Result: stats.Result{Year: 2026},
			Slop:   stats.Slop{Score: 250, Title: "A Title That Is Far Too Long To Fit On One Line Of A Card", Description: "d"},
		},
		"negative": {Result: stats.Result{Year: 2026}, Slop: stats.Slop{Score: -5, Title: "t", Description: "d"}},
	}
	for name, in := range cases {
		for _, f := range Formats {
			img, err := Render(in, f)
			if err != nil {
				t.Errorf("%s/%s: %v", name, f.ID, err)
				continue
			}
			if b := img.Bounds(); b.Dx() != f.W || b.Dy() != f.H {
				t.Errorf("%s/%s: size %v", name, f.ID, b)
			}
		}
	}
}

func near(a, b color.Color, tol int) bool {
	ar, ag, ab, _ := a.RGBA()
	br, bg, bb, _ := b.RGBA()
	d := func(x, y uint32) int { return int(math.Abs(float64(x>>8) - float64(y>>8))) }
	return d(ar, br) <= tol && d(ag, bg) <= tol && d(ab, bb) <= tol
}

// The lit part of the gauge must end where the score says, and the rest must
// stay as the empty track.
func TestGaugeFillFollowsTheScore(t *testing.T) {
	l := tallLayout
	// at samples the middle of the ring at a position on the dial (0 at the
	// left end, 1 at the right end), in the pixel art of the gauge.
	at := func(img image.Image, pos float64) color.Color {
		const mid = gaugeR - gaugeThick/2.0
		a := math.Pi * (1 - pos)
		px := gaugeR + mid*math.Cos(a)
		py := gaugeR - 0.5 - mid*math.Sin(a)
		return img.At(int(l.gaugeLeft()+(math.Floor(px)+0.5)*l.u), int(l.gaugeTop()+(math.Floor(py)+0.5)*l.u))
	}
	for _, score := range []int{10, 30, 70, 95} {
		in := demoInput()
		in.Slop.Score = score
		img, err := Render(in, Formats[0])
		if err != nil {
			t.Fatal(err)
		}
		fill := float64(score) / 100
		if got := at(img, fill*0.5); near(got, trackColor, 12) {
			t.Errorf("score %d: the lit part is empty at half of the fill", score)
		}
		// A score near the top has no room beyond the fill to check.
		beyond := fill + 0.07
		if beyond >= 1 {
			continue
		}
		if got := at(img, beyond); !near(got, trackColor, 12) {
			r, g, b, _ := got.RGBA()
			t.Errorf("score %d: beyond the fill the track is lit: %d,%d,%d", score, r>>8, g>>8, b>>8)
		}
	}
}

// goldenHash fingerprints a card coarsely: the average color of every
// 16x16 block, with the low bits dropped. A real change to the layout moves
// it; the tiny differences between machines in anti-aliasing do not.
func goldenHash(img image.Image) string {
	const block = 16
	b := img.Bounds()
	h := sha256.New()
	for y := b.Min.Y; y < b.Max.Y; y += block {
		for x := b.Min.X; x < b.Max.X; x += block {
			var r, g, bl, n uint32
			for yy := y; yy < min(y+block, b.Max.Y); yy++ {
				for xx := x; xx < min(x+block, b.Max.X); xx++ {
					pr, pg, pb, _ := img.At(xx, yy).RGBA()
					r, g, bl, n = r+pr>>8, g+pg>>8, bl+pb>>8, n+1
				}
			}
			h.Write([]byte{byte(r / n >> 5), byte(g / n >> 5), byte(bl / n >> 5)})
		}
	}
	return fmt.Sprintf("%x", h.Sum(nil))
}

func TestGoldenCards(t *testing.T) {
	in := demoInput()
	for _, f := range Formats {
		img, err := Render(in, f)
		if err != nil {
			t.Fatal(err)
		}
		got := goldenHash(img)
		path := filepath.Join("testdata", "demo_"+f.ID+".sha256")
		if *update {
			if err := os.MkdirAll("testdata", 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, []byte(got+"\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			continue
		}
		want, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("%v (run go test ./internal/card -update to create it)", err)
		}
		if strings.TrimSpace(string(want)) != got {
			t.Errorf("the %s card changed; look at it and run go test ./internal/card -update", f.ID)
		}
	}
}

// Every row of a sprite must be as wide as the first, or the picture would
// come out lopsided.
func TestSpritesAreRectangles(t *testing.T) {
	sprites := map[string]sprite{
		"hourglass": hourglassSprite(), "clawd": clawdSprite(), "terminal": terminalSprite(codexColor),
		"unknown": unknownSprite(), "bubble": bubbleSprite(), "sorry": sorrySprite(),
		"thanks": thanksSprite(), "caps": capsSprite(),
		"go": languageSprite("Go"), "badge": languageSprite("Zig"), "no such language": languageSprite("Brainfuck"),
		"glass empty": glassSprite(0), "glass low": glassSprite(0.05), "glass half": glassSprite(0.5), "glass full": glassSprite(1), "glass over": glassSprite(40),
	}
	for name, s := range sprites {
		for i, row := range s.rows {
			if len([]rune(row)) != s.cols() {
				t.Errorf("%s: row %d is %d wide, want %d", name, i, len([]rune(row)), s.cols())
			}
			for _, ch := range row {
				if _, ok := s.colors[ch]; !ok && ch != '.' {
					t.Errorf("%s: row %d uses %q, which has no color", name, i, ch)
				}
			}
		}
	}
}

func TestModelSpriteFollowsTheFamily(t *testing.T) {
	got := modelSprite("claude")
	if got.cols() != 18 || len(got.rows) != 6 {
		t.Errorf("the Claude Code mascot is %dx%d pixels, want 18x6", got.cols(), len(got.rows))
	}
	// A terminal cell is twice as tall as wide, so 9x3 cells are 3:2 on the
	// screen. Square pixels would make it 3:1, which is the stretched look.
	px := got.scale(1000, 1000)
	if w, h := float64(got.cols())*px, float64(len(got.rows))*px*got.ratio(); math.Abs(w/h-1.5) > 0.01 {
		t.Errorf("the mascot is %.2f times wider than tall, want 1.5", w/h)
	}
	if modelSprite("codex").rows[0] == modelSprite("").rows[0] && modelSprite("codex").rows[3] == modelSprite("").rows[3] {
		t.Error("Codex and unknown models should not share a picture")
	}
}
