//go:build !solution

package exercise

import (
	"sync"
	"sync/atomic"
)

// ParallelSum returns the sum of nums. It splits nums into `workers` chunks,
// sums each chunk in its own goroutine, and adds the partial sums. workers is
// at least 1. For an empty nums it returns 0.
func ParallelSum(nums []int, workers int) int {
	//return ParallelSumSync(nums, workers)
	//return ParallelSumAsync(nums, workers)
	return ParallelSumAsync2(nums, workers)
}

func ParallelSumAsync2(nums []int, workers int) int {
	chunk := len(nums) / workers
	if len(nums)%workers != 0 {
		chunk++
	}
	var sumFull atomic.Int64
	var wg sync.WaitGroup
	wg.Add(workers)
	for w := range workers {
		go func(w int) {
			defer wg.Done()
			sum := 0

			start := min(w*chunk, len(nums))
			stop := min((w+1)*chunk, len(nums))
			for _, n := range nums[start:stop] {
				sum += n
			}
			sumFull.Add(int64(sum))
		}(w)
	}
	wg.Wait()
	return int(sumFull.Load())
}

func ParallelSumAsync(nums []int, workers int) int {
	chunk := len(nums) / workers
	if len(nums)%workers != 0 {
		chunk++
	}
	var sumFull atomic.Int64
	var wg sync.WaitGroup
	wg.Add(workers)
	for w := range workers {
		go func(w int) {
			defer wg.Done()
			sum := 0
			for i := w * chunk; i < min((w+1)*chunk, len(nums)); i++ {
				sum += nums[i]
			}
			sumFull.Add(int64(sum))
		}(w)
	}
	wg.Wait()
	return int(sumFull.Load())
}

func ParallelSumSync(nums []int, workers int) int {
	sum := 0
	for _, n := range nums {
		sum += n
	}
	return sum
}
