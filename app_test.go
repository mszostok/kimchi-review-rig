package app

import "testing"

func TestPow(t *testing.T) {
	tests := []struct {
		name string
		base int
		exp  int
		want int
	}{
		{name: "zero exponent", base: 7, exp: 0, want: 1},
		{name: "zero to zero", base: 0, exp: 0, want: 1},
		{name: "zero base", base: 0, exp: 3, want: 0},
		{name: "positive exponent", base: 2, exp: 10, want: 1024},
		{name: "negative base with even exponent", base: -3, exp: 2, want: 9},
		{name: "negative base with odd exponent", base: -3, exp: 3, want: -27},
		{name: "negative exponent", base: 2, exp: -1, want: 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Pow(tt.base, tt.exp); got != tt.want {
				t.Errorf("Pow(%d, %d) = %d, want %d", tt.base, tt.exp, got, tt.want)
			}
		})
	}
}
