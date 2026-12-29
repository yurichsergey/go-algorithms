//go:build !solution

package exercise

import "sync"

// ParallelMap returns a new slice where result[i] = f(in[i]). It calls f in
// one goroutine per element, and the result keeps the order of in. For an
// empty in it returns an empty, non-nil slice.
func ParallelMap(in []int, f func(int) int) []int {
	res := make([]int, len(in))
	wg := sync.WaitGroup{}
	wg.Add(len(in))
	for i := range in {
		go func(i int) {
			defer wg.Done()
			res[i] = f(in[i])
		}(i)
	}
	wg.Wait()
	return res
}
