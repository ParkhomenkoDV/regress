package shared

import "regress/internal/utils"

// Difference описывает одно различие
type Difference struct {
	Before       any    `doc:"Значение до"`
	After        any    `doc:"Значение после"`
	Field        string `doc:"Поле"`
	ExistsBefore bool   `doc:"Существование до"`
	ExistsAfter  bool   `doc:"Существование после"`
}

// Equal сообщает, что значения поля до и после совпадают
func (d *Difference) Equal() bool {
	return utils.IsEqual(d.Before, d.After)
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
