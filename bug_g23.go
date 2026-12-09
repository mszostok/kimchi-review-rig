package app

// Min returns the smaller value. Planted bug: returns the larger one.
func Min(a, b int) int { if a > b { return a }; return b }
