package card

import (
	"image/color"
	"math"
	"strings"

	"github.com/zikabyte/slopdown/internal/logos"
)

// A sprite is a small pixel-art picture: one string per row, one letter per
// pixel, '.' for nothing. The colors map says what each letter looks like.
// They are our own simple drawings, in the spirit of the slideshow's icons,
// and not official logos.
//
// A pixel is square unless tall is set: the mascot is drawn from the
// slideshow's half and quarter blocks, and a terminal cell is twice as tall as
// it is wide, so its pixels are too. Drawn with square pixels it would come
// out stretched.
type sprite struct {
	rows   []string
	colors map[rune]color.Color
	tall   bool // pixels are twice as tall as wide
}

func (s sprite) cols() int { return len([]rune(s.rows[0])) }

// ratio is the height of a pixel divided by its width.
func (s sprite) ratio() float64 {
	if s.tall {
		return 2
	}
	return 1
}

// scale is the width of one pixel that fits the sprite in the box.
func (s sprite) scale(maxW, maxH float64) float64 {
	return math.Min(maxW/float64(s.cols()), maxH/(float64(len(s.rows))*s.ratio()))
}

// drawSprite paints the sprite with its right edge at right and its middle at
// midY. It returns the width it took.
func (p *painter) drawSprite(s sprite, right, midY, px float64) float64 {
	w, ph := float64(s.cols())*px, px*s.ratio()
	x0, y0 := right-w, midY-float64(len(s.rows))*ph/2
	for r, row := range s.rows {
		for c, ch := range []rune(row) {
			if col, ok := s.colors[ch]; ok {
				p.rect(x0+float64(c)*px+px*0.02, y0+float64(r)*ph+ph*0.02, px*0.96, ph*0.96, col)
			}
		}
	}
	return w
}

var (
	hourglassGlass = hex("#B8860B")
	hourglassSand  = hex("#F5A623")
	hourglassDeep  = hex("#E8590C")
)

// hourglassSprite is the hourglass of the first slide, with the sand halfway
// down.
func hourglassSprite() sprite {
	return sprite{
		rows: []string{
			"###########",
			".#.......#.",
			".#.......#.",
			"..#.....#..",
			"..#sssss#..",
			"...#sss#...",
			"....#s#....",
			".....s.....",
			"....#.#....",
			"...#.s.#...",
			"..#..s..#..",
			"..#.sss.#..",
			".#.sSSSs.#.",
			".#SSSSSSS#.",
			"###########",
		},
		colors: map[rune]color.Color{'#': hourglassGlass, 's': hourglassSand, 'S': hourglassDeep},
	}
}

var (
	clawdColor = hex("#D97757")
	codexColor = hex("#6C82F5")
	otherColor = hex("#8A7A9E")
)

// clawdArt is the Claude Code mascot of the welcome slide, in half and
// quarter blocks. Each character stands for 2x2 pixels here.
var clawdArt = [3]string{
	" ▐▛███▜▌ ",
	"▝▜█████▛▘",
	"  ▘▘ ▝▝  ",
}

// quadrants says which of the four pixels (top left, top right, bottom left,
// bottom right) a block character fills.
var quadrants = map[rune][4]bool{
	' ': {}, '█': {true, true, true, true},
	'▐': {false, true, false, true}, '▌': {true, false, true, false},
	'▛': {true, true, true, false}, '▜': {true, true, false, true},
	'▘': {true, false, false, false}, '▝': {false, true, false, false},
}

func clawdSprite() sprite {
	rows := make([]string, 2*len(clawdArt))
	for i, art := range clawdArt {
		var top, bottom strings.Builder
		for _, ch := range art {
			q := quadrants[ch]
			for k, on := range q {
				c := byte('.')
				if on {
					c = 'c'
				}
				if k < 2 {
					top.WriteByte(c)
				} else {
					bottom.WriteByte(c)
				}
			}
		}
		rows[2*i], rows[2*i+1] = top.String(), bottom.String()
	}
	// Two dark eyes make the block shape read as a character.
	for _, col := range []int{6, 11} {
		r := []rune(rows[2])
		r[col] = 'e'
		rows[2] = string(r)
	}
	return sprite{rows: rows, tall: true, colors: map[rune]color.Color{'c': clawdColor, 'e': hex("#1B0F0A")}}
}

// terminalSprite is a small terminal window with a prompt, for Codex.
func terminalSprite(c color.Color) sprite {
	return sprite{
		rows: []string{
			".##############.",
			"#..............#",
			"#..............#",
			"#..#...........#",
			"#...#..........#",
			"#....#.........#",
			"#...#..........#",
			"#..#...#####...#",
			"#..............#",
			"#..............#",
			"#..............#",
			".##############.",
		},
		colors: map[rune]color.Color{'#': c},
	}
}

