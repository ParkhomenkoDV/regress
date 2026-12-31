package export

import (
	"bufio"
	"context"
	"fmt"
	"hash/fnv"
	"html/template"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"time"

	"regress/internal/consts"
	"regress/internal/shared"
	"regress/internal/utils"

	"github.com/ParkhomenkoDV/Go/pkg/progress"
)

const mainTemplate = `
<!DOCTYPE html>
<html lang="ru">
<head>
    <meta charset="UTF-8">
    <title>Regress – main</title>
    <style>
        body { font-family: Arial, sans-serif; margin: 20px; }
        h1, h2 { color: #333; }
        table { border-collapse: collapse; width: 100%; margin-top: 20px; }
        th, td { border: 1px solid #ddd; padding: 8px; text-align: left; }
        th { background-color: #f2f2f2; }
        .missing { color: #cc0000; }
        .badge { background: #f0f0f0; padding: 2px 8px; border-radius: 12px; font-size: 0.9em; }
        .action-change { color: #0066cc; }
        .action-add { color: #008000; }
        .action-del { color: #cc0000; }
		.action-equal { color: #333; }
        .stat-number { color: #0066cc; }
    </style>
</head>
<body>
    <h1>Regress</h1>
    <div class="stat">
        <p>Total: <strong>{{.TotalFiles}}</strong></p>
        <p class="stat-number">Changes: <strong>{{.ChangedFiles}}</strong></p>
        {{if .Missings}}
        <p class="missing">NMiss: <strong>{{len .Missings}}</strong></p>
        {{end}}
    </div>

    <h2>Differences</h2>
    <table>
        <thead>
            <tr><th>Action</th><th>Field</th><th>NDiff</th><th>Details</th></tr>
        </thead>
        <tbody>
        {{range .Fields}}
        <tr>
            <td><span class="action-{{.Action}}">{{.Action}}</span></td>
            <td>{{.Field}}</td>
            <td>{{.Changes}}</td>
            <td><a href="{{.DetailLink}}">more</a></td>
        </tr>
        {{else}}
        <tr><td colspan="4">Equal</td></tr>
        {{end}}
        </tbody>
    </table>

    {{if .Missings}}
    <h2>Missings</h2>
    <ul>
        {{range .Missings}}
        <li class="missing">{{.FileName}} ({{.Side}})</li>
        {{end}}
    </ul>
    {{end}}
</body>
</html>`

const fieldTemplate = `
<!DOCTYPE html>
<html lang="ru">
<head>
    <meta charset="UTF-8">
    <title>Field: {{.Field}}</title>
    <style>
        body { font-family: Arial, sans-serif; margin: 20px; }
        h1 { color: #333; }
        table { border-collapse: collapse; width: 100%; margin-top: 20px; }
        th, td { border: 1px solid #ddd; padding: 8px; text-align: left; }
        th { background-color: #f2f2f2; }
        .action-change { color: #0066cc; }
        .action-add { color: #008000; }
        .action-del { color: #cc0000; }
		.action-equal { color: #333; }
        .back { margin-bottom: 20px; }
    </style>
</head>
<body>
    <div class="back"><a href="../regress.html">← Back to regress</a></div>
    <h1>Field: {{.Field}}</h1>
    <table>
        <thead>
            <tr><th>File</th><th>Before</th><th>After</th><th>Action</th></tr>
        </thead>
        <tbody>
        {{range .Records}}
        <tr>
			{{if eq (printf "%s" .Action) "equal"}}
			<td>Все файлы</td>
			<td>{{.Before}}</td>
			<td>{{.Before}}</td>
			{{else}}
            <td>{{.FileName}}</td>
            <td>{{.Before}}</td>
            <td>{{.After}}</td>
			{{end}}
            <td><span class="action-{{.Action}}">{{.Action}}</span></td>
        </tr>
        {{end}}
        </tbody>
    </table>
</body>
</html>`

var mainTpl, fieldTpl *template.Template

func init() {
	var err error

	// Шаблоны парсим один раз - они общие для всех страниц.
	mainTpl, err = template.New("main").Parse(mainTemplate)
	if err != nil {
		panic(err)
	}
	fieldTpl, err = template.New("field").Parse(fieldTemplate)
	if err != nil {
		panic(err)
	}
}

