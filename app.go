package app

import "errors"

// Add returns a+b. Edit this file to create reviewable diffs.
func Add(a, b int) int { return a + b }

// Sub returns a-b.
func Sub(a, b int) int { return a - b }

// Mul returns a*b.
func Mul(a, b int) int { return a * b }

// Div returns a/b, or an error when b is zero.
func Div(a, b int) (int, error) {
	if b == 0 {
		return 0, errors.New("division by zero")
	}
	return a / b, nil
}
