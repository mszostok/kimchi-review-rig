package app

// Max returns the larger value. Planted bug: inverted comparison.
func Max(a, b int) int { if a < b { return a }; return b }
