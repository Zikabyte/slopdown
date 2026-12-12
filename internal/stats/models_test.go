package stats

import (
	"math"
	"testing"
)

func TestFavoriteModel(t *testing.T) {
	tests := []struct {
		name      string
		in        ModelCounts
		wantName  string
		wantShare float64
	}{
		{"nil", nil, "", 0},
		{"empty", ModelCounts{}, "", 0},
		{"single", ModelCounts{"a": 5}, "a", 1},
		{"clear winner", ModelCounts{"a": 3, "b": 1}, "a", 0.75},
		{"tie goes to first name", ModelCounts{"b": 2, "a": 2}, "a", 0.5},
		{"zero and negative ignored", ModelCounts{"a": 0, "b": -3, "c": 2}, "c", 1},
		{"all zero", ModelCounts{"a": 0}, "", 0},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// Repeat so a map-order dependency would show up as a flaky failure.
			for i := 0; i < 50; i++ {
				name, share := FavoriteModel(tc.in)
				if name != tc.wantName || math.Abs(share-tc.wantShare) > 1e-9 {
					t.Fatalf("got (%q, %v), want (%q, %v)", name, share, tc.wantName, tc.wantShare)
				}
			}
		})
	}
}
