// Package stats turns parsed Events into counters. It does no I/O.
package stats

import "sort"

// ModelCounts maps a model name to how many assistant messages it wrote.
type ModelCounts map[string]int

// FavoriteModel returns the most-used model and its share of all messages
// (0 to 1). Ties go to the alphabetically first name so the result is the
// same on every run. An empty input returns "" and 0.
func FavoriteModel(m ModelCounts) (name string, share float64) {
	total := 0
	best := 0
	for model, n := range m {
		if n <= 0 {
			continue
		}
		total += n
		if n > best || (n == best && model < name) {
			best = n
			name = model
		}
	}
	if total == 0 {
		return "", 0
	}
	return name, float64(best) / float64(total)
}

// ModelShare is one model and its share of all assistant messages (0 to 1).
type ModelShare struct {
	Name  string
	Share float64
}

// TopModels returns up to n models, most used first, with their shares of all
// messages. Ties go to the alphabetically first name, like FavoriteModel.
func TopModels(m ModelCounts, n int) []ModelShare {
	total := 0
	var out []ModelShare
	counts := map[string]int{}
	for model, c := range m {
		if c <= 0 {
			continue
		}
		total += c
		counts[model] = c
		out = append(out, ModelShare{Name: model})
	}
	sort.Slice(out, func(i, j int) bool {
		a, b := counts[out[i].Name], counts[out[j].Name]
		if a != b {
			return a > b
		}
		return out[i].Name < out[j].Name
	})
	if len(out) > n {
		out = out[:n]
	}
	for i := range out {
		out[i].Share = float64(counts[out[i].Name]) / float64(total)
	}
	return out
}
