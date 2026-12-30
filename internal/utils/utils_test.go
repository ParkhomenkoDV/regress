package utils

import (
	"testing"
)

func TestIsMap(t *testing.T) {
	tests := []struct {
		v    any
		name string
		want bool
	}{
		{nil, "nil", false},
		{map[string]any{}, "map[string]any пустая", true},
		{map[string]any{"a": 1}, "map[string]any с данными", true},
		{map[string]string{"a": "b"}, "map[string]string", false},
		{map[int]any{1: "a"}, "map[int]any", false},
		{[]any{}, "slice", false},
		{42, "int", false},
		{"hello", "string", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsMap(tt.v); got != tt.want {
				t.Errorf("IsMap(%v) = %v, want %v", tt.v, got, tt.want)
			}
		})
	}
}

func TestIsSlice(t *testing.T) {
	tests := []struct {
		v    any
		name string
		want bool
	}{
		{nil, "nil", false},
		{[]any{}, "[]any пустой", true},
		{[]any{1, "a"}, "[]any с данными", true},
		{[]int{1, 2}, "[]int", false},
		{[]string{"a"}, "[]string", false},
		{map[string]any{}, "map", false},
		{10, "int", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsSlice(tt.v); got != tt.want {
				t.Errorf("IsSlice(%v) = %v, want %v", tt.v, got, tt.want)
			}
		})
	}
}

func TestIsSimpleSlice(t *testing.T) {
	tests := []struct {
		name  string
		slice []any
		want  bool
	}{
		{"nil слайс", nil, true},
		{"пустой слайс", []any{}, true},
		{"только простые типы", []any{1, "a", true, 3.14, nil}, true},
		{"содержит map", []any{1, map[string]any{"a": 1}}, false},
		{"содержит slice", []any{1, []any{2}}, false},
		{"содержит структуру", []any{1, struct{}{}}, false},
		{"все числа разных типов", []any{int8(1), uint16(2), float32(3.0)}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsSimpleSlice(tt.slice); got != tt.want {
				t.Errorf("IsSimpleSlice(%v) = %v, want %v", tt.slice, got, tt.want)
			}
		})
	}
}

func TestIsEqualSimpleSlices(t *testing.T) {
	tests := []struct {
		name string
		a    []any
		b    []any
		want bool
	}{
		{"оба nil", nil, nil, true},
		{"оба пустые", []any{}, []any{}, true},
		{"равные значения", []any{1, "a", true}, []any{1, "a", true}, true},
		{"разная длина", []any{1, 2}, []any{1}, false},
		{"разные значения", []any{1, "a"}, []any{2, "a"}, false},
		{"разные типы (числа)", []any{1, 2}, []any{1.0, 2.0}, false}, // 1.0 != 1 (int vs float) – false, т.к. используется ==
		{"nil vs пустой", nil, []any{}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got, _ := IsEqualSimpleSlices(tt.a, tt.b); got != tt.want {
				t.Errorf("IsEqualSimpleSlices(%v, %v) = %v, want %v", tt.a, tt.b, got, tt.want)
			}
		})
	}
}

func TestIsEqual(t *testing.T) {
	tests := []struct {
		a    any
		b    any
		name string
		want bool
	}{
		// nil случаи
		{nil, nil, "nil, nil", true},
		{nil, 1, "nil, not nil", false},
		{1, nil, "not nil, nil", false},

		// простые типы
		{"abc", "abc", "string равные", true},
		{"abc", "def", "string разные", false},
		{true, true, "bool равные", true},
		{true, false, "bool разные", false},

		// числа: сравнение через fmt.Sprintf, поэтому int и float с одинаковым значением равны
		{5, 5, "int равные", true},
		{5, 6, "int разные", false},
		{5, 5.0, "int vs float равные", true},
		{5, 5.1, "int vs float разные", false},
		{5, "5", "int vs string", false}, // не числа, а строка – false

		// слайсы
		{[]any{}, []any{}, "slice пустые", true},
		{[]any(nil), []any{}, "slice nil vs пустой", true}, // nil slice считается равным пустому? По логике: len(nil)=0, len(empty)=0, цикл не идет => true
		{[]any{1, "a", true}, []any{1, "a", true}, "slice одинаковые простые", true},
		{[]any{1, 2}, []any{1, 3}, "slice разные значения", false},
		{[]any{1}, []any{1, 2}, "slice разная длина", false},
		{[]any{1, []any{2, 3}}, []any{1, []any{2, 3}}, "slice вложенные", true},
		{[]any{1, []any{2, 4}}, []any{1, []any{2, 3}}, "slice вложенные разные", false},

		// карты
		{map[string]any{}, map[string]any{}, "map пустые", true},
		{map[string]any(nil), map[string]any{}, "map nil vs пустая", true}, // аналогично
		{map[string]any{"a": 1, "b": "x"}, map[string]any{"a": 1, "b": "x"}, "map одинаковые", true},
		{map[string]any{"a": 1}, map[string]any{"b": 1}, "map разные ключи", false},
		{map[string]any{"a": 1}, map[string]any{"a": 2}, "map разные значения", false},
		{map[string]any{"a": map[string]any{"b": 1}}, map[string]any{"a": map[string]any{"b": 1}}, "map вложенные", true},
		{map[string]any{"a": map[string]any{"b": 1}}, map[string]any{"a": map[string]any{"b": 2}}, "map вложенные разные", false},

		// смешанные типы
		{map[string]any{}, []any{}, "map vs slice", false},
		{42, 42.0, "int vs float равные", true},
		{uint(10), 10, "uint vs int", true},
		{int8(3), int64(3), "int8 vs int64", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsEqual(tt.a, tt.b); got != tt.want {
				t.Errorf("IsEqual(%v, %v) = %v, want %v", tt.a, tt.b, got, tt.want)
			}
		})
	}
}
