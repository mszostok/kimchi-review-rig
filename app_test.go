package app

import "testing"

func TestSign(t *testing.T) {
	tests := []struct {
		name string
		a    int
		want int
	}{
		{name: "negative", a: -1, want: -1},
		{name: "zero", a: 0, want: 0},
		{name: "positive", a: 1, want: 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Sign(tt.a); got != tt.want {
				t.Errorf("Sign(%d) = %d, want %d", tt.a, got, tt.want)
			}
		})
	}
}