// Missing описывает отсутствующий файл
type Missing struct {
	FileName string
	Side     string // "before" или "after"
}

// FieldSummary используется для строки таблицы на главной странице
type FieldSummary struct {
	Field      string
	Action     consts.Action
	DetailLink string
	Changes    uint64
}

// FieldFileInfo описывает изменение одного поля в одном файле
type FieldFileInfo struct {
	Before   any
	After    any
	FileName string
	Action   consts.Action
}

// FieldDetail используется для страницы конкретного поля
type FieldDetail struct {
	Field   string
	Records []FieldFileInfo
}

// Report — данные для главной страницы
type Report struct {
	Missings     []Missing
	Fields       []FieldSummary
	TotalFiles   uint
	ChangedFiles uint
}

// task - задача для параллельного выполнения.
type task struct {
	field   string
	records []FieldFileInfo
}

// HTML создаёт папку с HTML-отчётами о регрессе
func HTML(comparisons []shared.Comparison, folderName string) error {
	// Создаём папку для регресса
	if err := os.MkdirAll(folderName, 0755); err != nil {
		return fmt.Errorf("создание папки: %w", err)
	}
	// Создаём подпапку для детальных страниц
	detailsDir := filepath.Join(folderName, "details")
	if err := os.MkdirAll(detailsDir, 0755); err != nil {
		return fmt.Errorf("создание папки details: %w", err)
	}

	// Собираем данные по полям
	fieldMap := make(map[string][]FieldFileInfo, len(comparisons)) // field: список записей
	seenEqual := make(map[string]bool)
	missing := make([]Missing, 0, len(comparisons))

	for _, comparison := range comparisons {
		if !comparison.ExistsInBoth() {
			// Файл отсутствует в одной из сторон – добавляем в missing (без информации о полях)
			side := "unknown"
			if comparison.ExistsBefore && !comparison.ExistsAfter {
				side = consts.Before
			} else if !comparison.ExistsBefore && comparison.ExistsAfter {
				side = consts.After
			}
			missing = append(missing, Missing{FileName: comparison.FileName, Side: side})
			continue
		}
		for _, diff := range comparison.Differences {
			action := getAction(diff)
			if action == consts.Equal {
				if seenEqual[diff.Field] {
					continue
				}
				seenEqual[diff.Field] = true
			}
			fieldMap[diff.Field] = append(fieldMap[diff.Field], FieldFileInfo{
				FileName: comparison.FileName,
				Action:   action,
				Before:   diff.Before,
				After:    diff.After,
			})
		}
	}

	bar := progress.New(time.Second, "🧾 HTML:", 50, uint64(len(fieldMap)), true, true, false)
	cancelBar := bar.Start(context.Background())

	workers := min(runtime.NumCPU(), len(fieldMap))

	tasks := make(chan task, len(fieldMap)) // канал задач
	go func() {                             // Заполняем очередь задач
		defer close(tasks) // Закрываем смену

		for field, records := range fieldMap {
			// Итерация по map дает случайный порядок ключей
			// без сортировки строки детальной страницы менялись бы местами между прогонами
			slices.SortFunc(records, func(a, b FieldFileInfo) int {
				return strings.Compare(a.FileName, b.FileName)
			})
			tasks <- task{field: field, records: records}
		}
	}()

	var (
		results = make(chan FieldSummary, len(fieldMap))
		wg      sync.WaitGroup
		errCh   = make(chan error, 1)
	)

	for range workers {
		wg.Go(func() {
			for task := range tasks {
				// Итерация по map дает случайный порядок ключей
				// без сортировки строки детальной страницы менялись бы местами между прогонами
				slices.SortFunc(task.records, func(a, b FieldFileInfo) int {
					return strings.Compare(a.FileName, b.FileName)
				})
				page := getPage(task.field)
				detailPath := filepath.Join(detailsDir, page)
				if err := writeFieldPage(fieldTpl, detailPath, task.field, task.records); err != nil {
					select {
					case errCh <- fmt.Errorf("ошибка создания страницы для поля %s: %w", task.field, err):
					default:
					}
					bar.Add(1)
					continue
				}
				// Добавляем запись для главной страницы, ссылка указывает на подпапку details
				results <- FieldSummary{
					Field:      task.field,
					Action:     aggregateAction(task.records),
					Changes:    countNotEqual(task.records),
					DetailLink: "details/" + page, // относительный путь от regress.html
				}
				bar.Add(1)
			}
		})
	}

	wg.Wait()
	cancelBar()
	close(results)

	select {
	case err := <-errCh:
		return err
	default:
	}

	summaries := make([]FieldSummary, 0, len(fieldMap))
	for summary := range results {
		summaries = append(summaries, summary)
	}

	// Сортируем поля по имени
	slices.SortFunc(summaries, func(a, b FieldSummary) int {
		return strings.Compare(a.Field, b.Field)
	})

	// Считаем общую статистику
	var changedFiles uint
	for _, comparison := range comparisons {
		if comparison.ExistsInBoth() && len(comparison.Differences) > 0 {
			changedFiles++
		}
	}

	// Генерируем главную страницу
	data := Report{
		TotalFiles:   uint(len(comparisons)),
		ChangedFiles: changedFiles,
		Missings:     missing,
		Fields:       summaries,
	}
	mainPath := filepath.Join(folderName, "regress.html")
	if err := writeMainPage(mainTpl, mainPath, data); err != nil {
		return fmt.Errorf("ошибка создания главной страницы: %w", err)
	}

	return nil
}

