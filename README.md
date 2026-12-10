# Regress = инструмент сравнения JSON файлов

**Regress** — мощная утилита для сравнения JSON файлов, которая помогает находить различия между двумя версиями данных и экспортировать результаты в удобном формате Excel.

![](./assets/images/testing.png)

## Requirements

- Go 1.25 или выше

## Usage

1. Создать директорию `before` и положи туда JSON файлы
1. Создай директорию `after` и положи туда **одноименные** JSON файлы
1. Запусти скрипт командой

```bash
go run regress.go [-before=S] [-after=S] [-all] [-workers=N]
```

Флаг       | Описание                                      | По умолчанию
-----------|-----------------------------------------------|-------------
`-before`  | Директория с JSON-файлами **ДО** изменений    | `before`
`-after`   | Директория с JSON-файлами **ПОСЛЕ** изменений | `after`
`-all`     | Показывать все поля даже без изменений        | `false`
`-workers` | Количество параллельных воркеров обработки    | количетсво ядер CPU


## Build

```bash
go build -o regress regress.go
./regress
```

## Install

```bash
go install
```

## Schema
```
before/      after/
| 1.json -   | 1.json -
| 2.json  |  | 2.json  |
| 3.json  |  | 3.json  |
| ...     |  | ...     |
          |            |  
          v            v
         ----------------
        | i.json  i.json |
        |    |       |   |
        |    v       v   |
        |    UnMarshal   | gorutine
        |      |   |     |
        |      v   v     |
        |     Compare    |
         ----------------
                 |
                 v
         comparison.xlsx
```

## Benchmark

```
goos: darwin
goarch: arm64
pkg: regress/internal/handlers/compare
cpu: Apple M4
BenchmarkJSONs/workers_1-10         7376            169842 ns/op           90005 B/op       2239 allocs/op
BenchmarkJSONs/workers_4-10        12402            107343 ns/op           95442 B/op       2248 allocs/op
BenchmarkJSONs/workers_8-10        10000            109264 ns/op           97235 B/op       2257 allocs/op
BenchmarkJSONs/workers_@-10        10000            104543 ns/op           97890 B/op       2273 allocs/op
BenchmarkFindDifferences/simple-10               2811354               408.5 ns/op           208 B/op          3 allocs/op
BenchmarkFindDifferences/nested-10                810572              1423 ns/op             872 B/op         19 allocs/op
BenchmarkFindDifferences/large_slice-10           362618              3322 ns/op              48 B/op          1 allocs/op
BenchmarkFindDifferences/identical-10            1000000              1142 ns/op             552 B/op         15 allocs/op
BenchmarkFindDifferences/empty-10               76027558                15.60 ns/op            0 B/op          0 allocs/op
```

```
goos: darwin
goarch: arm64
pkg: regress/internal/handlers/filter
cpu: Apple M4
BenchmarkDiff-10          251767              5021 ns/op           49152 B/op          1 allocs/op
```

```
goos: darwin
goarch: arm64
pkg: regress/internal/handlers/read
cpu: Apple M4
BenchmarkJSONFiles-10               2914            424173 ns/op          246603 B/op       2523 allocs/op
BenchmarkJSON-10                  111799             10513 ns/op            1882 B/op         30 allocs/op
```

```
goos: darwin
goarch: arm64
pkg: regress/internal/utils
cpu: Apple M4
BenchmarkIsMap-10                       1000000000               0.2440 ns/op          0 B/op          0 allocs/op
BenchmarkIsSlice-10                     1000000000               0.2780 ns/op          0 B/op          0 allocs/op
BenchmarkIsSimpleSlice/simple_int-10            427127204                2.748 ns/op           0 B/op          0 allocs/op
BenchmarkIsSimpleSlice/simple_string-10         584608474                2.087 ns/op           0 B/op          0 allocs/op
BenchmarkIsSimpleSlice/mixed-10                 564515494                2.094 ns/op           0 B/op          0 allocs/op
BenchmarkIsSimpleSlice/large_simple-10           2535319               467.1 ns/op             0 B/op          0 allocs/op
BenchmarkIsEqual/int_equal-10                   20785892                57.24 ns/op            4 B/op          2 allocs/op
BenchmarkIsEqual/int_not_equal-10               20026632                56.69 ns/op            4 B/op          2 allocs/op
BenchmarkIsEqual/string_equal-10                404486938                2.936 ns/op           0 B/op          0 allocs/op
BenchmarkIsEqual/string_not_equal-10            347235074                3.428 ns/op           0 B/op          0 allocs/op
BenchmarkIsEqual/slice_equal-10                  8730070               137.8 ns/op             0 B/op          0 allocs/op
BenchmarkIsEqual/slice_not_equal-10              8606488               136.7 ns/op             0 B/op          0 allocs/op
BenchmarkIsEqual/map_equal-10                   33956817                37.68 ns/op            0 B/op          0 allocs/op
BenchmarkIsEqual/map_not_equal-10               37432494                32.27 ns/op            0 B/op          0 allocs/op
BenchmarkIsEqualSimpleSlices/small_equal-10     217087744                5.498 ns/op           0 B/op          0 allocs/op
BenchmarkIsEqualSimpleSlices/small_not_equal-10                 210594373                5.524 ns/op           0 B/op          0 allocs/op
BenchmarkIsEqualSimpleSlices/large_equal-10                       787524              1524 ns/op               0 B/op          0 allocs/op
BenchmarkIsEqualSimpleSlices/large_not_equal-10                  1347766               891.1 ns/op             0 B/op          0 allocs/op
```