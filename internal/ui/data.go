// Package ui draws the slideshow. A slide is a pure function of a Frame (size,
// animation progress, data), so any frame can be rendered for tests and
// screenshots without a terminal.
package ui

import (
	"github.com/zikabyte/slopdown/internal/stats"
	"github.com/zikabyte/slopdown/internal/water"
)

// Data is everything the slides show.
type Data struct {
	Result      stats.Result
	Slop        stats.Slop
	MLPerPrompt float64
	WaterML     float64
}

// NewData derives the Slop Index and the water estimate from a Result.
// periodDays comes from stats.PeriodDays.
func NewData(r stats.Result, cfg stats.SlopConfig, mlPerPrompt float64, periodDays int) Data {
	return Data{
		Result:      r,
		Slop:        cfg.Score(r, periodDays),
		MLPerPrompt: mlPerPrompt,
		WaterML:     water.Estimate(r.Prompts, mlPerPrompt),
	}
}
