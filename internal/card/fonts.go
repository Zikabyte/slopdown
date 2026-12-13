package card

import (
	"fmt"

	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/gomono"
	"golang.org/x/image/font/gofont/gomonobold"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/opentype"
)

// kind picks one of the embedded Go fonts. They ship inside the binary, so
// the card looks the same everywhere and needs nothing from the machine.
type kind int

const (
	mono     kind = iota // labels and small text
	monoBold             // numbers and the wordmark
	sans                 // running text
	sansBold             // the title
)

// fontSet parses the fonts once per card and hands out faces by size.
type fontSet struct {
	fonts [4]*opentype.Font
	faces map[faceKey]font.Face
}

type faceKey struct {
	k    kind
	size float64
}

func newFontSet() (*fontSet, error) {
	fs := &fontSet{faces: map[faceKey]font.Face{}}
	for i, data := range [][]byte{gomono.TTF, gomonobold.TTF, goregular.TTF, gobold.TTF} {
		f, err := opentype.Parse(data)
		if err != nil {
			return nil, fmt.Errorf("parse embedded font: %w", err)
		}
		fs.fonts[i] = f
	}
	return fs, nil
}

// face returns the font at a size in pixels.
func (fs *fontSet) face(k kind, size float64) (font.Face, error) {
	key := faceKey{k, size}
	if f, ok := fs.faces[key]; ok {
		return f, nil
	}
	f, err := opentype.NewFace(fs.fonts[k], &opentype.FaceOptions{Size: size, DPI: 72, Hinting: font.HintingNone})
	if err != nil {
		return nil, fmt.Errorf("make font face: %w", err)
	}
	fs.faces[key] = f
	return f, nil
}
