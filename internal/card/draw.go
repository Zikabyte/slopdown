package card

import (
	"fmt"
	"image/color"
	"math"
	"sort"
	"strings"
	"time"

	"github.com/zikabyte/slopdown/internal/blockfont"
	"github.com/zikabyte/slopdown/internal/logos"
	"github.com/zikabyte/slopdown/internal/stats"
	"github.com/zikabyte/slopdown/internal/water"
)

// The look is the slideshow's: green on black like the welcome slide, the
// SLOPDOWN wordmark and the pixel gauge of the finale, and a terminal window
// around it all. The gauge keeps its own colors, green to hot pink, and the
// title takes the color of the score.
var (
	bgColor     = hex("#141414") // flat semi-black behind the window
	winColor    = hex("#030A05")
	barColor    = hex("#06180B")
	borderColor = hex("#14572A")
	whiteColor  = hex("#FFFFFF") // all light text is flat white, no tint
	greyColor   = hex("#9A9A9A") // captions and other quiet text
	accentColor = hex("#00FF41")
	shadowColor = hex("#053A14")
	trackColor  = hex("#12401F")

	gaugeStops = []color.NRGBA{hex("#3DDC84"), hex("#FFD23F"), hex("#FF8A3D"), hex("#FF3B3B"), hex("#FF2E88")}
	wordStops  = []color.NRGBA{hex("#B6FFC4"), hex("#00C62E")} // top to bottom of SLOPDOWN, like the welcome slide

	// Each tile takes the accent of the slide it comes from.
	hoursAccent    = hex("#F5A623")
	modelAccent    = hex("#F5C542")
	activityAccent = hex("#39D353")
	waterAccent    = hex("#3DB8FF")
	wordsAccent    = hex("#FF2D95")
	otherAccent    = hex("#FFC857")

	heatColors = []color.NRGBA{hex("#12301A"), hex("#0E4429"), hex("#006D32"), hex("#26A641"), hex("#39D353")}
)

func gaugeColor(pos float64) color.NRGBA { return ramp(gaugeStops, pos) }

func drawCard(p *painter, l layout, in Input) {
	r := in.Result
	score := min(100, max(0, in.Slop.Score))
	accent := gaugeColor(float64(score) / 100)

	p.dc.SetColor(bgColor)
	p.dc.Clear()
	drawWindow(p, l, r.Year, in.Demo)

	gx := l.cx + l.cw/2
	p.glow(gx, l.top+l.u*18, l.u*40, accent, 0.13)

	u := l.u
	y := l.top
	prompt := "$ slopdown --year " + fmt.Sprint(r.Year)
	if in.Demo {
		prompt = "$ slopdown --demo"
	}
	mono12 := p.face(mono, u/0.6)
	p.text("$", l.cx, y+u*1.4, p.face(monoBold, u/0.6), accentColor, 0)
	p.text(strings.TrimPrefix(prompt, "$"), l.cx+u, y+u*1.4, mono12, whiteColor, 0)
	y += 2*u + l.gapPrompt*u

	drawWordmark(p, gx-blockWidth("SLOPDOWN")*u/2, y, u)
	y += 6*2*u + l.gapWord*u

	p.text("Your vibe coding year, unwrapped.", gx, y+u*1.4, p.face(monoBold, u/0.6), accentColor, 0.5)
	y += 2*u + l.gapSlogan*u

	y = l.gaugeTop()
	drawGauge(p, l, l.gaugeLeft(), y, score)
	y += 20 * u
	p.text("YOUR SLOP INDEX", gx, y+u*0.5+u*1.4, p.face(monoBold, u/0.6), accent, 0.5)
	y += u*0.5 + 2*u + l.gapTitle*u

	drawVerdict(p, l, gx, y, in.Slop, accent)

	drawTiles(p, l, in)
	drawFooter(p, l, in.Demo)
	drawScanlines(p, l)
}

