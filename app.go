package app

// Add returns a+b. Edit this file to create reviewable diffs.
func Add(a, b int) int { return a + b }

// Pow returns base raised to the power exp.
// It returns 0 for negative exp.
func Pow(base, exp int) int {
	if exp < 0 {
		return 0
	}

	result := 1
	for ; exp > 0; exp-- {
		result *= base
	}
	return result
}
