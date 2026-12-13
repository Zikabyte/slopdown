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

	welcomeCreditLead = "Vibed by "
	welcomeAuthor     = "Zikabyte"
	welcomeCredit     = welcomeCreditLead + welcomeAuthor
)

var welcomePalette = Palette{
	BG:     hex("#000A03"),
	FG:     hex("#B6FFC4"),
	Dim:    hex("#2E8B45"),
	Accent: hex("#00FF41"),
}

var (
	welcomeHead   = hex("#E6FFEA") // the bright head of a rain drop
	welcomeLight  = hex("#7CFF9C")
	welcomeNo     = hex("#FF5C6C")
	welcomeShadow = hex("#0B6B24")
)

func (welcomeSlide) Name() string            { return "welcome" }
func (welcomeSlide) Palette(Data) Palette    { return welcomePalette }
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
)

// Heights of the finished layout: wordmark with shadow, slogan, two lines of
// explanation, year, the agent box, the hint and the credit.
const (
	wordH        = digitH + 1
	boxH         = 5
	welcomeFixed = wordH + 1 + 2 + 1 + boxH + 1 + 1
	welcomeGaps  = 6
)

var bootLog = []string{
	"slopdown",
	"[ OK ] opening the logs",
	"[ OK ] counting your prompts",
	`[ OK ] counting your "please"s`,
	"[ OK ] preparing the verdict",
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

	// The finished layout needs 17 rows plus up to six gaps. On a short
	// terminal the higher-numbered gaps go first.
	//
	// The last row stays empty, so the credit never touches the progress dots.
	h := f.H - 1
	budget := min(welcomeGaps, max(0, h-welcomeFixed))
	gap := func(i int) int {
		if budget > i {
			return 1
		}
		return 0
	}
	y := max(0, (h-welcomeFixed-budget)/2)

	drawWordmark(c, p, t, y)
	y += wordH + gap(0)

	// Slogan, typed in place so it does not drift.
	slogan := []rune(welcomeSlogan)
	n := int(clamp01((t-wDecodeEnd)/(wSloganEnd-wDecodeEnd)) * float64(len(slogan)))
	c.text((f.W-len(slogan))/2, y, string(slogan[:n]), p.Accent, true)
	y += 1 + gap(2)

	if t >= wSloganEnd {
		c.centered(y, welcomeLine1, p.FG, false)
		c.centered(y+1, welcomeLine2, p.Dim, false)
	}
	y += 2 + gap(5)

	if t >= wSloganEnd {
		c.centered(y, yearBadge(f.Data), welcomeLight, true)
	}
	y += 1 + gap(1)

	if t >= wListHead {
		drawAgentBox(c, p, f, y)
	}
	y += boxH + gap(4)

	if t >= 1 {
		c.centered(y, "press → to start", p.Dim, false)
	}

	// The credit is the last row of the layout, a gap under the hint when
	// there is room, once the explanation is there.
	y += 1 + gap(3)
	if row := max(y, h-1); t >= wSloganEnd && row < h {
		drawCredit(c, p, row)
	}
	return c.render(p)
}

