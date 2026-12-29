package exercise

import (
	"reflect"
	"testing"
)

func TestParallelVowelCounts(t *testing.T) {
	tests := []struct {
		name  string
		words []string
		want  map[string]int
	}{
		{"none", nil, map[string]int{}},
		{"one", []string{"go"}, map[string]int{"go": 1}},
		{
			"several",
			[]string{"queue", "rhythm", "education"},
			map[string]int{"queue": 4, "rhythm": 0, "education": 5},
		},
		{"repeated word", []string{"go", "go"}, map[string]int{"go": 1}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ParallelVowelCounts(tt.words); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("ParallelVowelCounts(%v) = %v, want %v", tt.words, got, tt.want)
			}
		})
	}
}
