package ui

import (
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
)

// fakeSlide lets the model be tested without any real slide.
type fakeSlide struct {
	name string
	dur  time.Duration
}

func (f fakeSlide) Name() string            { return f.name }
func (f fakeSlide) Duration() time.Duration { return f.dur }
func (f fakeSlide) Palette(Data) Palette {
	return Palette{BG: hex("#000000"), FG: hex("#ffffff"), Dim: hex("#888888"), Accent: hex("#ff0000")}
}
func (f fakeSlide) Body(fr Frame) string { return f.name }

func press(t *testing.T, m Model, k string) Model {
	t.Helper()
	var msg tea.Msg
	switch k {
	case "right":
		msg = tea.KeyPressMsg{Code: tea.KeyRight}
	case "left":
		msg = tea.KeyPressMsg{Code: tea.KeyLeft}
	case "q":
		msg = tea.KeyPressMsg{Code: 'q', Text: "q"}
	default:
		t.Fatalf("unknown key %q", k)
	}
	next, _ := m.Update(msg)
	return next.(Model)
}

func TestNavigation(t *testing.T) {
	slides := []Slide{fakeSlide{"a", 0}, fakeSlide{"b", 0}, fakeSlide{"c", 0}}
	m := NewModel(slides, Data{}, Options{})
	steps := []struct {
		key  string
		want int
	}{
		{"left", 0}, {"right", 1}, {"right", 2}, {"right", 2}, {"left", 1},
	}
	for _, s := range steps {
		m = press(t, m, s.key)
		if m.index != s.want {
			t.Fatalf("after %q: index = %d, want %d", s.key, m.index, s.want)
		}
	}
}

func TestFirstKeyFinishesAnimation(t *testing.T) {
	slides := []Slide{fakeSlide{"a", 2 * time.Second}, fakeSlide{"b", 0}}
	m := NewModel(slides, Data{}, Options{})
	if !m.animating() {
		t.Fatal("slide should be animating at the start")
	}
	m = press(t, m, "right")
	if m.index != 0 || m.animating() {
		t.Fatalf("first key: index=%d animating=%v, want 0 and false", m.index, m.animating())
	}
	m = press(t, m, "right")
	if m.index != 1 {
		t.Fatalf("second key: index=%d, want 1", m.index)
	}
}

func TestNoAnimation(t *testing.T) {
	m := NewModel([]Slide{fakeSlide{"a", 5 * time.Second}}, Data{}, Options{NoAnimation: true})
	if m.progress() != 1 {
		t.Fatalf("progress = %v, want 1", m.progress())
	}
}

func TestQuit(t *testing.T) {
	m := NewModel([]Slide{fakeSlide{"a", 0}}, Data{}, Options{})
	_, cmd := m.Update(tea.KeyPressMsg{Code: 'q', Text: "q"})
	if cmd == nil {
		t.Fatal("q should return a quit command")
	}
	if _, ok := cmd().(tea.QuitMsg); !ok {
		t.Fatal("q should quit")
	}
}

func TestResizeAndTooSmall(t *testing.T) {
	m := NewModel([]Slide{fakeSlide{"a", 0}}, Data{}, Options{})
	next, _ := m.Update(tea.WindowSizeMsg{Width: 40, Height: 10})
	m = next.(Model)
	if !strings.Contains(Plain(m.View().Content), "Please make it bigger") {
		t.Fatal("a tiny terminal should ask for more room")
	}
	next, _ = m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	m = next.(Model)
	if !strings.Contains(Plain(m.View().Content), "a") {
		t.Fatal("80x24 should show the slide")
	}
}

func TestRenderFrameSize(t *testing.T) {
	slides := []Slide{fakeSlide{"a", 0}, fakeSlide{"b", 0}}
	for _, sz := range [][2]int{{80, 24}, {100, 30}, {120, 40}} {
		out := Plain(RenderFrame(slides, Data{}, 0, sz[0], sz[1], 1))
		lines := strings.Split(out, "\n")
		if len(lines) != sz[1] {
			t.Errorf("%dx%d: %d lines", sz[0], sz[1], len(lines))
		}
		for i, l := range lines {
			if w := len([]rune(l)); w != sz[0] {
				t.Errorf("%dx%d: line %d is %d wide", sz[0], sz[1], i, w)
			}
		}
	}
}
