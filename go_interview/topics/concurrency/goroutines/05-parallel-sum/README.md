# 05 — Parallel sum

**Difficulty:** Easy · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/goroutines/05-parallel-sum) · [goroutines.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/goroutines/05-parallel-sum/goroutines.go) · [goroutines_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/goroutines/05-parallel-sum/goroutines_test.go)

## Task

In `goroutines.go`, implement:

- `ParallelSum(nums []int, workers int) int` — return the sum of `nums`. Split `nums` into `workers` chunks, sum each chunk in its own goroutine, then add the partial sums. `workers` is at least 1. An empty `nums` gives `0`.

Do not change the signature. The result must be correct even when `workers` is larger than `len(nums)`, or when the chunks are not the same size.

## Run the tests

```bash
go test ./topics/concurrency/goroutines/05-parallel-sum
```

The tests fail until you implement the function.

## Hints

- Chunk size: `(len(nums) + workers - 1) / workers` rounds up, so the chunks cover all of `nums`.
- Clamp the chunk bounds with `min(..., len(nums))`. Without it, an index can go past the end when there are more workers than values.
- Give each goroutine its own slot in a `partial` slice. That way the goroutines never write to the same variable.
- Use a `sync.WaitGroup` to wait before you read `partial`.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- Each goroutine writes only to `partial[w]`, so there is no data race and no lock is needed. The WaitGroup makes sure all writes are finished before `partial` is read.
- `min` keeps the bounds inside `nums`. Without it, the last workers could slice past the end of the slice.
- The loop variable `w` is per iteration (Go 1.22), so each goroutine sees its own `w`.

```go
func ParallelSum(nums []int, workers int) int {
	chunk := (len(nums) + workers - 1) / workers
	partial := make([]int, workers)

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
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/concurrency/goroutines/05-parallel-sum`.

</details>
