// Package stats turns parsed Events into counters. It does no I/O.
package stats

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
