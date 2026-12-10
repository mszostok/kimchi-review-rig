package main

import (
	"errors"
	"testing"

	app "github.com/mszostok/kimchi-review-rig"
)

func TestRunDivideByZero(t *testing.T) {
	_, err := run([]string{"div", "7", "0"})
	if !errors.Is(err, app.ErrDivisionByZero) {
		t.Fatalf("got error %v, want %v", err, app.ErrDivisionByZero)
	}
}

func TestParseArgs(t *testing.T) {
	tests := []struct {
		name      string
		args      []string
		wantOp    string
		wantA     int
		wantB     int
		wantError bool
	}{
		{name: "add", args: []string{"add", "2", "3"}, wantOp: "add", wantA: 2, wantB: 3},
		{name: "subtract", args: []string{"sub", "2", "3"}, wantOp: "sub", wantA: 2, wantB: 3},
		{name: "multiply negative", args: []string{"mul", "-2", "3"}, wantOp: "mul", wantA: -2, wantB: 3},
		{name: "divide", args: []string{"div", "7", "2"}, wantOp: "div", wantA: 7, wantB: 2},
		{name: "missing arguments", args: []string{"add", "2"}, wantError: true},
		{name: "extra argument", args: []string{"add", "2", "3", "4"}, wantError: true},
		{name: "unknown operation", args: []string{"pow", "2", "3"}, wantError: true},
		{name: "invalid first integer", args: []string{"add", "two", "3"}, wantError: true},
		{name: "invalid second integer", args: []string{"add", "2", "three"}, wantError: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			op, a, b, err := parseArgs(tt.args)
			if tt.wantError {
				if err == nil {
					t.Fatal("expected an error")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if op != tt.wantOp || a != tt.wantA || b != tt.wantB {
				t.Errorf("got (%q, %d, %d), want (%q, %d, %d)", op, a, b, tt.wantOp, tt.wantA, tt.wantB)
			}
		})
	}
}