// drawCredit writes "Vibed by Zikabyte" in the middle of row y.
func drawCredit(c *canvas, p Palette, y int) {
	x := (c.w - len([]rune(welcomeCredit))) / 2
	c.text(x, y, welcomeCredit, p.Dim, false)
	c.text(x+len([]rune(welcomeCreditLead)), y, welcomeAuthor, p.Accent, true)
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

// drawWordmark decodes SLOPDOWN out of noise from left to right. Letters get
// a vertical gradient and a dark drop shadow one cell down and to the right.
func drawWordmark(c *canvas, p Palette, t float64, y int) {
	rows := wordRows("SLOPDOWN")
	width := len([]rune(rows[0]))
	x0 := (c.w - width - 1) / 2 // one more column for the shadow
	colors := gradient(digitH, hex("#B6FFC4"), hex("#00C62E"))
	frame := int(t * 40)
	span := (wDecodeEnd - wLogEnd) * 0.8
	grid := make([][]rune, digitH)
	for r := range rows {
		grid[r] = []rune(rows[r])
	}
	filled := func(r, col int) bool {
		return r >= 0 && r < digitH && col >= 0 && col < width && grid[r][col] != ' '
	}
	for r := 0; r < wordH; r++ {
		for col := 0; col <= width; col++ {
			resolved := t >= wLogEnd+float64(col)/float64(width+1)*span+(wDecodeEnd-wLogEnd)*0.2
			switch {
			case filled(r, col) && resolved:
				c.set(x0+col, y+r, '█', colors[r], true)
			case filled(r, col):
				glyph := rune(rainGlyphs[hash(col, r, frame)%uint32(len(rainGlyphs))])
				c.set(x0+col, y+r, glyph, p.Dim, false)
			case resolved && filled(r-1, col-1):
				c.set(x0+col, y+r, '░', welcomeShadow, false)
			}
		}
	}
}

func yearBadge(d Data) string {
	if d.Demo {
		return fmt.Sprintf("[ %d · demo data ]", d.Result.Year)
	}
	return fmt.Sprintf("[ %d ]", d.Result.Year)
}

// drawAgentBox draws a framed list of the agents: one card per agent side by
// side, each with its icon, a mark with the name and the prompt count. A card
// first spins, then shows its result.
func drawAgentBox(c *canvas, p Palette, f Frame, y int) {
	agents := f.Data.Agents
	type card struct {
		name, line2 string
		mark        rune
		markColor   color.Color
		textColor   color.Color
		w           int
	}
	const gap, pad = 4, 2
	cards := make([]card, len(agents))
	inner := -gap
	for i, a := range agents {
		cd := card{name: a.Name}
		if a.Prompts > 0 {
			cd.mark, cd.markColor, cd.textColor, cd.line2 = '✓', p.Accent, p.FG, promptCount(a.Prompts)
		} else {
			cd.mark, cd.markColor, cd.textColor, cd.line2 = '✗', welcomeNo, p.Dim, "not found"
		}
		cd.w = iconW + 4 + max(len([]rune(cd.name)), len([]rune(cd.line2)))
		cards[i] = cd
		inner += cd.w + gap
	}

	title := "Detected on this machine"
	if f.Data.Demo {
		title = "Sample agents"
	}
	boxW := max(inner, len([]rune(title))+3) + 2*pad + 2
	bx := (c.w - boxW) / 2
	c.text(bx, y, "╭─ ", p.Dim, false)
	c.text(bx+3, y, title, p.FG, true)
	line := " "
	for i := 0; i < boxW-len([]rune(title))-5; i++ {
		line += "─"
	}
	c.text(bx+3+len([]rune(title)), y, line+"╮", p.Dim, false)
	for r := 1; r <= 3; r++ {
		c.set(bx, y+r, '│', p.Dim, false)
		c.set(bx+boxW-1, y+r, '│', p.Dim, false)
	}
	bottom := "╰"
	for i := 0; i < boxW-2; i++ {
		bottom += "─"
	}
	c.text(bx, y+4, bottom+"╯", p.Dim, false)

	x := bx + 1 + pad + (boxW-2-2*pad-inner)/2
	spinner := []rune(`|/-\`)
	for i, cd := range cards {
		start := wCardStart + float64(i)*wCardStep
		if f.T >= start {
			a := agents[i]
			done := f.T >= start+wCardSpinner
			c.drawIcon(x, y+1, a.ID, done && a.Prompts > 0, p.Dim)
			tx := x + iconW + 2
			if !done {
				c.set(tx, y+2, spinner[int(f.T*40)%len(spinner)], p.Accent, false)
				c.text(tx+2, y+2, cd.name, p.Dim, false)
			} else {
				c.set(tx, y+2, cd.mark, cd.markColor, true)
				c.text(tx+2, y+2, cd.name, cd.textColor, false)
				c.text(tx+2, y+3, cd.line2, p.Dim, false)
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
