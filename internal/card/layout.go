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

	// tiles: four rows, the first and third hold two tiles
	tx, ty, tw, th, gap float64

	// footer prompt; only the tall card has room for it
	footer     bool
	footerBase float64
}

// cols is how many cells wide the wordmark column is: the width of SLOPDOWN
// in block letters, 8 letters and 7 gaps, plus one cell for the shadow.
const cols = 48

var tallLayout = layout{
	vw: 1080, vh: 1920, u: 19,
	wx: 40, wy: 110, ww: 1000, wh: 1700, bar: 60,
	cx: 84, cw: cols * 19, top: 194,
	tx: 84, ty: 1186, tw: cols * 19, th: 116, gap: 22,
	footer: true, footerBase: 1762,
}

var wideLayout = layout{
	vw: 1200, vh: 627, u: 10.5,
	wx: 14, wy: 14, ww: 1172, wh: 599, bar: 32,
	cx: 50, cw: cols * 10.5, top: 62,
	tx: 612, ty: 62, tw: 538, th: 114, gap: 18,
}

// gaugeTop is where the gauge starts: under the prompt line, the wordmark and
// the slogan. The drawing code and the tests both use it, so they cannot
// disagree about where the gauge is.
func (l layout) gaugeTop() float64 {
	return l.top + (2+0.75+12+0.75+2+1.5)*l.u
}

// gaugeLeft is the left edge of the gauge, centered in the column.
func (l layout) gaugeLeft() float64 { return l.cx + l.cw/2 - gaugeW*l.u/2 }
