//go:build solution

package exercise

import "sync"

// ParallelMap returns a new slice where result[i] = f(in[i]). It calls f in
// one goroutine per element, and the result keeps the order of in. For an
// empty in it returns an empty, non-nil slice.
func ParallelMap(in []int, f func(int) int) []int {
	out := make([]int, len(in))

	var wg sync.WaitGroup
	for i, v := range in {
		wg.Add(1)
		go func() {
			defer wg.Done()
			out[i] = f(v)
		}()
	}
	wg.Wait()
	return out
}
