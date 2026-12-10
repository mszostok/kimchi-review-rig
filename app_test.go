package app

import "testing"

func TestAbs(t *testing.T) {
	tests := []struct {
		name  string
		input int
		want  int
	}{
		{name: "positive", input: 42, want: 42},
		{name: "negative", input: -42, want: 42},
		{name: "zero", input: 0, want: 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Abs(tt.input); got != tt.want {
				t.Fatalf("Abs(%d) = %d, want %d", tt.input, got, tt.want)
			}
		})
	}
}
