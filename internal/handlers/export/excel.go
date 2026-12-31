package export

import (
	"context"
	"fmt"
	"regress/internal/consts"
	"regress/internal/shared"
	"slices"
	"time"

	"github.com/ParkhomenkoDV/Go/pkg/progress"
	excel "github.com/xuri/excelize/v2"
)

const sheet1 = "Sheet1"

func Excel(comparisons []shared.Comparison, fileName string) error {
	f := excel.NewFile() // Создаем новый Excel файл

	// Получаем все уникальные названия полей для создания заголовков
	fieldSet := make(map[string]bool)
	for _, comp := range comparisons {
		for _, diff := range comp.Differences {
			fieldSet[diff.Field] = true
		}
	}

	// Преобразуем в упорядоченный список полей
	fields := make([]string, 0, len(fieldSet))
	for field := range fieldSet {
		fields = append(fields, field)
	}
	slices.Sort(fields)

	if maxColumns := 2 + 2*len(fields); maxColumns > excel.MaxColumns {
		return fmt.Errorf("полей %d, требуется %d колонок, Excel может вместить только %d", len(fields), maxColumns, excel.MaxColumns)
	}

	// Создаем заголовки
	headers := make([]string, 0, 2+2*len(fields))
	headers = append(headers, "FileName", "ExistsInBoth")
	for _, field := range fields {
		headers = append(headers, field+"_"+consts.Before, field+"_"+consts.After)
	}

	// Записываем заголовки в первую строку
	if err := f.SetSheetRow(sheet1, "A1", &headers); err != nil {
		return err
	}

	bar := progress.New(time.Second, "♻️ Excel:", 30, uint64(len(comparisons)), true, true, false)
	cancelBar := bar.Start(context.Background())

	// Записываем данные
	for row, comparison := range comparisons {
		// Преобразуем различия в карту для быстрого доступа
		diffMap := make(map[string]shared.Difference)
		for _, diff := range comparison.Differences {
			diffMap[diff.Field] = diff
		}

		// Собираем строку целиком: FileName, ExistsInBoth, затем пары Before/After по каждому полю
		rowData := make([]any, 0, len(headers))
		rowData = append(rowData, comparison.FileName, comparison.ExistsInBoth())
		for _, field := range fields {
			if diff, exists := diffMap[field]; exists {
				rowData = append(rowData, diff.Before, diff.After)
			} else {
				// если поля нет в различиях, то оставляем пустые ячейки
				rowData = append(rowData, nil, nil)
			}
		}

		startCell, err := excel.CoordinatesToCellName(1, row+2)
		if err != nil {
			cancelBar()
			return err
		}
		if err := f.SetSheetRow(sheet1, startCell, &rowData); err != nil {
			cancelBar()
			return err
		}
		bar.Add(1)
	}
	cancelBar()

	// Настраиваем ширину колонок для лучшего отображения
	if len(headers) > 0 {
		first, err := excel.ColumnNumberToName(1)
		if err != nil {
			return err
		}
		last, err := excel.ColumnNumberToName(len(headers))
		if err != nil {
			return err
		}
		if err := f.SetColWidth(sheet1, first, last, 20); err != nil {
			return err
		}
	}

	// Записываем форматирование для заголовков
	style, _ := f.NewStyle(&excel.Style{
		Font: &excel.Font{
			Bold: true,
		},
		Fill: excel.Fill{
			Type:    "pattern",
			Color:   []string{"#E0E0E0"},
			Pattern: 1,
		},
	})

	// Применяем стиль к заголовкам
	for i := 1; i <= len(headers); i++ {
		cell, err := excel.CoordinatesToCellName(i, 1)
		if err != nil {
			return err
		}
		if err := f.SetCellStyle(sheet1, cell, cell, style); err != nil {
			return err
		}
	}

	// Сохраняем файл
	if err := f.SaveAs(fileName); err != nil {
		return err
	}

	return nil
}
