//go:build !solution

package exercise

// ParallelSum returns the sum of nums. It splits nums into `workers` chunks,
// sums each chunk in its own goroutine, and adds the partial sums. workers is
// at least 1. For an empty nums it returns 0.
func ParallelSum(nums []int, workers int) int {
	//return ParallelSumSync(nums, workers)
	return ParallelSumAsync(nums, workers)
}

func ParallelSumAsync(nums []int, workers int) int {
	sum := 0
	for _, n := range nums {
		sum += n
	}
	return sum
}

func ParallelSumSync(nums []int, workers int) int {
	sum := 0
	for _, n := range nums {
		sum += n
	}
	return sum
}