// drawFooter is the install hint: the repo URL typed after a prompt, with a
// block cursor. The tall card adds a grey shell comment above it. "demo data"
// is only there when the numbers are samples.
func drawFooter(p *painter, l layout, demo bool) {
	u := l.u
	regular := p.face(mono, u/0.6)
	bold := p.face(monoBold, u/0.6)
	if l.footNote {
		p.text("# want your own recap? install slopdown at", l.footX, l.footBase-u*2.6, regular, greyColor, 0)
	}
	p.text("$", l.footX, l.footBase, bold, accentColor, 0)
	urlX := l.footX + u*2
	p.text(repoURL, urlX, l.footBase, bold, whiteColor, 0)
	p.rect(urlX+p.width(repoURL, bold)+u*0.3, l.footBase-u*1.3, u, u*1.7, accentColor)
	if demo && l.footNote {
		p.text("demo data", l.footX+l.footW, l.footBase, regular, greyColor, 1)
	}
}

// drawWindow draws the terminal window: a title bar with three dots and the
// path, on a near-black body.
func drawWindow(p *painter, l layout, year int, demo bool) {
	p.rounded(l.wx, l.wy, l.ww, l.wh, 16, winColor)
	// The bar has round top corners and a square bottom edge.
	p.rounded(l.wx, l.wy, l.ww, l.bar, 16, barColor)
	p.rect(l.wx, l.wy+l.bar/2, l.ww, l.bar/2, barColor)
	p.rect(l.wx, l.wy+l.bar, l.ww, 1.5, borderColor)
	p.roundedLine(l.wx, l.wy, l.ww, l.wh, 16, 2, borderColor)

	r := l.bar * 0.13
	for i, c := range []color.Color{hex("#FF5C6C"), hex("#FFC857"), accentColor} {
		p.circle(l.wx+l.bar*0.5+float64(i)*l.bar*0.4, l.wy+l.bar/2, r, c)
	}
	title := fmt.Sprintf("slopdown — ~/%d", year)
	p.text(title, l.wx+l.ww/2, l.wy+l.bar/2+l.u*0.5, p.face(mono, l.u/0.6), greyColor, 0.5)
}

// drawScanlines lays thin dark lines over the window, like an old screen.
func drawScanlines(p *painter, l layout) {
	step := 4.0 * p.s
	p.color(alpha(color.NRGBA{0, 0, 0, 255}, 0.07))
	for y := p.y(l.wy + l.bar + 2); y < p.y(l.wy+l.wh-8); y += step {
		p.dc.DrawRectangle(p.x(l.wx+6), y, (l.ww-12)*p.s, math.Max(1, p.s))
		p.dc.Fill()
	}
}

// drawWordmark draws SLOPDOWN in the block letters of the welcome slide:
// each "█" is one cell (u wide, 2u tall) with the vertical green gradient,
// and a dark shadow one cell down and to the right.
func drawWordmark(p *painter, x, y, u float64) {
	rows := blockRows("SLOPDOWN")
	filled := func(r, c int) bool {
		return r >= 0 && r < blockfont.H && c >= 0 && c < len(rows[r]) && rows[r][c] != ' '
	}
	for r := 0; r <= blockfont.H; r++ {
		for c := 0; c <= len(rows[0]); c++ {
			switch {
			case filled(r, c):
				p.rect(x+float64(c)*u, y+float64(r)*2*u, u, 2*u, ramp(wordStops, float64(r)/float64(blockfont.H-1)))
			case filled(r-1, c-1):
				p.rect(x+float64(c)*u, y+float64(r)*2*u, u, 2*u, shadowColor)
			}
		}
	}
}

// blockRows spells text in block glyphs. Digits and the letters of the
// wordmark are known; anything else is left blank.
func blockRows(text string) [blockfont.H][]rune {
	var rows [blockfont.H][]rune
	for i, ch := range text {
		var glyph [blockfont.H]string
		switch {
		case ch >= '0' && ch <= '9':
			glyph = blockfont.Digits[ch-'0']
		default:
			if g, ok := blockfont.Letters[ch]; ok {
				glyph = g
			} else {
				for r := range glyph {
					glyph[r] = strings.Repeat(" ", blockfont.W)
				}
			}
		}
		for r := range rows {
			if i > 0 {
				rows[r] = append(rows[r], []rune(strings.Repeat(" ", blockfont.Gap))...)
			}
			rows[r] = append(rows[r], []rune(glyph[r])...)
		}
	}
	return rows
}