// unknownSprite is the same box with a question mark, for models of other
// makers.
func unknownSprite() sprite {
	return sprite{
		rows: []string{
			".##############.",
			"#..............#",
			"#......###.....#",
			"#.....#...#....#",
			"#..........#...#",
			"#.........#....#",
			"#........#.....#",
			"#..............#",
			"#........#.....#",
			"#..............#",
			"#..............#",
			".##############.",
		},
		colors: map[rune]color.Color{'#': otherColor},
	}
}

// modelSprite picks the picture for a model: the Claude Code mascot, the
// Codex terminal box, or a box with a question mark.
func modelSprite(family string) sprite {
	switch family {
	case "claude":
		return clawdSprite()
	case "codex":
		return terminalSprite(codexColor)
	}
	return unknownSprite()
}

var (
	glassOutline = hex("#7FB6E6")
	glassSurface = hex("#8FD6FF")
	glassWater   = hex("#3DB8FF")
	glassDeep    = hex("#1E6FD9")
)

// glassWidths are the inside widths of the tapered glass, rim to bottom.
var glassWidths = []int{11, 11, 11, 9, 9, 9, 7, 7, 7, 5}

// glassSprite is the glass of the water slide. It fills with the share of
// one glass (250 mL) that the estimate reaches, like the slide does.
func glassSprite(fill float64) sprite {
	const width = 13
	rows := len(glassWidths)
	water := int(math.Round(math.Max(0, math.Min(1, fill)) * float64(rows)))
	if fill > 0 && water == 0 {
		water = 1
	}
	out := make([]string, 0, rows+1)
	for r, iw := range glassWidths {
		pad := (width - iw - 2) / 2
		inner := "."
		if r >= rows-water {
			switch {
			case r == rows-water:
				inner = "w"
			case r >= rows-water+2 || r >= rows-3:
				inner = "W"
			default:
				inner = "x"
			}
		}
		out = append(out, strings.Repeat(".", pad)+"#"+strings.Repeat(inner, iw)+"#"+strings.Repeat(".", pad))
	}
	last := glassWidths[rows-1]
	pad := (width - last) / 2
	out = append(out, strings.Repeat(".", pad)+strings.Repeat("#", last)+strings.Repeat(".", pad))
	return sprite{rows: out, colors: map[rune]color.Color{'#': glassOutline, 'w': glassSurface, 'x': glassWater, 'W': glassDeep}}
}

var bubbleColor = hex("#FF2D95")

// bubbleSprite is a chat bubble with a typing indicator, for the prompts.
func bubbleSprite() sprite {
	return sprite{
		rows: []string{
			".#############.",
			"#.............#",
			"#.............#",
			"#..ww..ww..ww.#",
			"#..ww..ww..ww.#",
			"#.............#",
			"#.............#",
			".#############.",
			"..##...........",
			"...##..........",
			"....#..........",
		},
		colors: map[rune]color.Color{'#': bubbleColor, 'w': whiteColor},
	}
}

// Small icons for the three counters.
var (
	sorryColor  = hex("#FFC857")
	thanksColor = hex("#FF4D6D")
	capsColor   = hex("#FF8A3D")
)

func sorrySprite() sprite {
	return sprite{
		rows: []string{
			"..#####..",
			".#.....#.",
			"#.......#",
			"#.#...#.#",
			"#.......#",
			"#..###..#",
			"#.#...#.#",
			".#.....#.",
			"..#####..",
		},
		colors: map[rune]color.Color{'#': sorryColor},
	}
}

func thanksSprite() sprite {
	return sprite{
		rows: []string{
			".###.###.",
			"#########",
			"#########",
			"#########",
			".#######.",
			"..#####..",
			"...###...",
			"....#....",
		},
		colors: map[rune]color.Color{'#': thanksColor},
	}
}

func capsSprite() sprite {
	return sprite{
		rows: []string{
			"..###..",
			".#...#.",
			"#.....#",
			"#.....#",
			"#######",
			"#.....#",
			"#.....#",
			"#.....#",
		},
		colors: map[rune]color.Color{'#': capsColor},
	}
}

// languageSprite is the logo of a programming language, the same 14x14 picture
// the slideshow shows. A language is never unknown to logos.For: one without a
// drawing gets a tile with its two-letter code.
func languageSprite(lang string) sprite {
	l := logos.For(lang)
	rows := make([]string, logos.Size)
	colors := map[rune]color.Color{}
	for y := range rows {
		row := make([]rune, logos.Size)
		for x := range row {
			row[x] = '.'
			if key := l.Px[y][x]; key != 0 {
				row[x] = rune(key)
				colors[rune(key)] = l.Pal[key]
			}
		}
		rows[y] = string(row)
	}
	return sprite{rows: rows, colors: colors}
}
