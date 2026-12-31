# filter

`Diff` фильтрует список различий, оставляя те, в которых поля не одинаковы (удалены/добавлены/изменены)

## Benchmarks

```
goos: darwin
goarch: arm64
pkg: regress/internal/handlers/filter
cpu: Apple M4
BenchmarkDiff-10           97860             11112 ns/op           65136 B/op        334 allocs/op
```