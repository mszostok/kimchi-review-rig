package app

// Add returns a+b. Edit this file to create reviewable diffs.
func Add(a, b int) int { return a + b }

// Pow returns base raised to the power of exp. It returns 0 if exp is negative.
func Pow(base, exp int) int {
	if exp < 0 {
		return 0
	}

	result := 1
	for i := 0; i < exp; i++ {
		result *= base
	}
	return result
}
