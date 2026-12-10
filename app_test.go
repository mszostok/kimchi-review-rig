package app

import "testing"

func TestDouble(t *testing.T) {
	tests := []struct {
		name  string
		input int
		want  int
	}{
		{name: "zero", input: 0, want: 0},
		{name: "positive", input: 3, want: 6},
		{name: "negative", input: -4, want: -8},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Double(tt.input); got != tt.want {
				t.Fatalf("Double(%d) = %d, want %d", tt.input, got, tt.want)
			}
		})
	}
}
