package exercise

import "testing"

func TestParallelSum(t *testing.T) {
	nums := make([]int, 1000)
	for i := range nums {
		nums[i] = i + 1 // 1 + 2 + ... + 1000
	}

	tests := []struct {
		name    string
		nums    []int
		workers int
		want    int
	}{
		{"empty", nil, 3, 0},
		{"one worker", []int{1, 2, 3}, 1, 6},
		{"more workers than values", []int{4, 5}, 10, 9},
		{"negatives", []int{-1, 2, -3, 4}, 2, 2},
		{"large", nums, 4, 500500},
		{"uneven chunks", nums, 7, 500500},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ParallelSum(tt.nums, tt.workers); got != tt.want {
				t.Errorf("ParallelSum(%d values, %d workers) = %d, want %d",
					len(tt.nums), tt.workers, got, tt.want)
			}
		})
	}
}
