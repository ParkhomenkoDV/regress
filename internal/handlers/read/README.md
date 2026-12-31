# read

Пакет для чтения файлов с диска компьютера.

## Benchmarks

```
goos: darwin
goarch: arm64
pkg: regress/internal/handlers/read
cpu: Apple M4
BenchmarkJSONFiles-10               2893            404471 ns/op          246604 B/op       2523 allocs/op
BenchmarkJSON-10                  133666              8595 ns/op            1882 B/op         30 allocs/op
```