// blockWidth is the width of text in block cells, without the shadow.
func blockWidth(text string) float64 { return float64(len(blockRows(text)[0])) }

const (
	gaugeR     = 20 // outer radius in pixels, as in the slideshow
	gaugeThick = 5
	gaugeW     = 2*gaugeR + 1
)

// gaugePos tells whether a pixel is part of the ring and, if so, how far
// around the dial it sits (0 at the left end, 1 at the right end). It is the
// same ring as the finale slide.
func gaugePos(px, py int) (float64, bool) {
	dx, dy := float64(px-gaugeR), float64(gaugeR)-(float64(py)+0.5)
	r := math.Hypot(dx, dy)
	if r > gaugeR+0.5 || r < gaugeR+0.5-gaugeThick {
		return 0, false
	}
	return (math.Pi - math.Atan2(dy, dx)) / math.Pi, true
}

// drawGauge draws the half-circle gauge of the finale as pixel art and the
// score in block digits inside it. The lit part takes its color from its
// place on the dial; the rest stays as an empty track.
func drawGauge(p *painter, l layout, x, y float64, score int) {
	u := l.u
	fill := float64(score) / 100
	for py := 0; py < gaugeR; py++ {
		for px := 0; px < gaugeW; px++ {
			pos, ok := gaugePos(px, py)
			if !ok {
				continue
			}
			c := color.Color(trackColor)
			if pos <= fill {
				c = gaugeColor(pos)
			}
			p.pixel(x+float64(px)*u, y+float64(py)*u, u, u*0.05, c)
		}
	}

	rows := blockRows(fmt.Sprint(score))
	width := float64(len(rows[0])) * u
	dx := x + float64(gaugeW)*u/2 - width/2
	dy := y + gaugeR*u - u - blockfont.H*2*u
	for r := range rows {
		for c, ch := range rows[r] {
			if ch != ' ' {
				p.rect(dx+float64(c)*u, dy+float64(r)*2*u, u, 2*u, whiteColor)
			}
		}
	}
}

// drawVerdict writes the title and its description under the gauge. The
// title is in the heaviest weight and in the color of the score.
func drawVerdict(p *painter, l layout, cx, y float64, s stats.Slop, accent color.Color) {
	u := l.u
	text := strings.ToUpper(s.Title)
	size := 3 * u
	face, text := p.fit(monoHeavy, text, size, size*0.5, l.cw)
	p.text(text, cx, y+size*0.9, face, accent, 0.5)
	y += size + l.gapDesc*u

	desc := p.face(mono, u/0.6)
	p.dc.SetFontFace(desc)
	for i, line := range p.dc.WordWrap(s.Description, l.cw*p.s) {
		if i == 3 {
			break
		}
		p.text(line, cx, y+2*u*float64(i)+u*1.4, desc, whiteColor, 0.5)
	}
}

// drawTiles lays out the headline numbers in the order of the slides:
// hours and favorite model, activity, water and words, other stats.
func drawTiles(p *painter, l layout, in Input) {
	r := in.Result
	colW := (l.tw - l.gap) / 2
	row := func(i int) float64 { return l.ty + float64(i)*(l.th+l.gap) }
	right := l.tx + colW + l.gap

	hours := "—"
	if r.Hours > 0 {
		hours = "~" + hoursText(r.Hours)
	}
	p.tile(l, l.tx, row(0), colW, hoursAccent, "HOURS WITH AI", hours, moviesLine(r.Hours), hourglassSprite())

	model, share := "—", ""
	if r.FavoriteModel != "" {
		model = stats.ModelTitle(r.FavoriteModel)
		share = fmt.Sprintf("%.0f%% of your usage", r.ModelShare*100)
	}
	p.tile(l, right, row(0), colW, modelAccent, "FAVORITE MODEL", model, share, modelSprite(stats.ModelFamily(r.FavoriteModel)))

	drawActivityTile(p, l, l.tx, row(1), l.tw, r)

	// The glass fills like the water slide's: one full glass is 250 mL.
	p.tile(l, l.tx, row(2), colW, waterAccent, "WATER WASTED (EST.)", water.Format(in.WaterML), water.Comparison(in.WaterML),
		glassSprite(in.WaterML/water.Units[0].ML))

	word, words := "—", ""
	if len(r.TopWords) > 0 {
		word = r.TopWords[0].Word
		var rest []string
		for i, w := range r.TopWords[1:] {
			rest = append(rest, fmt.Sprintf("#%d %s", i+2, w.Word))
		}
		words = strings.Join(rest, " · ")
	}
	p.tile(l, right, row(2), colW, wordsAccent, "MOST-USED WORDS", word, words, bubbleSprite())

	// The last row: the top language on the left, then the receipt counters.
	langW := (l.tw - l.gap) * l.langFrac
	drawLanguageTile(p, l, l.tx, row(3), langW, r)
	drawOtherTile(p, l, l.tx+langW+l.gap, row(3), l.tw-langW-l.gap, r)
}

