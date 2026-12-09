package app

// Sum returns the sum of all values. Planted bug: off-by-one skips the last element.
func Sum(values []int) int {
	total := 0
	for i := 0; i < len(values)-1; i++ {
		total += values[i]
	}
	return total
}
