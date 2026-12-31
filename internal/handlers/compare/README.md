# compare

`JSONs` сравнивает json по каждому полю и выводит список различий.

## Benchmarks
```
goos: darwin
goarch: arm64
pkg: regress/internal/handlers/compare
cpu: Apple M4
BenchmarkJSONs/workers_1-10         7416            159543 ns/op           91501 B/op       2250 allocs/op
BenchmarkJSONs/workers_4-10        12830             94065 ns/op           97140 B/op       2260 allocs/op
BenchmarkJSONs/workers_8-10        10000            101992 ns/op           98077 B/op       2268 allocs/op
BenchmarkJSONs/workers_16-10       10000            103650 ns/op           99802 B/op       2285 allocs/op
BenchmarkFindDifferences/simple-10               4814266               245.2 ns/op           192 B/op          1 allocs/op
BenchmarkFindDifferences/nested-10                842008              1460 ns/op            1791 B/op         22 allocs/op
BenchmarkFindDifferences/large_slice-10           435169              2722 ns/op              96 B/op          3 allocs/op
BenchmarkFindDifferences/identical-10             796548              1438 ns/op            1791 B/op         22 allocs/op
BenchmarkFindDifferences/empty-10               80403356                14.32 ns/op            0 B/op          0 allocs/op
```