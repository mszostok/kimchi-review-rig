package app

import "testing"

func TestMax(t *testing.T) {
	tests := []struct {
		name string
		a    int
		b    int
		want int
	}{
		{name: "a is greater", a: 3, b: 2, want: 3},
		{name: "b is greater", a: 2, b: 3, want: 3},
		{name: "equal values", a: 4, b: 4, want: 4},
		{name: "negative values", a: -5, b: -2, want: -2},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Max(tt.a, tt.b); got != tt.want {
				t.Fatalf("Max(%d, %d) = %d, want %d", tt.a, tt.b, got, tt.want)
			}
		})
	}
}
