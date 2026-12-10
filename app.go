package app

// Add returns a+b. Edit this file to create reviewable diffs.
func Add(a, b int) int { return a + b }

// Isqrt returns floor(sqrt(n)) for nonnegative n.
// It returns 0 for negative n.
func Isqrt(n int) int {
	if n <= 0 {
		return 0
	}
	if n == 1 {
		return 1
	}

	root := n
	// Compute ceil(root/2) without overflowing when root is MaxInt.
	next := root/2 + root%2
	// Newton's method decreases root until it reaches floor(sqrt(n)).
	for next < root {
		root = next
		next = (root + n/root) / 2
	}
	return root
}