// drawLanguageTile shows the most-edited language with its logo, in the
// language's own color like the slideshow does. With no code edits it shows a
// dash and the question-mark box.
func drawLanguageTile(p *painter, l layout, x, y, w float64, r stats.Result) {
	name, share := "—", ""
	var accent color.Color = greyColor
	pic := unknownSprite()
	if r.TopLanguage != "" {
		name = r.TopLanguage
		share = fmt.Sprintf("%.0f%% of your edits", r.LanguageShare*100)
		accent = logos.Color(r.TopLanguage)
		pic = languageSprite(r.TopLanguage)
	}
	p.tile(l, x, y, w, accent, "TOP LANGUAGE", name, share, pic)
}

// frame draws a terminal box with its label cut into the top border, like
// the boxes of the welcome slide.
func (p *painter) frame(l layout, x, y, w, h float64, accent color.Color, label string) {
	p.roundedLine(x, y, w, h, 8, 1.6, alpha(accent, 0.6))
	size := h * 0.145
	face, label := p.fit(mono, label, size, h*0.1, w-h*0.5)
	lw := p.width(label, face)
	pad := h * 0.18
	p.rect(x+pad-h*0.05, y-size*0.7, lw+h*0.1, size*1.4, winColor)
	p.text(label, x+pad, y+size*0.35, face, accent, 0)
}

// tile draws a framed tile with a big value, a line under it and a small
// picture on the right. A value that is too long shrinks to fit beside the
// picture.
func (p *painter) tile(l layout, x, y, w float64, accent color.Color, label, value, sub string, pic sprite) {
	h := l.th
	pad := h * 0.18
	p.frame(l, x, y, w, h, accent, label)
	// The picture sits in the upper right, above the line of small text, so
	// that line can use the whole width.
	// It keeps well clear of the border: a bit more room on the right than
	// the text has on the left, and the top and bottom edges are kept free.
	px := pic.scale(w*0.32, h*0.46)
	picW := p.drawSprite(pic, x+w-pad*1.6, y+h*0.45, px)
	maxW := w - 4*pad - picW

	vf, value := p.fit(monoBold, value, h*0.36, h*0.16, maxW)
	p.text(value, x+pad, y+h*0.57, vf, whiteColor, 0)
	sf, sub := p.fit(mono, sub, h*0.15, h*0.1, w-2*pad)
	p.text(sub, x+pad, y+h*0.83, sf, greyColor, 0)
}

