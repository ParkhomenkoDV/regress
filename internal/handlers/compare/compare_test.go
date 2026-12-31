package compare

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"regress/internal/shared"
	"regress/internal/storage"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestFindDifferences(t *testing.T) {
	tests := []struct {
		name   string
		before storage.DB
		after  storage.DB
		want   []shared.Difference
	}{
		{
			name:   "оба пустые",
			before: storage.DB{},
			after:  storage.DB{},
			want:   []shared.Difference{},
		},
		{
			name:   "только в before",
			before: storage.DB{"a": 1},
			after:  storage.DB{},
			want: []shared.Difference{
				{Field: "a", Before: 1, After: nil},
			},
		},
		{
			name:   "только в after",
			before: storage.DB{},
			after:  storage.DB{"a": 1},
			want: []shared.Difference{
				{Field: "a", Before: nil, After: 1},
			},
		},
		{
			name:   "идентичные",
			before: storage.DB{"a": 1, "b": "x"},
			after:  storage.DB{"a": 1, "b": "x"},
			want: []shared.Difference{
				{Field: "a", Before: 1, After: 1},
				{Field: "b", Before: "x", After: "x"},
			},
		},
		{
			name:   "изменение простого поля",
			before: storage.DB{"a": 1},
			after:  storage.DB{"a": 2},
			want: []shared.Difference{
				{Field: "a", Before: 1, After: 2},
			},
		},
		{
			name:   "число разных типов равно",
			before: storage.DB{"a": 1},
			after:  storage.DB{"a": float64(1)},
			want: []shared.Difference{
				{Field: "a", Before: 1, After: float64(1)},
			},
		},
		{
			name:   "вложенные карты",
			before: storage.DB{"u": map[string]any{"name": "a", "age": 1}},
			after:  storage.DB{"u": map[string]any{"name": "a", "age": 2}},
			want: []shared.Difference{
				{Field: "u.name", Before: "a", After: "a"},
				{Field: "u.age", Before: 1, After: 2},
			},
		},
		{
			name:   "тип значения сменился",
			before: storage.DB{"a": map[string]any{"x": 1}},
			after:  storage.DB{"a": []any{1}},
			want: []shared.Difference{
				{Field: "a", Before: map[string]any{"x": 1}, After: []any{1}},
			},
		},
		{
			name:   "простые срезы равны",
			before: storage.DB{"a": []any{1, 2, 3}},
			after:  storage.DB{"a": []any{1, 2, 3}},
			want: []shared.Difference{
				{Field: "a", Before: []any{1, 2, 3}, After: []any{1, 2, 3}},
			},
		},
		{
			name:   "простые срезы разные — целиком",
			before: storage.DB{"a": []any{1, 2, 3}},
			after:  storage.DB{"a": []any{1, 2, 4}},
			want: []shared.Difference{
				{Field: "a", Before: []any{1, 2, 3}, After: []any{1, 2, 4}},
			},
		},
		{
			name:   "разная длина простых срезов",
			before: storage.DB{"a": []any{1}},
			after:  storage.DB{"a": []any{1, 2}},
			want: []shared.Difference{
				{Field: "a", Before: []any{1}, After: []any{1, 2}},
			},
		},
		{
			name:   "сложные элементы по индексам",
			before: storage.DB{"a": []any{map[string]any{"x": 1}}},
			after:  storage.DB{"a": []any{map[string]any{"x": 2}}},
			want: []shared.Difference{
				{Field: "a[0].x", Before: 1, After: 2},
			},
		},
		{
			// При разной длине срез считается «простым» целиком — различие
			// фиксируется одним полем без разбивки по индексам.
			name:   "смешанный срез разной длины",
			before: storage.DB{"a": []any{1, 2, 3}},
			after:  storage.DB{"a": []any{1, map[string]any{"x": 1}}},
			want: []shared.Difference{
				{Field: "a", Before: []any{1, 2, 3}, After: []any{1, map[string]any{"x": 1}}},
			},
		},
		{
			name:   "лишний элемент сложного среза",
			before: storage.DB{"a": []any{map[string]any{"x": 1}, map[string]any{"x": 1}}},
			after:  storage.DB{"a": []any{map[string]any{"x": 1}}},
			want: []shared.Difference{
				{Field: "a", Before: []any{map[string]any{"x": 1}, map[string]any{"x": 1}}, After: []any{map[string]any{"x": 1}}},
			},
		},
		{
			// Вложенные срезы сравниваются через обёртку map[string]any{"": ...},
			// из-за чего в пути появляется лишний сегмент с точкой.
			name:   "вложенные срезы — путь с пустым сегментом",
			before: storage.DB{"a": []any{[]any{1, 2}}},
			after:  storage.DB{"a": []any{[]any{1, 3}}},
			want: []shared.Difference{
				{Field: "a[0].", Before: []any{1, 2}, After: []any{1, 3}},
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := findDifferences(test.before, test.after, "")
			slices.SortFunc(got, func(a, b shared.Difference) int { return strings.Compare(a.Field, b.Field) })
			slices.SortFunc(test.want, func(a, b shared.Difference) int { return strings.Compare(a.Field, b.Field) })
			if !slices.EqualFunc(got, test.want, sameDifference) {
				t.Errorf("findDifferences() = %+v, want %+v", got, test.want)
			}
		})
	}
}

