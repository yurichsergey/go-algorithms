//go:build solution

package exercise

import "sync"

// ParallelSum returns the sum of nums. It splits nums into `workers` chunks,
// sums each chunk in its own goroutine, and adds the partial sums. workers is
// at least 1. For an empty nums it returns 0.
func ParallelSum(nums []int, workers int) int {
	chunk := (len(nums) + workers - 1) / workers
	partial := make([]int, workers) // each goroutine writes only its own element

	var wg sync.WaitGroup
	for w := range workers {
		start := min(w*chunk, len(nums))
		end := min(start+chunk, len(nums))
		wg.Add(1)
		go func() {
			defer wg.Done()
			for _, n := range nums[start:end] {
				partial[w] += n
			}
		}()
	}
	wg.Wait()

	total := 0
	for _, p := range partial {
		total += p
	}
	return total
}
