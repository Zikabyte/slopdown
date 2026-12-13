package water

import "testing"

func TestEstimate(t *testing.T) {
	tests := []struct {
		prompts int
		ml      float64
		want    float64
	}{
		{0, DefaultMLPerPrompt, 0},
		{-5, DefaultMLPerPrompt, 0},
		{100, 0, 0},
		{100, -1, 0},
		{1000, 0.26, 260},
		{487, 0.26, 126.62},
		{487, DefaultMLPerPrompt, 2435},
		{10, 50, 500},
	}
	for _, tc := range tests {
		got := Estimate(tc.prompts, tc.ml)
		if diff := got - tc.want; diff > 1e-9 || diff < -1e-9 {
			t.Errorf("Estimate(%d, %v) = %v, want %v", tc.prompts, tc.ml, got, tc.want)
		}
	}
}

func TestFormat(t *testing.T) {
	tests := []struct {
		ml   float64
		want string
	}{
		{0, "~0 mL"},
		{126.62, "~127 mL"},
		{999.4, "~999 mL"},
		{1000, "~1 L"},
		{1250, "~1.3 L"},
		{5000, "~5 L"},
		{9949, "~9.9 L"},
		{12400, "~12 L"},
		{250000, "~250 L"},
	}
	for _, tc := range tests {
		if got := Format(tc.ml); got != tc.want {
			t.Errorf("Format(%v) = %q, want %q", tc.ml, got, tc.want)
		}
	}
}

func TestComparison(t *testing.T) {
	tests := []struct {
		ml   float64
		want string
	}{
		{0, "less than a glass of water"},
		{126, "less than a glass of water"},
		{250, "about 1 glass of water"},
		{400, "about 1.6 glasses of water"},
		{500, "about 1 bottle"},
		{5000, "about 10 bottles"},
		{12000, "about 24 bottles"},
		{20000, "about 1 jerrycan"},
		{50000, "about 2.5 jerrycans"},
		{300000, "about 1 kiddie pool"},
		{900000, "about 3 kiddie pools"},
	}
	for _, tc := range tests {
		if got := Comparison(tc.ml); got != tc.want {
			t.Errorf("Comparison(%v) = %q, want %q", tc.ml, got, tc.want)
		}
	}
}
