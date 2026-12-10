package app

import "testing"

func TestMod(t *testing.T) {
	tests := []struct {
		name string
		a    int
		b    int
		want int
	}{
		{name: "positive operands", a: 7, b: 3, want: 1},
		{name: "negative dividend", a: -7, b: 3, want: -1},
		{name: "negative divisor", a: 7, b: -3, want: 1},
		{name: "exact division", a: 6, b: 3, want: 0},
		{name: "zero dividend", a: 0, b: 3, want: 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Mod(tt.a, tt.b); got != tt.want {
				t.Fatalf("Mod(%d, %d) = %d, want %d", tt.a, tt.b, got, tt.want)
			}
		})
	}
}
