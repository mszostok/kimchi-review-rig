package app

import "testing"

func TestIsOdd(t *testing.T) {
	tests := []struct {
		name  string
		input int
		want  bool
	}{
		{name: "positive odd", input: 3, want: true},
		{name: "negative odd", input: -3, want: true},
		{name: "zero", input: 0, want: false},
		{name: "positive even", input: 4, want: false},
		{name: "negative even", input: -4, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsOdd(tt.input); got != tt.want {
				t.Fatalf("IsOdd(%d) = %t, want %t", tt.input, got, tt.want)
			}
		})
	}
}
