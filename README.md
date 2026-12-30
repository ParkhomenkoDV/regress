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
BenchmarkJSONs/workers_1-10         7437            160281 ns/op           90433 B/op       2243 allocs/op
BenchmarkJSONs/workers_4-10        12530             95816 ns/op           96039 B/op       2252 allocs/op
BenchmarkJSONs/workers_8-10        10000            101043 ns/op           96758 B/op       2261 allocs/op
BenchmarkJSONs/workers_@-10        10000            101935 ns/op           98197 B/op       2277 allocs/op
BenchmarkFindDifferences/simple-10               4595670               257.7 ns/op           192 B/op          1 allocs/op
BenchmarkFindDifferences/nested-10                922402              1230 ns/op             864 B/op         17 allocs/op
BenchmarkFindDifferences/large_slice-10           357756              3360 ns/op              48 B/op          1 allocs/op
BenchmarkFindDifferences/identical-10            1237515               979.5 ns/op           544 B/op         13 allocs/op
BenchmarkFindDifferences/empty-10               75773121                15.87 ns/op            0 B/op          0 allocs/op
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
BenchmarkIsMap-10                       671186923                1.630 ns/op           0 B/op          0 allocs/op
BenchmarkIsSlice-10                     745092091                1.605 ns/op           0 B/op          0 allocs/op
BenchmarkIsSimpleSlice/simple_int-10            442388702                2.744 ns/op           0 B/op          0 allocs/op
BenchmarkIsSimpleSlice/simple_string-10         580218186                2.067 ns/op           0 B/op          0 allocs/op
BenchmarkIsSimpleSlice/mixed-10                 644233330                1.881 ns/op           0 B/op          0 allocs/op
BenchmarkIsSimpleSlice/large_simple-10           2521489               467.0 ns/op             0 B/op          0 allocs/op
BenchmarkIsEqual/int_equal-10                   401270968                2.992 ns/op           0 B/op          0 allocs/op
BenchmarkIsEqual/int_not_equal-10               401805781                2.994 ns/op           0 B/op          0 allocs/op
BenchmarkIsEqual/string_equal-10                409437650                2.944 ns/op           0 B/op          0 allocs/op
BenchmarkIsEqual/string_not_equal-10            354121363                3.444 ns/op           0 B/op          0 allocs/op
BenchmarkIsEqual/slice_equal-10                 92685262                12.73 ns/op            0 B/op          0 allocs/op
BenchmarkIsEqual/slice_not_equal-10             100000000               11.88 ns/op            0 B/op          0 allocs/op
BenchmarkIsEqual/map_equal-10                   32100938                35.59 ns/op            0 B/op          0 allocs/op
BenchmarkIsEqual/map_not_equal-10               37470092                31.48 ns/op            0 B/op          0 allocs/op
BenchmarkIsEqualSimpleSlices/small_equal-10     218940463                5.492 ns/op           0 B/op          0 allocs/op
BenchmarkIsEqualSimpleSlices/small_not_equal-10                 214118052                5.999 ns/op           0 B/op          0 allocs/op
BenchmarkIsEqualSimpleSlices/large_equal-10                       791358              1505 ns/op               0 B/op          0 allocs/op
BenchmarkIsEqualSimpleSlices/large_not_equal-10                  1357394               885.2 ns/op             0 B/op          0 allocs/op
```