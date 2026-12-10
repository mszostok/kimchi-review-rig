package app

import "testing"

func TestTriple(t *testing.T) {
	tests := []struct {
		name string
		a    int
		want int
	}{
		{name: "zero", a: 0, want: 0},
		{name: "positive", a: 7, want: 21},
		{name: "negative", a: -4, want: -12},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Triple(tt.a); got != tt.want {
				t.Errorf("Triple(%d) = %d, want %d", tt.a, got, tt.want)
			}
		})
	}
}
