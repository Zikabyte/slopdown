package ui

// ShareFormat is one size of the share card, made for one platform.
type ShareFormat struct {
	Key  string // the number key on the closing slide
	Alt  string // a letter key that does the same
	ID   string // used in file names and in `slopdown export --format`
	Name string // shown on screen
	W, H int    // pixels
}

// ShareFormats are in the order they appear on the closing slide.
var ShareFormats = []ShareFormat{
	{Key: "1", Alt: "i", ID: "instagram", Name: "Instagram", W: 1080, H: 1350},
	{Key: "2", Alt: "l", ID: "linkedin", Name: "LinkedIn", W: 1200, H: 627},
	{Key: "3", Alt: "x", ID: "x", Name: "X", W: 1600, H: 900},
}

// ShareFormatForKey finds the format a key press stands for.
func ShareFormatForKey(k string) (ShareFormat, bool) {
	for _, f := range ShareFormats {
		if k == f.Key || k == f.Alt {
			return f, true
		}
	}
	return ShareFormat{}, false
}
