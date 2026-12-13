package ui

import (
	"fmt"
	"strings"
	"time"
)

// Slide 0: a boot screen. The wordmark sweeps in, then the checklist of
// agents ticks off one by one. It is not one of the nine recap slides and
// does not go on the share card.
type welcomeSlide struct{}

const (
	welcomeSlogan = "Your vibe coding year, unwrapped."
	welcomeLine1  = "Reads your local AI coding logs and turns them into a recap."
	welcomeLine2  = "Nothing leaves your computer."
)

var welcomePalette = Palette{
	BG:     hex("#0D0B14"),
	FG:     hex("#E9E4F5"),
	Dim:    hex("#7C7396"),
	Accent: hex("#FF4FD8"),
}

var (
	welcomeCyan = hex("#29E3F5")
	welcomeOK   = hex("#5CF2A8")
	welcomeNo   = hex("#FF6B81")
)

func (welcomeSlide) Name() string            { return "welcome" }
func (welcomeSlide) Palette() Palette        { return welcomePalette }
func (welcomeSlide) Duration() time.Duration { return 1600 * time.Millisecond }

// Phases of the entrance, as shares of the animation.
const (
	welcomeWordEnd   = 0.35 // wordmark finished sweeping in
	welcomeSloganEnd = 0.55 // slogan finished typing
	welcomeListStart = 0.62 // first checklist row starts
	welcomeListStep  = 0.12 // gap between checklist rows
	welcomeListWait  = 0.08 // how long a row shows "…" before its result
)

func (welcomeSlide) Body(f Frame) string {
	p := welcomePalette
	t := f.T

	lines := []line{}
	lines = append(lines, wordmark(p, t)...)
	lines = append(lines, p.Blank(1))

	// Slogan, typed out.
	slogan := []rune(welcomeSlogan)
	n := int(clamp01((t-welcomeWordEnd)/(welcomeSloganEnd-welcomeWordEnd)) * float64(len(slogan)))
	// Padded to its full width so the half-typed slogan does not drift.
	lines = append(lines, p.padTo(p.In(welcomeCyan).Bold(true).Render(string(slogan[:n])), len(slogan)))
	lines = append(lines, p.Blank(1))

	// Explanation and year appear together after the slogan.
	if t >= welcomeSloganEnd {
		lines = append(lines, p.Text().Render(welcomeLine1), p.Muted().Render(welcomeLine2))
	} else {
		lines = append(lines, p.Blank(1), p.Blank(1))
	}
	lines = append(lines, p.Blank(1))
	if t >= welcomeSloganEnd {
		lines = append(lines, p.Accented().Bold(true).Render(yearBadge(f.Data)))
	} else {
		lines = append(lines, p.Blank(1))
	}
	lines = append(lines, p.Blank(1))

	lines = append(lines, checklist(p, f)...)
	lines = append(lines, p.Blank(1))

	if t >= 1 {
		lines = append(lines, p.Muted().Render("press → to start"))
	} else {
		lines = append(lines, p.Blank(1))
	}
	return p.stack(lines)
}

// wordmark sweeps in from the left; the column at the edge is bright.
func wordmark(p Palette, t float64) []line {
	rows := wordRows("SLOPDOWN")
	width := len([]rune(rows[0]))
	colors := gradient(width, p.Accent, welcomeCyan)
	reveal := int(clamp01(t/welcomeWordEnd) * float64(width+1))

	out := make([]line, digitH)
	for r := range rows {
		var s string
		for c, ch := range []rune(rows[r]) {
			switch {
			case ch == ' ' || c > reveal:
				s += p.Blank(1)
			case c == reveal && t < welcomeWordEnd:
				s += p.Text().Render(string(ch))
			default:
				s += p.In(colors[c]).Render(string(ch))
			}
		}
		out[r] = s
	}
	return out
}

func yearBadge(d Data) string {
	if d.Demo {
		return fmt.Sprintf("[ %d · demo data ]", d.Result.Year)
	}
	return fmt.Sprintf("[ %d ]", d.Result.Year)
}

// checklist shows which agents were found. Each row first shows "…" and then
// its result, so the screen looks like it is scanning.
func checklist(p Palette, f Frame) []line {
	head := "Detected on this machine"
	if f.Data.Demo {
		head = "Sample agents"
	}
	out := []line{p.Muted().Render(head)}

	width := 0
	for _, a := range f.Data.Agents {
		width = max(width, len([]rune(a.Name)))
	}
	for i, a := range f.Data.Agents {
		start := welcomeListStart + float64(i)*welcomeListStep
		name := a.Name + spaces(width-len([]rune(a.Name)))
		switch {
		case f.T < start:
			out = append(out, p.Blank(1))
		case f.T < start+welcomeListWait:
			out = append(out, p.Muted().Render("…  "+name))
		case a.Prompts > 0:
			out = append(out, p.In(welcomeOK).Bold(true).Render("✓")+p.Blank(2)+p.Text().Render(name)+p.Blank(3)+p.Muted().Render(promptCount(a.Prompts)))
		default:
			out = append(out, p.In(welcomeNo).Bold(true).Render("✗")+p.Blank(2)+p.Muted().Render(name)+p.Blank(3)+p.Muted().Render("not found"))
		}
	}
	// Rows share one width so the marks and names line up when centered.
	w := blockWidth(out[1:])
	for i := 1; i < len(out); i++ {
		out[i] = p.padTo(out[i], w)
	}
	return out
}

func promptCount(n int) string {
	if n == 1 {
		return "1 prompt"
	}
	return comma(n) + " prompts"
}

// comma writes n with thousands separators.
func comma(n int) string {
	s := itoa(n)
	var b strings.Builder
	for i, ch := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteRune(ch)
	}
	return b.String()
}
