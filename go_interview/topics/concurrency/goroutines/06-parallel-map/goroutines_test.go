package exercise

import (
	"reflect"
	"sync/atomic"
	"testing"
)

func TestParallelMap(t *testing.T) {
	square := func(x int) int { return x * x }

	tests := []struct {
		name string
		in   []int
		want []int
	}{
		{"empty", []int{}, []int{}},
		{"one", []int{3}, []int{9}},
		{"order kept", []int{1, 2, 3, 4, 5}, []int{1, 4, 9, 16, 25}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ParallelMap(tt.in, square); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("ParallelMap(%v) = %v, want %v", tt.in, got, tt.want)
			}
		})
	}
}

func TestParallelMapCallsEachOnce(t *testing.T) {
	var calls atomic.Int64
	ParallelMap([]int{1, 2, 3, 4}, func(x int) int {
		calls.Add(1)
		return x
	})
	if got := calls.Load(); got != 4 {
		t.Errorf("f was called %d times, want 4", got)
	}
}
