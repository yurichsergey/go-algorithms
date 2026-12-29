//go:build !solution

package exercise

import "sync"

// ParallelVowelCounts returns a map from each word to the number of vowels it
// contains (a, e, i, o, u). The counts are computed in goroutines, but the map
// must only be written by one goroutine, because concurrent map writes crash
// the program. For no words it returns an empty, non-nil map.
func ParallelVowelCounts(words []string) map[string]int {
	//return ParallelVowelCountsSync(words)
	return ParallelVowelCountsAsync(words)
}

func ParallelVowelCountsAsync(words []string) map[string]int {
	type MapAsync struct {
		l sync.RWMutex
		m map[string]int
	}

	m := MapAsync{m: make(map[string]int)}
	vowels := map[rune]struct{}{'a': {}, 'e': {}, 'i': {}, 'o': {}, 'u': {}}

	countVowel := func(w string, vowels map[rune]struct{}, m *MapAsync, wg *sync.WaitGroup) {
		defer wg.Done()
		count := 0
		for _, r := range []rune(w) {
			if _, ok := vowels[r]; ok {
				count += 1
			}
		}
		m.l.Lock()
		m.m[w] = count
		defer m.l.Unlock()
	}
	wg := sync.WaitGroup{}
	for _, w := range words {
		wg.Add(1)
		go countVowel(w, vowels, &m, &wg)
	}
	wg.Wait()
	return m.m
}

func ParallelVowelCountsSync(words []string) map[string]int {
	m := make(map[string]int)
	vowels := map[rune]struct{}{'a': {}, 'e': {}, 'i': {}, 'o': {}, 'u': {}}

	for _, w := range words {

		if _, ok := m[w]; ok {
			continue
		}
		m[w] = 0

		for _, r := range []rune(w) {
			if _, ok := vowels[r]; ok {
				m[w] += 1
			}
		}
	}
	return m
}
