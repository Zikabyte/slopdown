package ui

import "image/color"

// Small character-art icons for the agents, three rows of nine cells. They
// are our own approximations drawn from block characters, not official logos.
var (
	clawdArt = [3]string{
		" ▐▛███▜▌ ",
		"▝▜█████▛▘",
		"  ▘▘ ▝▝  ",
	}
	codexArt = [3]string{
		" ╭─────╮ ",
		" │ >_  │ ",
		" ╰─────╯ ",
	}
	genericArt = [3]string{
		" ╭─────╮ ",
		" │ ??  │ ",
		" ╰─────╯ ",
	}
)

const iconW = 9

var (
	clawdColor = hex("#D97757")
	codexColor = hex("#E6EDF3")
)

// drawIcon draws the icon for an agent id at (x, y). Agents that were not
// found get the dim color, so the checklist reads at a glance.
func (c *canvas) drawIcon(x, y int, id string, found bool, dim color.Color) {
	art, fg := genericArt, dim
	switch id {
	case "claude":
		art, fg = clawdArt, clawdColor
	case "codex":
		art, fg = codexArt, codexColor
	}
	if !found {
		fg = dim
	}
	for r, row := range art {
		for i, ch := range []rune(row) {
			if ch == ' ' {
				continue
			}
			col := fg
			// The prompt in the Codex icon keeps the accent color.
			if id == "codex" && found && (ch == '>' || ch == '_') {
				col = welcomePalette.Accent
			}
			c.set(x+i, y+r, ch, col, false)
		}
	}
}
