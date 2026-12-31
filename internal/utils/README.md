# utils

Вспомогательный пакет для сравнения.

## Benchmarks
```
goos: darwin
goarch: arm64
pkg: regress/internal/utils
cpu: Apple M4
BenchmarkIsMap-10                       677158706                1.628 ns/op           0 B/op          0 allocs/op
BenchmarkIsSlice-10                     745439424                1.603 ns/op           0 B/op          0 allocs/op
BenchmarkIsEqual/int_equal-10           402963177                2.993 ns/op           0 B/op          0 allocs/op
BenchmarkIsEqual/int_not_equal-10       399723690                2.992 ns/op           0 B/op          0 allocs/op
BenchmarkIsEqual/string_equal-10        413976120                2.929 ns/op           0 B/op          0 allocs/op
BenchmarkIsEqual/string_not_equal-10            352700726                3.418 ns/op           0 B/op          0 allocs/op
BenchmarkIsEqual/slice_equal-10                 100000000               12.42 ns/op            0 B/op          0 allocs/op
BenchmarkIsEqual/slice_not_equal-10             98048227                11.85 ns/op            0 B/op          0 allocs/op
BenchmarkIsEqual/map_equal-10                   33135021                36.18 ns/op            0 B/op          0 allocs/op
BenchmarkIsEqual/map_not_equal-10               38700678                30.99 ns/op            0 B/op          0 allocs/op
BenchmarkIsEqualSimpleSlices/small_equal-10     126709801                9.638 ns/op           0 B/op          0 allocs/op
BenchmarkIsEqualSimpleSlices/small_not_equal-10                 130180575                9.224 ns/op           0 B/op          0 allocs/op
BenchmarkIsEqualSimpleSlices/large_equal-10                       471009              2557 ns/op               0 B/op          0 allocs/op
BenchmarkIsEqualSimpleSlices/large_not_equal-10                   938247              1288 ns/op               0 B/op          0 allocs/op
```