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

func TestTopModels(t *testing.T) {
	tests := []struct {
		name string
		in   ModelCounts
		n    int
		want []ModelShare
	}{
		{"empty", ModelCounts{}, 3, nil},
		{"one", ModelCounts{"a": 4}, 3, []ModelShare{{"a", 1}}},
		{"order and share", ModelCounts{"a": 1, "b": 6, "c": 3}, 3, []ModelShare{{"b", 0.6}, {"c", 0.3}, {"a", 0.1}}},
		{"cut to n keeps shares of the whole", ModelCounts{"a": 1, "b": 1, "c": 2}, 2, []ModelShare{{"c", 0.5}, {"a", 0.25}}},
		{"tie goes to the first name", ModelCounts{"b": 2, "a": 2}, 3, []ModelShare{{"a", 0.5}, {"b", 0.5}}},
		{"zero counts ignored", ModelCounts{"a": 0, "b": 2}, 3, []ModelShare{{"b", 1}}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := TopModels(tc.in, tc.n)
			if len(got) != len(tc.want) {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
			for i := range got {
				if got[i].Name != tc.want[i].Name || math.Abs(got[i].Share-tc.want[i].Share) > 1e-9 {
					t.Fatalf("got %v, want %v", got, tc.want)
				}
			}
		})
	}
}
