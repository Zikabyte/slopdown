// Package card draws the share card: a PNG made from the finale of the
// slideshow (the Slop Index) plus the headline numbers of the other slides.
// It shows counts, model names and the three most-used words, never any
// prompt text.
package card

import (
	"errors"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"

	"github.com/fogleman/gg"

	"github.com/zikabyte/slopdown/internal/stats"
)

// repoURL is the install hint at the bottom of the card. It keeps the
// capitals of the GitHub owner name; GitHub ignores case in URLs.
const repoURL = "github.com/Zikabyte/slopdown"

// Input is everything a card shows.
type Input struct {
	Result  stats.Result
	Slop    stats.Slop
	WaterML float64
	Demo    bool // the numbers are built-in samples; the card says so
}

// FileName is where a card is saved, such as "slopdown-2026-x.png".
func FileName(year int, f Format) string {
	return fmt.Sprintf("slopdown-%d-%s.png", year, f.ID)
}

// Save draws the card and writes it into dir. It returns the file name
// without the folder. An existing card with the same name is replaced.
func Save(dir string, in Input, f Format) (string, error) {
	img, err := Render(in, f)
	if err != nil {
		return "", err
	}
	name := FileName(in.Result.Year, f)
	path := filepath.Join(dir, name)
	file, err := os.Create(path)
	if err != nil {
		return "", fmt.Errorf("create %s: %w", name, err)
	}
	if err := png.Encode(file, img); err != nil {
		file.Close()
		os.Remove(path) // do not leave half a picture behind
		return "", fmt.Errorf("write %s: %w", name, err)
	}
	if err := file.Close(); err != nil {
		return "", fmt.Errorf("write %s: %w", name, err)
	}
	return name, nil
}

// Render draws the card at the size of the format.
func Render(in Input, f Format) (image.Image, error) {
	if f.W <= 0 || f.H <= 0 {
		return nil, errors.New("card size must be above zero")
	}
	fonts, err := newFontSet()
	if err != nil {
		return nil, err
	}
	l := wideLayout
	if f.H > f.W {
		l = tallLayout
	}
	s := min(float64(f.W)/l.vw, float64(f.H)/l.vh)
	p := &painter{
		dc: gg.NewContext(f.W, f.H), fonts: fonts, s: s,
		ox: (float64(f.W) - l.vw*s) / 2, oy: (float64(f.H) - l.vh*s) / 2,
	}
	drawCard(p, l, in)
	if p.err != nil {
		return nil, p.err
	}
	return p.dc.Image(), nil
}
