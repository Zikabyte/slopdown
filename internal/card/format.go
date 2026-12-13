package card

import "strings"

// Format is one size of the share card, made for one platform.
type Format struct {
	Key  string // the number key on the closing slide
	Alt  string // a letter key that does the same
	ID   string // used in file names and in `slopdown export --format`
	Name string // shown on screen
	W, H int    // pixels
}

// Formats are in the order they appear on the closing slide.
var Formats = []Format{
	{Key: "1", Alt: "i", ID: "instagram", Name: "Instagram Story", W: 1080, H: 1920},
	{Key: "2", Alt: "l", ID: "linkedin", Name: "LinkedIn", W: 1200, H: 627},
	{Key: "3", Alt: "x", ID: "x", Name: "X", W: 1600, H: 900},
}

// ForKey finds the format a key press stands for.
func ForKey(k string) (Format, bool) {
	for _, f := range Formats {
		if k == f.Key || k == f.Alt {
			return f, true
		}
	}
	return Format{}, false
}

// ByID finds a format by its id, ignoring case and spaces.
func ByID(id string) (Format, bool) {
	id = strings.ToLower(strings.TrimSpace(id))
	for _, f := range Formats {
		if id == f.ID {
			return f, true
		}
	}
	return Format{}, false
}

// IDs lists the format ids, for help texts and error messages.
func IDs() []string {
	out := make([]string, len(Formats))
	for i, f := range Formats {
		out[i] = f.ID
	}
	return out
}
