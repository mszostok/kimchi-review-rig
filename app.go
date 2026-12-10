package app

// Add returns a+b. Edit this file to create reviewable diffs.
func Add(a, b int) int { return a + b }

// Clamp returns v constrained to the inclusive range [lo, hi].
func Clamp(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
