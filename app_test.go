package app

import "testing"

func TestCube(t *testing.T) {
	tests := []struct {
		name  string
		input int
		want  int
	}{
		{name: "negative", input: -3, want: -27},
		{name: "zero", input: 0, want: 0},
		{name: "positive", input: 3, want: 27},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Cube(tt.input); got != tt.want {
				t.Errorf("Cube(%d) = %d, want %d", tt.input, got, tt.want)
			}
		})
	}
}
