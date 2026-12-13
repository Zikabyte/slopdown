package card

import (
	_ "embed"
	"fmt"

	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
)

// JetBrains Mono, embedded so the card looks the same on every machine and
// needs nothing installed. It is licensed under the SIL Open Font License
// (fonts/OFL.txt), which allows this.
var (
	//go:embed fonts/JetBrainsMono-Regular.ttf
	jetBrainsRegular []byte
	//go:embed fonts/JetBrainsMono-Bold.ttf
	jetBrainsBold []byte
	//go:embed fonts/JetBrainsMono-ExtraBold.ttf
	jetBrainsExtraBold []byte
)

// kind picks the weight of the font. The card is all monospace, like a
// terminal.
type kind int

const (
	mono      kind = iota // labels and small text
	monoBold              // numbers and the prompt
	monoHeavy             // the Slop Index title
)

// fontSet parses the fonts once per card and hands out faces by size.
type fontSet struct {
	fonts [3]*opentype.Font
	faces map[faceKey]font.Face
}

type faceKey struct {
	k    kind
	size float64
}

func newFontSet() (*fontSet, error) {
	fs := &fontSet{faces: map[faceKey]font.Face{}}
	for i, data := range [][]byte{jetBrainsRegular, jetBrainsBold, jetBrainsExtraBold} {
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
