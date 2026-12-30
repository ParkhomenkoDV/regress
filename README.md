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
BenchmarkJSONs/workers_1-10         7438            160439 ns/op           90492 B/op       2243 allocs/op
BenchmarkJSONs/workers_4-10        12858             93410 ns/op           96505 B/op       2253 allocs/op
BenchmarkJSONs/workers_8-10        10000            100697 ns/op           97010 B/op       2261 allocs/op
BenchmarkJSONs/workers_16-10       10000            102509 ns/op           98219 B/op       2277 allocs/op
BenchmarkFindDifferences/simple-10               4553472               260.1 ns/op           192 B/op          1 allocs/op
BenchmarkFindDifferences/nested-10                929967              1272 ns/op             864 B/op         17 allocs/op
BenchmarkFindDifferences/large_slice-10           436921              2707 ns/op              48 B/op          1 allocs/op
BenchmarkFindDifferences/identical-10            1220616               986.7 ns/op           544 B/op         13 allocs/op
BenchmarkFindDifferences/empty-10               80922974                14.49 ns/op            0 B/op          0 allocs/op
```

```
goos: darwin
goarch: arm64
pkg: regress/internal/handlers/filter
cpu: Apple M4
BenchmarkDiff-10          220982              5193 ns/op           49152 B/op          1 allocs/op
```

```
goos: darwin
goarch: arm64
pkg: regress/internal/handlers/read
cpu: Apple M4
BenchmarkJSONFiles-10               2836            412990 ns/op          246604 B/op       2523 allocs/op
BenchmarkJSON-10                  135885              8641 ns/op            1882 B/op         30 allocs/op
```

```
goos: darwin
goarch: arm64
pkg: regress/internal/utils
cpu: Apple M4
BenchmarkIsMap-10                       666254576                1.631 ns/op           0 B/op          0 allocs/op
BenchmarkIsSlice-10                     744698865                1.605 ns/op           0 B/op          0 allocs/op
BenchmarkIsSimpleSlice/simple_int-10            439440518                2.762 ns/op           0 B/op          0 allocs/op
BenchmarkIsSimpleSlice/simple_string-10         573854472                2.131 ns/op           0 B/op          0 allocs/op
BenchmarkIsSimpleSlice/mixed-10                 570087169                2.175 ns/op           0 B/op          0 allocs/op
BenchmarkIsSimpleSlice/large_simple-10           2553495               469.7 ns/op             0 B/op          0 allocs/op
BenchmarkIsEqual/int_equal-10                   401937505                2.993 ns/op           0 B/op          0 allocs/op
BenchmarkIsEqual/int_not_equal-10               402336120                2.996 ns/op           0 B/op          0 allocs/op
BenchmarkIsEqual/string_equal-10                406762827                2.954 ns/op           0 B/op          0 allocs/op
BenchmarkIsEqual/string_not_equal-10            351726426                3.460 ns/op           0 B/op          0 allocs/op
BenchmarkIsEqual/slice_equal-10                 92724058                12.37 ns/op            0 B/op          0 allocs/op
BenchmarkIsEqual/slice_not_equal-10             100000000               12.12 ns/op            0 B/op          0 allocs/op
BenchmarkIsEqual/map_equal-10                   33796628                35.82 ns/op            0 B/op          0 allocs/op
BenchmarkIsEqual/map_not_equal-10               37184272                31.56 ns/op            0 B/op          0 allocs/op
BenchmarkIsEqualSimpleSlices/small_equal-10     125312748                9.514 ns/op           0 B/op          0 allocs/op
BenchmarkIsEqualSimpleSlices/small_not_equal-10                 127972317                9.466 ns/op           0 B/op          0 allocs/op
BenchmarkIsEqualSimpleSlices/large_equal-10                       467142              2565 ns/op               0 B/op          0 allocs/op
BenchmarkIsEqualSimpleSlices/large_not_equal-10                   922029              1289 ns/op               0 B/op          0 allocs/op
```