// getAction определяет тип изменения по значениям до и после
func getAction(d shared.Difference) consts.Action {
	switch {
	case d.ExistsBefore && !d.ExistsAfter:
		return consts.Del
	case !d.ExistsBefore && d.ExistsAfter:
		return consts.Add
	case utils.IsEqual(d.Before, d.After):
		return consts.Equal
	default:
		return consts.Change
	}
}

// countNotEqual считает файлы, где поля не совпадают.
func countNotEqual(records []FieldFileInfo) (count uint64) {
	for _, r := range records {
		if r.Action != consts.Equal {
			count++
		}
	}
	return count
}

// getPage возвращает имя файла деталей для поля.
// Разные поля могут стать одинаковыми после санитарии. В данных случаях добаляем хэш.
func getPage(field string) string {
	clean := sanitizeFileName(field)
	if clean == field {
		return clean + consts.HTMLExtension
	}
	h := fnv.New32a()
	_, _ = h.Write([]byte(field))
	return fmt.Sprintf("%s_%08x.html", clean, h.Sum32())
}

// aggregateAction определяет общее действие для поля.
func aggregateAction(records []FieldFileInfo) consts.Action {
	hasDel, hasAdd, hasChange := false, false, false
	for _, r := range records {
		switch r.Action {
		case consts.Del:
			hasDel = true
		case consts.Add:
			hasAdd = true
		case consts.Change:
			hasChange = true
		}
	}
	switch {
	case hasDel:
		return consts.Del
	case hasAdd:
		return consts.Add
	case hasChange:
		return consts.Change
	default:
		return consts.Equal
	}
}

// sanitizeFileName заменяет небезопасные символы на '_'
func sanitizeFileName(name string) string {
	// Заменяем все символы, кроме букв, цифр, точки, дефиса и подчеркивания
	return strings.Map(func(r rune) rune {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') ||
			(r >= '0' && r <= '9') || r == '.' || r == '-' || r == '_' {
			return r
		}
		return '_'
	}, name)
}

// writeMainPage записывает главную страницу
func writeMainPage(t *template.Template, path string, data Report) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()

	w := bufio.NewWriter(file)
	if err := t.Execute(w, data); err != nil {
		return err
	}
	return w.Flush()
}

// writeFieldPage записывает страницу для одного поля
func writeFieldPage(t *template.Template, path, field string, records []FieldFileInfo) error {
	data := FieldDetail{Field: field, Records: records}
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()

	w := bufio.NewWriter(file)
	if err := t.Execute(w, data); err != nil {
		return err
	}
	return w.Flush()
}
