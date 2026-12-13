// [file name]: utils_bench_test.go
package utils_test

import (
	"regress/internal/utils"
	"testing"
)

func BenchmarkIsMap(b *testing.B) {
	m := map[string]any{"key": "value"}

	for b.Loop() {
		utils.IsMap(m)
	}
}

func BenchmarkIsSlice(b *testing.B) {
	slice := []any{1, 2, 3, "test"}

	for b.Loop() {
		utils.IsSlice(slice)
	}
}

func BenchmarkIsSimpleSlice(b *testing.B) {
	testCases := []struct {
		name  string
		slice []any
	}{
		{"simple_int", []any{1, 2, 3, 4}},
		{"simple_string", []any{"a", "b", "c"}},
		{"mixed", []any{1, "test", map[string]any{"key": "value"}}},
		{"large_simple", make([]any, 1000)},
	}

	for _, tc := range testCases {
		b.Run(tc.name, func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				utils.IsSimpleSlice(tc.slice)
			}
		})
	}
}

func BenchmarkIsEqual(b *testing.B) {
	testCases := []struct {
		a    any
		b    any
		name string
	}{
		{42, 42, "int_equal"},
		{42, 43, "int_not_equal"},
		{"hello", "hello", "string_equal"},
		{"hello", "world", "string_not_equal"},
		{[]any{1, 2, 3}, []any{1, 2, 3}, "slice_equal"},
		{[]any{1, 2, 3}, []any{1, 2, 4}, "slice_not_equal"},
		{map[string]any{"key": "value"}, map[string]any{"key": "value"}, "map_equal"},
		{map[string]any{"key": "value"}, map[string]any{"key": "value2"}, "map_not_equal"},
	}

	for _, tc := range testCases {
		b.Run(tc.name, func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				utils.IsEqual(tc.a, tc.b)
			}
		})
	}
}

func BenchmarkIsEqualSimpleSlices(b *testing.B) {
	small1 := []any{1, 2, 3}
	small2 := []any{1, 2, 4}
	large1 := make([]any, 1000)
	large2 := make([]any, 1000)
	for i := 0; i < 1000; i++ {
		large1[i] = i
		large2[i] = i
	}
	large2[500] = 999 // Одно различие

	b.Run("small_equal", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			utils.IsEqualSimpleSlices(small1, small1)
		}
	})

	b.Run("small_not_equal", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			utils.IsEqualSimpleSlices(small1, small2)
		}
	})

	b.Run("large_equal", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			utils.IsEqualSimpleSlices(large1, large1)
		}
	})

	b.Run("large_not_equal", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			utils.IsEqualSimpleSlices(large1, large2)
		}
	})
}
