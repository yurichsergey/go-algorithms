# 06 — Parallel map

**Difficulty:** Easy · **Type:** Implement

**Files:** [folder](https://github.com/yurichsergey/go-interview/tree/main/topics/concurrency/goroutines/06-parallel-map) · [goroutines.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/goroutines/06-parallel-map/goroutines.go) · [goroutines_test.go](https://github.com/yurichsergey/go-interview/blob/main/topics/concurrency/goroutines/06-parallel-map/goroutines_test.go)

## Task

In `goroutines.go`, implement:

- `ParallelMap(in []int, f func(int) int) []int` — return a new slice where `result[i] = f(in[i])`. Call `f` in one goroutine per element. The order of the result must match `in`, even though the goroutines finish in any order. For an empty `in`, return an empty, non-nil slice.

Do not change the signature.

## Run the tests

```bash
go test ./topics/concurrency/goroutines/06-parallel-map
```

The tests fail until you implement the function.

## Hints

- Create the result with `make([]int, len(in))` before you start the goroutines.
- Each goroutine writes only to its own index, so the order is kept without a lock.
- `wg.Wait()` before you return.

<details markdown="1">
<summary>Answer</summary>

**Explanation**

- Writing to `out[i]` in each goroutine keeps the input order. A channel would deliver results in finish order, which is not what the spec asks for.
- Each goroutine uses a different index, so the writes do not overlap and need no lock.
- `make([]int, len(in))` returns an empty, non-nil slice when `in` is empty, which the spec requires.

```go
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
```

The same code is in `solution.go`. Check it with `go test -tags solution ./topics/concurrency/goroutines/06-parallel-map`.

</details>
