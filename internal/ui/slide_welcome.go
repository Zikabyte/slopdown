package ui

import (
	"fmt"
	"image/color"
	"time"
)

// Slide 0: a Matrix-style boot screen. Digital rain falls, a short boot log
// types out, then the wordmark decodes out of noise and the checklist of
// agents ticks off. It is not one of the nine recap slides and does not go
// on the share card.
type welcomeSlide struct{}

const (
	welcomeSlogan = "Your vibe coding year, unwrapped."
	welcomeLine1  = "Reads your local AI coding logs and turns them into a recap."
	welcomeLine2  = "Nothing leaves your computer."
)

var welcomePalette = Palette{
	BG:     hex("#000A03"),
	FG:     hex("#B6FFC4"),
	Dim:    hex("#2E8B45"),
	Accent: hex("#00FF41"),
}

var (
	welcomeHead  = hex("#E6FFEA") // the bright head of a rain drop
	welcomeLight = hex("#7CFF9C")
	welcomeNo    = hex("#FF5C6C")
)

func (welcomeSlide) Name() string            { return "welcome" }
func (welcomeSlide) Palette() Palette        { return welcomePalette }
func (welcomeSlide) Duration() time.Duration { return 3200 * time.Millisecond }

// Phases of the entrance, as shares of the animation.
const (
	wRainFade    = 0.45 // rain has died out by here
	wLogStart    = 0.16 // first boot log line starts typing
	wLogStep     = 0.06 // gap between boot log lines
	wLogEnd      = 0.52 // the screen clears and the welcome begins
	wDecodeEnd   = 0.70 // wordmark fully decoded
	wSloganEnd   = 0.80 // slogan fully typed
	wListHead    = 0.82 // checklist heading appears
	wCardStart   = 0.84 // first agent card starts
	wCardStep    = 0.05 // gap between agent cards
	wCardSpinner = 0.05 // how long a card spins before its result
	welcomeRows  = 19   // height of the finished layout
)

var bootLog = []string{
	"slopdown // boot sequence",
	"[ OK ] local logs only, read-only",
	"[ OK ] network: none",
	"[ OK ] reading agent folders",
	"[ OK ] warming up the roast engine",
}

var rainTrail = gradient(6, hex("#00FF41"), hex("#06400F"))

func (welcomeSlide) Body(f Frame) string {
	p := welcomePalette
	c := newCanvas(f.W, f.H)
	t := f.T

	if t < wLogEnd {
		if t < wRainFade {
			density := 0.75
			if t > 0.15 {
				density = 0.75 * (wRainFade - t) / (wRainFade - 0.15)
			}
			c.rain(t, density, welcomeHead, rainTrail)
		}
		drawBootLog(c, p, t)
		return c.render(p)
	}

	top := max(0, (f.H-welcomeRows)/2)
	y := top
	drawWordmark(c, p, t, y)
	y += digitH + 1

	// Slogan, typed in place so it does not drift.
	slogan := []rune(welcomeSlogan)
	n := int(clamp01((t-wDecodeEnd)/(wSloganEnd-wDecodeEnd)) * float64(len(slogan)))
	c.text((f.W-len(slogan))/2, y, string(slogan[:n]), p.Accent, true)
	y += 2

	if t >= wSloganEnd {
		c.centered(y, welcomeLine1, p.FG, false)
		c.centered(y+1, welcomeLine2, p.Dim, false)
		c.centered(y+3, yearBadge(f.Data), welcomeLight, true)
	}
	y += 5

	if t >= wListHead {
		head := "Detected on this machine"
		if f.Data.Demo {
			head = "Sample agents"
		}
		c.centered(y, head, p.Dim, false)
	}
	drawCards(c, p, f, y+1)
	y += 1 + 3 + 1

	if t >= 1 {
		c.centered(y, "press → to start", p.Dim, false)
	}
	return c.render(p)
}

