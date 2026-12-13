package ui

import (
	"fmt"
	"image/color"
	"time"

	"github.com/zikabyte/slopdown/internal/stats"
)

// Slide 3: a podium. The three most-used models stand on it, each with the
// icon of its agent. Navy and gold, like a trophy case. The pillars rise one
// after the other, then the share bar fills.
type podiumSlide struct{}

var podiumPalette = Palette{
	BG:     hex("#0B1026"),
	FG:     hex("#EAE6D8"),
	Dim:    hex("#7F86A8"),
	Accent: hex("#F5C542"),
}

var (
	podiumSilver = hex("#C0C7D6")
	podiumBronze = hex("#CD7F32")
)

func (podiumSlide) Name() string            { return "podium" }
func (podiumSlide) Palette(Data) Palette    { return podiumPalette }
func (podiumSlide) Duration() time.Duration { return 2200 * time.Millisecond }

const (
	podiumTotalH = 17
	podiumBarW   = 30
)

// One place on the podium. Pillars are drawn left to right as 2nd, 1st, 3rd.
type place struct {
	rank   int
	height int     // rows including the top edge
	start  float64 // when it starts to rise, as a share of the animation
	end    float64
	metal  color.Color
}

func (podiumSlide) Body(f Frame) string {
	p := podiumPalette
	c := newCanvas(f.W, f.H)
	models := f.Data.Result.TopModels

	pw, gap := 18, 2
	if f.W >= 100 {
		pw = 24
	}
	places := []place{
		{2, 4, 0.20, 0.55, podiumSilver},
		{1, 6, 0.40, 0.75, p.Accent},
		{3, 3, 0.00, 0.35, podiumBronze},
	}
	x0 := (f.W - (3*pw + 2*gap)) / 2
	y0 := max(0, (f.H-podiumTotalH)/2)
	floor := y0 + 13

	c.centered(y0, "YOUR FAVORITE MODEL THIS YEAR", p.Accent, true)

	for i, pl := range places {
		px := x0 + i*(pw+gap)
		prog := ease(clamp01((f.T - pl.start) / (pl.end - pl.start)))
		cur := int(prog*float64(pl.height) + 0.5)
		drawPillar(c, p, px, floor, pw, pl, cur)

		if prog < 1 {
			continue
		}
		top := floor - pl.height
		var m *modelRow
		if pl.rank-1 < len(models) {
			m = &modelRow{models[pl.rank-1].Name, models[pl.rank-1].Share}
		}
		drawStander(c, p, px, top, pw, pl, m)
	}
	c.text(x0, floor, repeat("━", 3*pw+2*gap), p.Dim, false)

	// The bar under the podium belongs to the winner.
	share := f.Data.Result.ModelShare
	fill := clamp01((f.T - 0.75) / 0.25)
	drawShareBar(c, p, f.W, floor+2, share*fill)
	if f.T >= 1 {
		c.centered(floor+3, podiumJoke(share, len(models)), p.Dim, false)
	}
	return c.render(p)
}

type modelRow struct {
	id    string
	share float64
}

// drawPillar draws the pillar cur rows high, growing up from the floor.
func drawPillar(c *canvas, p Palette, x, floor, w int, pl place, cur int) {
	if cur <= 0 {
		return
	}
	top := floor - cur
	c.text(x, top, "╔"+repeat("═", w-2)+"╗", pl.metal, true)
	for y := top + 1; y < floor; y++ {
		c.text(x, y, "║"+repeat("░", w-2)+"║", pl.metal, false)
	}
	// The rank number sits in the middle of the finished pillar, so it is
	// drawn only when that row exists.
	numY := floor - pl.height + 1 + (pl.height-2)/2
	if numY > top && numY < floor {
		c.text(x+w/2-1, numY, fmt.Sprintf(" %d ", pl.rank), pl.metal, true)
	}
}

// drawStander puts the model on top of its pillar: icon, name and share. A
// place nobody holds shows a dash.
func drawStander(c *canvas, p Palette, x, top, w int, pl place, m *modelRow) {
	if m == nil {
		c.text(x+(w-1)/2, top-2, "—", p.Dim, false)
		return
	}
	c.drawIcon(x+(w-iconW)/2, top-5, stats.ModelFamily(m.id), true, p.Dim)
	name := stats.ModelTitle(m.id)
	if r := []rune(name); len(r) > w {
		name = string(r[:w])
	}
	c.text(x+(w-len([]rune(name)))/2, top-2, name, pl.metal, true)
	share := fmt.Sprintf("%d%%", int(m.share*100+0.5))
	c.text(x+(w-len(share))/2, top-1, share, p.Dim, false)
}

func drawShareBar(c *canvas, p Palette, w, y int, share float64) {
	filled := int(share*podiumBarW + 0.5)
	label := fmt.Sprintf("  %3d%% of all replies", int(share*100+0.5))
	total := podiumBarW + len([]rune(label))
	x := (w - total) / 2
	for i := 0; i < podiumBarW; i++ {
		if i < filled {
			c.set(x+i, y, '█', p.Accent, false)
		} else {
			c.set(x+i, y, '░', p.Dim, false)
		}
	}
	c.text(x+podiumBarW, y, label, p.FG, false)
}

// podiumJoke is the one-line commentary, picked by how loyal the user is.
func podiumJoke(share float64, models int) string {
	switch {
	case models <= 1 || share >= 0.8:
		return "Loyal to a fault."
	case share >= 0.5:
		return "You have a favorite, and you have stopped hiding it."
	}
	return "Commitment issues? You like to keep your options open."
}
