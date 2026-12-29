# 07 — Parallel vowel counts

**Difficulty:** Easy · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/goroutines/07-parallel-vowel-counts) · [goroutines.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/goroutines/07-parallel-vowel-counts/goroutines.go) · [goroutines_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/goroutines/07-parallel-vowel-counts/goroutines_test.go)

## Task

In `goroutines.go`, implement:

- `ParallelVowelCounts(words []string) map[string]int` — return a map from each word to the number of vowels in it (`a`, `e`, `i`, `o`, `u`). Compute the counts in goroutines, one per word. For no words, return an empty, non-nil map.

The map itself is the important part of this exercise. Do not write to it from the goroutines. Concurrent writes to a map crash the program with `fatal error: concurrent map writes`. Collect the counts somewhere else first, then build the map after every goroutine has finished.

Do not change the signature.

## Run the tests

```bash
go test ./topics/concurrency/goroutines/07-parallel-vowel-counts
```

The tests fail until you implement the function.

## Hints

- A slice indexed by position works well for the per-goroutine results, the same way as in exercise 06.
- Count vowels with a `for _, r := range s` loop, or with `strings.ContainsRune`.
- Build the map in a plain loop after `wg.Wait()`.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- The goroutines write only to `counts[i]`. Each index is separate, so no lock is needed.
- The map is built in one goroutine (the caller) after the WaitGroup. Only one goroutine writes to it, so there is no concurrent map write.
- Compare this with the map exercises: maps are not safe for concurrent writes. Exercise 19 in the maps topic shows the crash, and the sync.Map / mutex exercise in the same topic shows the fix.

```go
func ParallelVowelCounts(words []string) map[string]int {
	counts := make([]int, len(words))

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
```

The same code is in `solution.go`, with a small `countVowels` helper. Check it with `go test -tags solution ./topics/concurrency/goroutines/07-parallel-vowel-counts`.

</details>