// drawBootLog types the boot lines in the middle of the screen, over the
// rain, on a cleared box so the text stays readable.
func drawBootLog(c *canvas, p Palette, t float64) {
	width := 0
	for _, l := range bootLog {
		width = max(width, len([]rune(l)))
	}
	x := (c.w - width) / 2
	y := (c.h - len(bootLog)) / 2
	started := t >= wLogStart
	if started {
		c.clear(x-2, y-1, width+4, len(bootLog)+2)
	}
	lastTyped := -1
	for i, l := range bootLog {
		start := wLogStart + float64(i)*wLogStep
		if t < start {
			break
		}
		runes := []rune(l)
		n := int(clamp01((t-start)/wLogStep) * float64(len(runes)))
		lastTyped = i
		fg := p.Dim
		if i == 0 {
			fg = p.FG
		}
		c.text(x, y+i, string(runes[:n]), fg, i == 0)
		// "OK" lights up once it has been typed.
		if i > 0 && n >= 6 {
			c.text(x+2, y+i, "OK", p.Accent, true)
		}
	}
	// A blinking cursor after the last line that has started.
	if lastTyped >= 0 && int(t*30)%2 == 0 {
		n := len([]rune(bootLog[lastTyped]))
		start := wLogStart + float64(lastTyped)*wLogStep
		typed := int(clamp01((t-start)/wLogStep) * float64(n))
		c.set(x+typed, y+lastTyped, '█', p.Accent, false)
	}
}

// drawWordmark decodes SLOPDOWN out of noise from left to right.
func drawWordmark(c *canvas, p Palette, t float64, y int) {
	rows := wordRows("SLOPDOWN")
	width := len([]rune(rows[0]))
	x0 := (c.w - width) / 2
	colors := gradient(width, hex("#00C62E"), welcomeLight)
	frame := int(t * 40)
	span := (wDecodeEnd - wLogEnd) * 0.8
	for r := range rows {
		for col, ch := range []rune(rows[r]) {
			if ch == ' ' {
				continue
			}
			resolveAt := wLogEnd + float64(col)/float64(width)*span
			if t >= resolveAt+(wDecodeEnd-wLogEnd)*0.2 {
				c.set(x0+col, y+r, '█', colors[col], true)
				continue
			}
			glyph := rune(rainGlyphs[hash(col, r, frame)%uint32(len(rainGlyphs))])
			c.set(x0+col, y+r, glyph, p.Dim, false)
		}
	}
}

func yearBadge(d Data) string {
	if d.Demo {
		return fmt.Sprintf("[ %d · demo data ]", d.Result.Year)
	}
	return fmt.Sprintf("[ %d ]", d.Result.Year)
}

// drawCards draws one card per agent side by side: the icon, then a mark with
// the name and the prompt count. Each card first spins, then shows its result.
func drawCards(c *canvas, p Palette, f Frame, y int) {
	agents := f.Data.Agents
	if len(agents) == 0 {
		return
	}
	type card struct {
		name, line2 string
		mark        rune
		markColor   color.Color
		textColor   color.Color
		w           int
	}
	const gap = 6
	cards := make([]card, len(agents))
	total := -gap
	for i, a := range agents {
		cd := card{name: a.Name}
		if a.Prompts > 0 {
			cd.mark, cd.markColor, cd.textColor, cd.line2 = '✓', p.Accent, p.FG, promptCount(a.Prompts)
		} else {
			cd.mark, cd.markColor, cd.textColor, cd.line2 = '✗', welcomeNo, p.Dim, "not found"
		}
		cd.w = iconW + 2 + max(len([]rune(cd.name))+2, len([]rune(cd.line2))+2)
		cards[i] = cd
		total += cd.w + gap
	}
	x := (c.w - total) / 2
	spinner := []rune(`|/-\`)
	for i, cd := range cards {
		start := wCardStart + float64(i)*wCardStep
		if f.T >= start {
			a := agents[i]
			done := f.T >= start+wCardSpinner
			c.drawIcon(x, y, a.ID, done && a.Prompts > 0, p.Dim)
			tx := x + iconW + 2
			if !done {
				c.set(tx, y+1, spinner[int(f.T*40)%len(spinner)], p.Accent, false)
				c.text(tx+2, y+1, cd.name, p.Dim, false)
			} else {
				c.set(tx, y+1, cd.mark, cd.markColor, true)
				c.text(tx+2, y+1, cd.name, cd.textColor, false)
				c.text(tx+2, y+2, cd.line2, p.Dim, false)
			}
		}
		x += cd.w + gap
	}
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
	out := make([]byte, 0, len(s)+len(s)/3)
	for i := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			out = append(out, ',')
		}
		out = append(out, s[i])
	}
	return string(out)
}