// TestFindDifferencesExistenceFlags проверяет, что findDifferences различает
// «ключа нет» и «значение null». Без флага gotExistence в отчёте пришёл бы
// «было null, стало 5» за добавление поля и «было 5, стало null» за удаление значения.
func TestFindDifferencesExistenceFlags(t *testing.T) {
	tests := []struct {
		before           storage.DB
		after            storage.DB
		name             string
		wantExistsBefore bool
		wantExistsAfter  bool
	}{
		{
			name:             "null в обеих сторонах",
			before:           storage.DB{"a": nil},
			after:            storage.DB{"a": nil},
			wantExistsBefore: true,
			wantExistsAfter:  true,
		},
		{
			name:             "значение становится null",
			before:           storage.DB{"a": 1},
			after:            storage.DB{"a": nil},
			wantExistsBefore: true,
			wantExistsAfter:  true,
		},
		{
			name:             "null становится значением",
			before:           storage.DB{"a": nil},
			after:            storage.DB{"a": 1},
			wantExistsBefore: true,
			wantExistsAfter:  true,
		},
		{
			name:             "ключа нет в before",
			before:           storage.DB{},
			after:            storage.DB{"a": nil},
			wantExistsBefore: false,
			wantExistsAfter:  true,
		},
		{
			name:             "ключа нет в after",
			before:           storage.DB{"a": nil},
			after:            storage.DB{},
			wantExistsBefore: true,
			wantExistsAfter:  false,
		},
		{
			name:             "лишний элемент среза",
			before:           storage.DB{"a": []any{nil}},
			after:            storage.DB{"a": []any{1}},
			wantExistsBefore: true,
			wantExistsAfter:  true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := findDifferences(test.before, test.after, "")
			if len(got) == 0 {
				t.Fatal("ожидалось хотя бы одно различие")
			}
			for _, diff := range got {
				if diff.ExistsBefore != test.wantExistsBefore {
					t.Errorf("поле %s: BeforeExists = %v, want %v", diff.Field, diff.ExistsBefore, test.wantExistsBefore)
				}
				if diff.ExistsAfter != test.wantExistsAfter {
					t.Errorf("поле %s: AfterExists = %v, want %v", diff.Field, diff.ExistsAfter, test.wantExistsAfter)
				}
			}
		})
	}
}

