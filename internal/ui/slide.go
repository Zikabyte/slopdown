package ui

import "time"

// Frame is what a slide gets to draw one picture.
type Frame struct {
	W, H int     // the area the slide may use
	T    float64 // animation progress, 0 at the start and 1 when finished
	Data Data
}

// Slide is one page of the recap. Body must be a pure function of the Frame,
// so the same Frame always gives the same picture.
type Slide interface {
	// Name is a short identifier for tests and screenshots.
	Name() string
	// Palette is the slide's own colors. The footer uses them too. It may
	// depend on the data, as the language slide takes its colors from the
	// language.
	Palette(d Data) Palette
	// Duration is how long the entrance animation runs. Zero means the slide
	// is static.
	Duration() time.Duration
	// Body draws the slide. It may be smaller than the frame; it is centered.
	Body(f Frame) string
}

// Deck returns the slides in the order they appear. The Slop Index is
// always the last one.
func Deck() []Slide {
	return []Slide{
		welcomeSlide{},
		hoursSlide{},
		heatmapSlide{},
		podiumSlide{},
		languageSlide{},
		waterSlide{},
		wordsSlide{},
		nightSlide{},
		receiptSlide{},
		slopSlide{},
		outroSlide{},
	}
}

// ease is a smooth stop: fast at first, slow at the end.
func ease(t float64) float64 {
	t = clamp01(t)
	u := 1 - t
	return 1 - u*u*u
}

func clamp01(v float64) float64 {
	switch {
	case v < 0:
		return 0
	case v > 1:
		return 1
	}
	return v
}
