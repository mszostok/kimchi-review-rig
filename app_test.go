package app

import "testing"

func TestClamp(t *testing.T) {
	tests := []struct {
		name      string
		v, lo, hi int
		want      int
	}{
		{name: "below lower bound", v: 1, lo: 2, hi: 8, want: 2},
		{name: "at lower bound", v: 2, lo: 2, hi: 8, want: 2},
		{name: "within bounds", v: 5, lo: 2, hi: 8, want: 5},
		{name: "at upper bound", v: 8, lo: 2, hi: 8, want: 8},
		{name: "above upper bound", v: 10, lo: 2, hi: 8, want: 8},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Clamp(tt.v, tt.lo, tt.hi); got != tt.want {
				t.Errorf("Clamp(%d, %d, %d) = %d, want %d", tt.v, tt.lo, tt.hi, got, tt.want)
			}
		})
	}
}
