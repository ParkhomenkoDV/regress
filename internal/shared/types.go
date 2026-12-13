package shared

// Difference описывает одно различие
type Difference struct {
	Before any    `doc:"Значение до"`
	After  any    `doc:"Значение после"`
	Field  string `doc:"Поле"`
}

// Comparison содержит сравнение одного файла
type Comparison struct {
	FileName     string       `doc:"Имя файла"`
	Differences  []Difference `doc:"Различия"`
	ExistsBefore bool         `doc:"Флаг существования в BEFORE"`
	ExistsAfter  bool         `doc:"Флаг существования в AFTER"`
}

// Существует в обоих файлах: before и after.
func (c *Comparison) ExistsInBoth() bool {
	return c.ExistsBefore && c.ExistsAfter
}
