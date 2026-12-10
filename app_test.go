package app

import "testing"

func TestNegate(t *testing.T) {
	tests := []struct {
		name string
		a    int
		want int
	}{
		{name: "positive", a: 42, want: -42},
		{name: "negative", a: -42, want: 42},
		{name: "zero", a: 0, want: 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Negate(tt.a); got != tt.want {
				t.Errorf("Negate(%d) = %d, want %d", tt.a, got, tt.want)
			}
		})
	}
}
