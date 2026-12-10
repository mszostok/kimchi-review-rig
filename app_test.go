package app

import "testing"

func TestMin(t *testing.T) {
	tests := []struct {
		name string
		a    int
		b    int
		want int
	}{
		{name: "a is smaller", a: 1, b: 2, want: 1},
		{name: "b is smaller", a: 2, b: 1, want: 1},
		{name: "negative values", a: -3, b: -5, want: -5},
		{name: "mixed signs", a: -1, b: 1, want: -1},
		{name: "equal values", a: 4, b: 4, want: 4},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Min(tt.a, tt.b); got != tt.want {
				t.Errorf("Min(%d, %d) = %d, want %d", tt.a, tt.b, got, tt.want)
			}
		})
	}
}