// drawActivityTile shows the days you used AI, with a small contribution
// graph on the right, one cell per day.
func drawActivityTile(p *painter, l layout, x, y, w float64, r stats.Result) {
	h := l.th
	pad := h * 0.18
	p.frame(l, x, y, w, h, activityAccent, "ACTIVE DAYS")
	textW := w*0.38 - pad

	value := plural(r.ActiveDays, "day")
	vf, value := p.fit(monoBold, value, h*0.36, h*0.16, textW)
	p.text(value, x+pad, y+h*0.57, vf, whiteColor, 0)
	sub := "streak " + plural(r.LongestStreak, "day")
	sf, sub := p.fit(mono, sub, h*0.15, h*0.1, textW)
	p.text(sub, x+pad, y+h*0.83, sf, greyColor, 0)

	days := len(r.DayPrompts)
	if days == 0 {
		return
	}
	jan1 := time.Date(r.Year, time.January, 1, 0, 0, 0, 0, time.UTC)
	offset := int(jan1.Weekday()) // Sunday is the top row, like GitHub
	weeks := (days-1+offset)/7 + 1
	left := x + w*0.42
	pitch := (x + w - pad - left) / float64(weeks)
	top := y + (h-7*pitch)/2 + h*0.04
	level := levelFunc(r.DayPrompts)
	for i, n := range r.DayPrompts {
		col, row := (i+offset)/7, (i+offset)%7
		p.pixel(left+float64(col)*pitch, top+float64(row)*pitch, pitch, pitch*0.1, heatColors[level(n)])
	}
}

// drawOtherTile shows the three counters of the receipt slide.
func drawOtherTile(p *painter, l layout, x, y, w float64, r stats.Result) {
	h := l.th
	pad := h * 0.18
	p.frame(l, x, y, w, h, otherAccent, "OTHER STATS")

	items := []struct {
		n       int
		caption string
		pic     sprite
	}{
		{r.Apologies, "AI apologies", sorrySprite()},
		{r.Thanks, "thank-yous", thanksSprite()},
		{r.AllCaps, "ALL CAPS", capsSprite()},
	}
	edge := pad * 1.5
	colW := (w - 2*edge) / float64(len(items))
	for i, it := range items {
		cx := x + edge + float64(i)*colW
		// The picture stands before the number, so it reads as one pair.
		px := it.pic.scale(colW*0.16, h*0.28)
		picW := p.drawSprite(it.pic, cx+float64(it.pic.cols())*px, y+h*0.43, px)
		num := comma(it.n)
		nx := cx + picW + pad*0.5
		nf, num := p.fit(monoBold, num, h*0.36, h*0.16, colW-picW-pad*1.2)
		p.text(num, nx, y+h*0.57, nf, whiteColor, 0)
		cf, caption := p.fit(mono, it.caption, h*0.15, h*0.1, colW-pad*0.5)
		p.text(caption, cx, y+h*0.83, cf, greyColor, 0)
	}
}

func hoursText(h float64) string {
	if h < 10 {
		return fmt.Sprintf("%.1f h", h)
	}
	return comma(int(math.Round(h))) + " h"
}

// moviesLine turns hours into a friendly comparison. A film is about two
// hours. The slideshow says the same on its first slide.
func moviesLine(hours float64) string {
	n := int(math.Round(hours / 2))
	switch {
	case n < 1:
		return "less than one movie"
	case n == 1:
		return "about 1 movie"
	}
	return fmt.Sprintf("about %s movies", comma(n))
}

func plural(n int, unit string) string {
	if n == 1 {
		return "1 " + unit
	}
	return comma(n) + " " + unit + "s"
}

// comma writes n with thousands separators.
func comma(n int) string {
	s := fmt.Sprint(n)
	neg := strings.HasPrefix(s, "-")
	s = strings.TrimPrefix(s, "-")
	out := make([]byte, 0, len(s)+len(s)/3+1)
	for i := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			out = append(out, ',')
		}
		out = append(out, s[i])
	}
	if neg {
		return "-" + string(out)
	}
	return string(out)
}

// levelFunc maps a day's prompt count to one of five shades. The busiest
// days (the 95th percentile) get the strongest shade, so a single huge day
// does not turn the rest of the year dark. The slideshow does the same.
func levelFunc(day []int) func(int) int {
	var active []int
	for _, n := range day {
		if n > 0 {
			active = append(active, n)
		}
	}
	top := 1
	if len(active) > 0 {
		sort.Ints(active)
		top = max(1, active[(len(active)-1)*95/100])
	}
	return func(n int) int {
		if n <= 0 {
			return 0
		}
		return max(1, min(4, (n*4+top-1)/top))
	}
}