// TestJSONs проверяет контракт верхнего уровня: все входные файлы попадают в результат,
// // отмена контекста не приводит к зависанию или потере результата.
func TestJSONs(t *testing.T) {
	t.Run("все файлы в результате", func(t *testing.T) {
		beforeFile, afterFile := writePair(t, storage.DB{"a": 1, "same": "x"}, storage.DB{"a": 2, "same": "x"})
		onlyBefore := writeOnly(t, "only_before.json", storage.DB{"b": 1})
		onlyAfter := writeOnly(t, "only_after.json", storage.DB{"c": 1})

		got := JSONs(context.Background(),
			map[string]string{"pair.json": beforeFile, "only_before.json": onlyBefore},
			map[string]string{"pair.json": afterFile, "only_after.json": onlyAfter},
			2,
		)

		names := make([]string, 0, len(got))
		byName := make(map[string]shared.Comparison, len(got))
		for _, comparison := range got {
			names = append(names, comparison.FileName)
			byName[comparison.FileName] = comparison
		}

		slices.Sort(names)
		if want := []string{"only_after.json", "only_before.json", "pair.json"}; !slices.Equal(names, want) {
			t.Fatalf("имена файлов = %v, want %v", names, want)
		}

		pair := byName["pair.json"]
		if !pair.ExistsInBoth() {
			t.Error("pair.json: ExistsInBoth() = false")
		}

		// Файлы, отсутствующие с одной стороны, помечаются флагами существования.
		// Это текущее поведение: флаги выставляются только при успехе чтения,
		// // а чтение пути "" завершается ошибкой.
		if only := byName["only_before.json"]; only.ExistsBefore || only.ExistsAfter {
			t.Errorf("only_before.json: флаги существования = %v/%v, want false/false (текущее поведение)",
				only.ExistsBefore, only.ExistsAfter)
		}
		if only := byName["only_after.json"]; only.ExistsBefore || only.ExistsAfter {
			t.Errorf("only_after.json: флаги существования = %v/%v, want false/false (текущее поведение)",
				only.ExistsBefore, only.ExistsAfter)
		}
	})

	t.Run("отмена контекста", func(t *testing.T) {
		beforeFile, afterFile := writePair(t, storage.DB{"a": 1}, storage.DB{"a": 2})

		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		done := make(chan []shared.Comparison, 1)
		go func() {
			done <- JSONs(ctx, map[string]string{"a.json": beforeFile}, map[string]string{"a.json": afterFile}, 1)
		}()

		select {
		case got := <-done:
			if len(got) != 1 {
				t.Errorf("отменённый контекст: получено %d сравнений, want 1", len(got))
			}
		case <-time.After(5 * time.Second):
			t.Fatal("JSONs не завершилась после отмены контекста")
		}
	})
}

// sameDifference сравнивает различие: Before/After — интерфейсы, которые содержат
// slice и map, поэтому прямое == неприменимо.
func sameDifference(a, b shared.Difference) bool {
	return a.Field == b.Field &&
		reflect.DeepEqual(normalize(a.Before), normalize(b.Before)) &&
		reflect.DeepEqual(normalize(a.After), normalize(b.After))
}

// normalize приводит []any к фиксированному представлению, сравниваемому через DeepEqual.
func normalize(v any) any {
	if slice, ok := v.([]any); ok {
		return slices.Clone(slice)
	}
	return v
}

func writePair(t *testing.T, before, after storage.DB) (beforePath, afterPath string) {
	t.Helper()

	dir := t.TempDir()
	beforePath = filepath.Join(dir, "pair.json")
	afterPath = filepath.Join(t.TempDir(), "pair.json")

	writeJSON(t, beforePath, before)
	writeJSON(t, afterPath, after)

	return beforePath, afterPath
}

func writeOnly(t *testing.T, name string, db storage.DB) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), name)
	writeJSON(t, path, db)

	return path
}

func writeJSON(t *testing.T, path string, db storage.DB) {
	t.Helper()

	if err := os.WriteFile(path, []byte(mustMarshal(t, db)), 0644); err != nil {
		t.Fatalf("не удалось записать %s: %v", path, err)
	}
}

func mustMarshal(t *testing.T, db storage.DB) string {
	t.Helper()

	data, err := json.Marshal(db)
	if err != nil {
		t.Fatalf("не удалось сериализовать фикстуру: %v", err)
	}

	return string(data)
}
