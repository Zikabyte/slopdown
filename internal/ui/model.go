package ui

import (
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/zikabyte/slopdown/internal/card"
)

// tickEvery is the animation frame time, about 30 frames per second.
const tickEvery = 33 * time.Millisecond

// Options change how the slideshow behaves.
type Options struct {
	// NoAnimation shows every slide in its finished state right away.
	NoAnimation bool
	// Export saves a share card in the given format and returns the file name.
	// It is nil while saving is not available.
	Export func(f card.Format) (string, error)
}

type tickMsg time.Time

// Model is the Bubble Tea model of the slideshow.
type Model struct {
	slides  []Slide
	data    Data
	opts    Options
	index   int
	w, h    int
	started time.Time // when the current slide appeared
	now     time.Time
	status  string // result of the last share attempt
}

// NewModel starts on the first slide.
func NewModel(slides []Slide, d Data, o Options) Model {
	now := time.Now()
	return Model{slides: slides, data: d, opts: o, started: now, now: now}
}

// Init starts the animation clock.
func (m Model) Init() tea.Cmd { return tick() }

func tick() tea.Cmd {
	return tea.Tick(tickEvery, func(t time.Time) tea.Msg { return tickMsg(t) })
}

// progress is how far the current slide's entrance animation has come.
func (m Model) progress() float64 {
	if m.opts.NoAnimation || len(m.slides) == 0 {
		return 1
	}
	d := m.slides[m.index].Duration()
	if d <= 0 {
		return 1
	}
	return clamp01(float64(m.now.Sub(m.started)) / float64(d))
}

func (m Model) animating() bool { return m.progress() < 1 }

// goTo moves to slide i and restarts its animation.
func (m Model) goTo(i int) Model {
	if i < 0 {
		i = 0
	}
	if i >= len(m.slides) {
		i = len(m.slides) - 1
	}
	if i != m.index {
		m.index = i
		m.started = m.now
	}
	return m
}

// skip finishes the running animation at once.
func (m Model) skip() Model {
	d := m.slides[m.index].Duration()
	m.started = m.now.Add(-d)
	return m
}

// Update handles keys, resizes and the animation clock.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.w, m.h = msg.Width, msg.Height
	case tickMsg:
		m.now = time.Time(msg)
		return m, tick()
	case tea.KeyPressMsg:
		return m.key(msg.String())
	}
	return m, nil
}

func (m Model) key(k string) (tea.Model, tea.Cmd) {
	switch k {
	case "q", "esc", "ctrl+c":
		return m, tea.Quit
	}
	if len(m.slides) == 0 {
		return m, nil
	}
	// On the closing slide the share keys save a card.
	if m.slides[m.index].Name() == "outro" {
		if sf, ok := card.ForKey(k); ok {
			return m.share(sf), nil
		}
	}
	// The first key press during an animation only finishes it, so a quick
	// reader never has to sit through the show.
	switch k {
	case "right", "l", "space", "enter", "n", "pgdown", "left", "h", "p", "pgup", "backspace":
		if m.animating() {
			return m.skip(), nil
		}
	}
	switch k {
	case "right", "l", "space", "enter", "n", "pgdown":
		return m.goTo(m.index + 1), nil
	case "left", "h", "p", "pgup", "backspace":
		return m.goTo(m.index - 1), nil
	case "g", "home":
		return m.goTo(0), nil
	case "G", "end":
		return m.goTo(len(m.slides) - 1), nil
	}
	return m, nil
}

// share saves a card in the given format and remembers what to tell the user.
func (m Model) share(sf card.Format) Model {
	m = m.skip()
	if m.opts.Export == nil {
		m.status = ExportSoon
		return m
	}
	path, err := m.opts.Export(sf)
	m.status = ExportStatus(path, err)
	return m
}

// View draws the current slide.
func (m Model) View() tea.View {
	d := m.data
	d.Status = m.status
	v := tea.NewView(RenderFrame(m.slides, d, m.index, m.w, m.h, m.progress()))
	v.AltScreen = true
	return v
}

// Run shows the slideshow until the user quits.
func Run(d Data, o Options) error {
	_, err := tea.NewProgram(NewModel(Deck(), d, o)).Run()
	return err
}
