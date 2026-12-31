# utils

Вспомогательный пакет для сравнения.

## Benchmarks
```
goos: darwin
goarch: arm64
pkg: regress/internal/utils
cpu: Apple M4
BenchmarkIsMap-10                       680843658                1.625 ns/op           0 B/op          0 allocs/op
BenchmarkIsSlice-10                     745208347                1.604 ns/op           0 B/op          0 allocs/op
BenchmarkIsSimpleSlice/simple_int-10            443367225                2.726 ns/op           0 B/op          0 allocs/op
BenchmarkIsSimpleSlice/simple_string-10         571503070                2.102 ns/op           0 B/op          0 allocs/op
BenchmarkIsSimpleSlice/mixed-10                 518124741                2.123 ns/op           0 B/op          0 allocs/op
BenchmarkIsSimpleSlice/large_simple-10           2590896               466.1 ns/op             0 B/op          0 allocs/op
BenchmarkIsEqual/int_equal-10                   396869634                2.997 ns/op           0 B/op          0 allocs/op
BenchmarkIsEqual/int_not_equal-10               401195170                2.996 ns/op           0 B/op          0 allocs/op
BenchmarkIsEqual/string_equal-10                410682009                2.940 ns/op           0 B/op          0 allocs/op
BenchmarkIsEqual/string_not_equal-10            349487799                3.421 ns/op           0 B/op          0 allocs/op
BenchmarkIsEqual/slice_equal-10                 95060798                12.45 ns/op            0 B/op          0 allocs/op
BenchmarkIsEqual/slice_not_equal-10             99303501                12.26 ns/op            0 B/op          0 allocs/op
BenchmarkIsEqual/map_equal-10                   30945081                36.59 ns/op            0 B/op          0 allocs/op
BenchmarkIsEqual/map_not_equal-10               37675474                32.36 ns/op            0 B/op          0 allocs/op
BenchmarkIsEqualSimpleSlices/small_equal-10     126707509                9.890 ns/op           0 B/op          0 allocs/op
BenchmarkIsEqualSimpleSlices/small_not_equal-10                 130056915                9.218 ns/op           0 B/op          0 allocs/op
BenchmarkIsEqualSimpleSlices/large_equal-10                       473215              2564 ns/op               0 B/op          0 allocs/op
BenchmarkIsEqualSimpleSlices/large_not_equal-10                   927544              1290 ns/op               0 B/op          0 allocs/op
```