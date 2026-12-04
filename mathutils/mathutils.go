package mathutils

// Add adds two integers and returns the result.
func Add(a, b int) int {
	return a + b
}

// Multiply multiplies two integers and returns the result.
func Multiply(a, b int) int {
	return a * b
}

// Average returns the arithmetic mean of nums.
// It returns 0 for an empty slice.
func Average(nums []int) float64 {
	if len(nums) == 0 {
		return 0
	}
	sum := 0
	for _, n := range nums {
		sum += n
	}
	return float64(sum / len(nums))
}
