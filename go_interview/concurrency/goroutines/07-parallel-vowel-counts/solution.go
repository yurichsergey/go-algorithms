//go:build solution

package exercise

import (
	"strings"
	"sync"
)

// ParallelVowelCounts returns a map from each word to the number of vowels it
// contains (a, e, i, o, u). The counts are computed in goroutines, but the map
// must only be written by one goroutine, because concurrent map writes crash
// the program. For no words it returns an empty, non-nil map.
func ParallelVowelCounts(words []string) map[string]int {
	counts := make([]int, len(words)) // each goroutine writes only its own element

	var wg sync.WaitGroup
	for i, w := range words {
		wg.Add(1)
		go func() {
			defer wg.Done()
			counts[i] = countVowels(w)
		}()
	}
	wg.Wait()

	result := make(map[string]int, len(words))
	for i, w := range words {
		result[w] = counts[i]
	}
	return result
}

func countVowels(s string) int {
	n := 0
	for _, r := range s {
		if strings.ContainsRune("aeiou", r) {
			n++
		}
	}
	return n
}
