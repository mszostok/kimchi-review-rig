package app

import (
	"math/big"
	"testing"
)

func TestIsqrt(t *testing.T) {
	maxInt := int(^uint(0) >> 1)
	tests := []struct {
		name string
		n    int
		want int
	}{
		{name: "minimum int", n: -maxInt - 1, want: 0},
		{name: "negative", n: -4, want: 0},
		{name: "zero", n: 0, want: 0},
		{name: "one", n: 1, want: 1},
		{name: "two", n: 2, want: 1},
		{name: "three", n: 3, want: 1},
		{name: "four", n: 4, want: 2},
		{name: "eight", n: 8, want: 2},
		{name: "nine", n: 9, want: 3},
		{name: "fifteen", n: 15, want: 3},
		{name: "sixteen", n: 16, want: 4},
		{name: "twenty four", n: 24, want: 4},
		{name: "twenty five", n: 25, want: 5},
		{name: "maximum int", n: maxInt, want: int(new(big.Int).Sqrt(big.NewInt(int64(maxInt))).Int64())},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Isqrt(tt.n); got != tt.want {
				t.Fatalf("Isqrt(%d) = %d, want %d", tt.n, got, tt.want)
			}
		})
	}
}
