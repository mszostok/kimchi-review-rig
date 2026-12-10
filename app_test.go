package app

import "testing"

func TestSquare(t *testing.T) {
	tests := []struct {
		name string
		a    int
		want int
	}{
		{name: "positive", a: 4, want: 16},
		{name: "negative", a: -3, want: 9},
		{name: "zero", a: 0, want: 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Square(tt.a); got != tt.want {
				t.Errorf("Square(%d) = %d, want %d", tt.a, got, tt.want)
			}
		})
	}
}
