package app

import (
	"errors"
	"testing"
)

func TestOperations(t *testing.T) {
	tests := []struct {
		name    string
		op      func(int, int) (int, error)
		a       int
		b       int
		want    int
		wantErr error
	}{
		{name: "add", op: func(a, b int) (int, error) { return Add(a, b), nil }, a: 2, b: 3, want: 5},
		{name: "subtract", op: func(a, b int) (int, error) { return Sub(a, b), nil }, a: 2, b: 3, want: -1},
		{name: "multiply", op: func(a, b int) (int, error) { return Mul(a, b), nil }, a: -2, b: 3, want: -6},
		{name: "divide", op: Div, a: 7, b: 2, want: 3},
		{name: "divide negative", op: Div, a: -7, b: 2, want: -3},
		{name: "divide by zero", op: Div, a: 7, b: 0, wantErr: ErrDivisionByZero},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.op(tt.a, tt.b)
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("got error %v, want %v", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tt.want {
				t.Errorf("got %d, want %d", got, tt.want)
			}
		})
	}
}
