package card

// layout holds the geometry of one card shape, in design units. Everything
// hangs on u, the width of one terminal cell: a cell is u wide and 2u tall,
// the same shape as a character in the slideshow, so block letters, the gauge
// and the score digits come out with the proportions they have in the
// terminal.
//
// The tall shape is for the Instagram story. The wide shape is for LinkedIn
// and X: the gauge column is on the left and the tiles are on the right.
// Both are drawn on one fixed canvas and scaled to the real size.
type layout struct {
	vw, vh float64 // the design canvas
	u      float64 // width of a cell

	// the terminal window
	wx, wy, ww, wh float64
	bar            float64 // height of the title bar

	// the column with the wordmark, the gauge and the verdict
	cx, cw, top float64
	// breathing room, in cells: after the prompt line, after the wordmark and
	// after the slogan
	gapPrompt, gapWord, gapSlogan float64
	// and under the gauge label (before the title), and under the title
	gapTitle, gapDesc float64

	// tiles: four rows, the first and third hold two tiles
	tx, ty, tw, th, gap float64
	// share of the last row taken by the language tile; the receipt counters
	// get the rest
	langFrac float64

	// footer: the install hint with the repo URL. footX and footBase are the
	// left edge and the baseline of the URL line, footW its width (for the
	// right-aligned "demo data"). Only the tall card has room for the grey
	// comment line above the URL.
	footX, footW, footBase float64
	footNote               bool
}

// cols is how many cells wide the wordmark column is: the width of SLOPDOWN
// in block letters, 8 letters and 7 gaps, plus one cell for the shadow.
const cols = 48

var tallLayout = layout{
	vw: 1080, vh: 1920, u: 17,
	wx: 40, wy: 90, ww: 1000, wh: 1760, bar: 60,
	cx: 132, cw: cols * 17, top: 215,
	gapPrompt: 2, gapWord: 2, gapSlogan: 3.5, gapTitle: 1.5, gapDesc: 1.4,
	tx: 132, ty: 1210, tw: cols * 17, th: 104, gap: 18, langFrac: 0.36,
	footX: 132, footW: cols * 17, footBase: 1770, footNote: true,
}

var wideLayout = layout{
	vw: 1200, vh: 627, u: 9.5,
	wx: 14, wy: 14, ww: 1172, wh: 599, bar: 30,
	cx: 62, cw: cols * 9.5, top: 83,
	gapPrompt: 1.2, gapWord: 1.2, gapSlogan: 2, gapTitle: 1, gapDesc: 1,
	tx: 580, ty: 100, tw: 558, th: 96, gap: 14, langFrac: 0.42,
	footX: 580, footW: 558, footBase: 562,
}

// gaugeTop is where the gauge starts: under the prompt line, the wordmark and
// the slogan. The drawing code and the tests both use it, so they cannot
// disagree about where the gauge is.
func (l layout) gaugeTop() float64 {
	return l.top + (2+l.gapPrompt+12+l.gapWord+2+l.gapSlogan)*l.u
}

// gaugeLeft is the left edge of the gauge, centered in the column.
func (l layout) gaugeLeft() float64 { return l.cx + l.cw/2 - gaugeW*l.u/2 }
