package app

import "testing"

func TestIsEven(t *testing.T) {
	tests := []struct {
		name string
		a    int
		want bool
	}{
		{name: "positive even", a: 4, want: true},
		{name: "positive odd", a: 3, want: false},
		{name: "zero", a: 0, want: true},
		{name: "negative even", a: -4, want: true},
		{name: "negative odd", a: -3, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsEven(tt.a); got != tt.want {
				t.Errorf("IsEven(%d) = %t, want %t", tt.a, got, tt.want)
			}
		})
	}
}
