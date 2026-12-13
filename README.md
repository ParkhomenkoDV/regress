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
BenchmarkJSONs/workers_1-10         7407            161376 ns/op           89962 B/op       2239 allocs/op
BenchmarkJSONs/workers_4-10        12646             93824 ns/op           95580 B/op       2248 allocs/op
BenchmarkJSONs/workers_8-10        10000            101123 ns/op           96292 B/op       2257 allocs/op
BenchmarkJSONs/workers_@-10        10000            103034 ns/op           97647 B/op       2273 allocs/op
BenchmarkFindDifferences/simple-10               2832145               416.9 ns/op           208 B/op          3 allocs/op
BenchmarkFindDifferences/nested-10                792595              1472 ns/op             872 B/op         19 allocs/op
BenchmarkFindDifferences/large_slice-10           356478              3299 ns/op              48 B/op          1 allocs/op
BenchmarkFindDifferences/identical-10            1000000              1178 ns/op             552 B/op         15 allocs/op
BenchmarkFindDifferences/empty-10               73337493                16.04 ns/op            0 B/op          0 allocs/op
```

```
goos: darwin
goarch: arm64
pkg: regress/internal/handlers/filter
cpu: Apple M4
BenchmarkDiff-10          245780              4683 ns/op           49152 B/op          1 allocs/op
```

```
goos: darwin
goarch: arm64
pkg: regress/internal/handlers/read
cpu: Apple M4
BenchmarkJSONFiles-10               2731            419840 ns/op          246603 B/op       2523 allocs/op
BenchmarkJSON-10                  134871              8849 ns/op            1882 B/op         30 allocs/op
```

```
goos: darwin
goarch: arm64
pkg: regress/internal/utils
cpu: Apple M4
BenchmarkIsMap-10                       678440913                1.625 ns/op           0 B/op          0 allocs/op
BenchmarkIsSlice-10                     744625128                1.618 ns/op           0 B/op          0 allocs/op
BenchmarkIsSimpleSlice/simple_int-10            434194767                2.795 ns/op           0 B/op          0 allocs/op
BenchmarkIsSimpleSlice/simple_string-10         588958861                2.017 ns/op           0 B/op          0 allocs/op
BenchmarkIsSimpleSlice/mixed-10                 565060431                1.885 ns/op           0 B/op          0 allocs/op
BenchmarkIsSimpleSlice/large_simple-10           2524308               477.8 ns/op             0 B/op          0 allocs/op
BenchmarkIsEqual/int_equal-10                   21394076                54.75 ns/op            4 B/op          2 allocs/op
BenchmarkIsEqual/int_not_equal-10               21573211                56.09 ns/op            4 B/op          2 allocs/op
BenchmarkIsEqual/string_equal-10                403155531                2.980 ns/op           0 B/op          0 allocs/op
BenchmarkIsEqual/string_not_equal-10            347653099                3.479 ns/op           0 B/op          0 allocs/op
BenchmarkIsEqual/slice_equal-10                  8748204               138.0 ns/op             0 B/op          0 allocs/op
BenchmarkIsEqual/slice_not_equal-10              8616356               139.1 ns/op             0 B/op          0 allocs/op
BenchmarkIsEqual/map_equal-10                   33097182                36.45 ns/op            0 B/op          0 allocs/op
BenchmarkIsEqual/map_not_equal-10               37588293                31.20 ns/op            0 B/op          0 allocs/op
BenchmarkIsEqualSimpleSlices/small_equal-10     216968878                5.621 ns/op           0 B/op          0 allocs/op
BenchmarkIsEqualSimpleSlices/small_not_equal-10                 204927640                5.853 ns/op           0 B/op          0 allocs/op
BenchmarkIsEqualSimpleSlices/large_equal-10                       777178              1541 ns/op               0 B/op          0 allocs/op
BenchmarkIsEqualSimpleSlices/large_not_equal-10                  1341190               892.4 ns/op             0 B/op          0 allocs/op
```