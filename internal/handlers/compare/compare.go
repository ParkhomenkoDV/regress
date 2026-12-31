package compare

import (
	"context"
	"fmt"
	"regress/internal/handlers/read"
	"regress/internal/shared"
	"regress/internal/storage"
	"regress/internal/utils"
	"sync"
	"time"

	"github.com/ParkhomenkoDV/Go/pkg/progress"
)

type task struct {
	fileName       string `doc:"Имя файла"`
	filePathBefore string `doc:"Путь до файла ДО"`
	filePathAfter  string `doc:"Путь до файла ПОСЛЕ"`
}

type result struct {
	err               error `doc:"Ошибка"`
	shared.Comparison `doc:"Сравнение"`
	duration          time.Duration `doc:"Время обработки"`
}

func JSONs(ctx context.Context, filesBefore, filesAfter map[string]string, workers int) []shared.Comparison {
	startTime := time.Now()

	allFiles := make(map[string]task, len(filesBefore)+len(filesAfter))
	for name, dir := range filesBefore {
		allFiles[name] = task{fileName: name, filePathBefore: dir, filePathAfter: ""}
	}
	for name, dir := range filesAfter {
		if t, ok := allFiles[name]; ok {
			t.filePathAfter = dir
			allFiles[name] = t
		} else {
			allFiles[name] = task{fileName: name, filePathBefore: "", filePathAfter: dir}
		}
	}

	bar := progress.New(time.Second, "🕵️‍♂️ Comparing:", 30, uint64(len(allFiles)), true, true, false)
	cancelBar := bar.Start(context.Background())

	tasks := make(chan task, len(allFiles)) // канал задач
	go func() {                             // Заполняем очередь задач
		defer close(tasks) // Закрываем смену

		for _, t := range allFiles {
			tasks <- t
		}
	}()

	var wg sync.WaitGroup                       // Счётчик рабочих
	results := make(chan result, len(allFiles)) // канал результатов

	// Запускаем рабочих
	for range workers {
		wg.Go(func() {
			work(
				ctx, bar,
				tasks, results)
		})
	}

	// Ждём окончания смены
	go func() {
		wg.Wait()
		close(results)
	}()

	// Собираем результаты
	result := make([]shared.Comparison, 0, len(allFiles))
	successCount, errorCount := 0, 0
	for r := range results {
		result = append(result, r.Comparison)
		if r.err != nil {
			errorCount++
		} else {
			successCount++
		}
	}

	cancelBar()

	totalDuration := time.Since(startTime)

	fmt.Println()
	fmt.Printf("📊 ИТОГО: ✅ %d ❌ %d\n", successCount, errorCount)
	fmt.Printf("⏰ Общее время: %v\n", totalDuration.Round(time.Millisecond))
	fmt.Printf("⚡️ Скорость: %.2f файлов/сек\n", float64(len(allFiles))/totalDuration.Seconds())
	fmt.Println()

	return result
}

func work(
	ctx context.Context,
	bar *progress.Bar,
	tasks <-chan task, results chan<- result,
) {

	for t := range tasks {
		select {
		case <-ctx.Done():
			results <- result{
				Comparison: shared.Comparison{
					FileName: t.fileName,
				},
				err: ctx.Err(),
			}
			bar.AddError(1)
			bar.Add(1)
			continue
		default:
		}

		startTime := time.Now()

		// Читаем файлы
		jsonBefore, err := read.JSON(t.filePathBefore)
		if err != nil {
			results <- result{
				Comparison: shared.Comparison{
					FileName: t.fileName,
				},
				duration: time.Since(startTime),
				err:      err,
			}
			bar.AddError(1)
			bar.Add(1)
			continue
		}
		jsonAfter, err := read.JSON(t.filePathAfter)
		if err != nil {
			results <- result{
				Comparison: shared.Comparison{
					FileName: t.fileName,
				},
				duration: time.Since(startTime),
				err:      err,
			}
			bar.AddError(1)
			bar.Add(1)
			continue
		}

		difference := findDifferences(jsonBefore, jsonAfter, "")

		results <- result{
			Comparison: shared.Comparison{
				FileName:     t.fileName,
				ExistsBefore: t.filePathBefore != "",
				ExistsAfter:  t.filePathAfter != "",
				Differences:  difference,
			},
			duration: time.Since(startTime),
			err:      nil,
		}

		bar.Add(1)
	}
}

func findDifferences(before, after storage.DB, prefix string) []shared.Difference {
	diffs := make([]shared.Difference, 0, max(len(before), len(after)))

	// Все уникальные ключи
	allKeys := make(map[string]struct{})
	for k := range before {
		allKeys[k] = struct{}{}
	}
	for k := range after {
		allKeys[k] = struct{}{}
	}

	for key := range allKeys {
		fullKey := key
		if prefix != "" {
			fullKey = prefix + "." + key
		}

		beforeVal, existsBefore := before[key]
		afterVal, existsAfter := after[key]

		switch {
		case existsBefore && !existsAfter:
			diffs = append(diffs, shared.Difference{
				Field:        fullKey,
				Before:       beforeVal,
				After:        nil,
				ExistsBefore: true,
			})

		case !existsBefore && existsAfter:
			diffs = append(diffs, shared.Difference{
				Field:       fullKey,
				Before:      nil,
				After:       afterVal,
				ExistsAfter: true,
			})

		default:
			if utils.IsMap(beforeVal) && utils.IsMap(afterVal) {
				// Если оба значения - словари, сравниваем рекурсивно
				beforeMap, _ := beforeVal.(map[string]any)
				afterMap, _ := afterVal.(map[string]any)
				nestedDiffs := findDifferences(beforeMap, afterMap, fullKey)
				diffs = append(diffs, nestedDiffs...)
			} else if utils.IsSlice(beforeVal) && utils.IsSlice(afterVal) {
				// Если оба значения - срезы/массивы
				beforeSlice, _ := beforeVal.([]any)
				afterSlice, _ := afterVal.([]any)

				// Проверяем, содержит ли срез только простые типы
				_, simple := utils.IsEqualSimpleSlices(beforeSlice, afterSlice)

				if simple {
					// Простой срез целиком попадает в отчет и совпавшим и с различиями
					diffs = append(diffs, shared.Difference{
						Field:        fullKey,
						Before:       beforeSlice,
						After:        afterSlice,
						ExistsBefore: existsBefore,
						ExistsAfter:  existsAfter,
					})
				} else {
					// Если срезы содержат сложные типы, сравниваем поэлементно
					// Сравниваем по максимальной длине
					maxLen := max(len(afterSlice), len(beforeSlice))

					for i := range maxLen {
						elementKey := fmt.Sprintf("%s[%d]", fullKey, i)

						var beforeElem, afterElem any
						var beforeElemExists, afterElemExists bool

						if i < len(beforeSlice) {
							beforeElem = beforeSlice[i]
							beforeElemExists = true
						}

						if i < len(afterSlice) {
							afterElem = afterSlice[i]
							afterElemExists = true
						}

						if beforeElemExists && !afterElemExists {
							diffs = append(diffs, shared.Difference{
								Field:        elementKey,
								Before:       beforeElem,
								After:        nil,
								ExistsBefore: true,
							})
						} else if !beforeElemExists && afterElemExists {
							diffs = append(diffs, shared.Difference{
								Field:       elementKey,
								Before:      nil,
								After:       afterElem,
								ExistsAfter: true,
							})
						} else {
							// Рекурсивно сравниваем элементы если они сложные
							if utils.IsMap(beforeElem) && utils.IsMap(afterElem) {
								beforeMap, _ := beforeElem.(map[string]any)
								afterMap, _ := afterElem.(map[string]any)
								nestedDiffs := findDifferences(beforeMap, afterMap, elementKey)
								diffs = append(diffs, nestedDiffs...)
							} else if utils.IsSlice(beforeElem) && utils.IsSlice(afterElem) {
								// Для вложенных срезов тоже рекурсивно сравниваем
								beforeMap := map[string]any{"": beforeElem}
								afterMap := map[string]any{"": afterElem}
								nestedDiffs := findDifferences(beforeMap, afterMap, elementKey)
								diffs = append(diffs, nestedDiffs...)
							} else {
								diffs = append(diffs, shared.Difference{
									Field:        elementKey,
									Before:       beforeElem,
									After:        afterElem,
									ExistsBefore: existsBefore,
									ExistsAfter:  existsAfter,
								})
							}
						}
					}
				}
			} else {
				// Все остальные попадают в отчет и с совпадением и без
				diffs = append(diffs, shared.Difference{
					Field:        fullKey,
					Before:       beforeVal,
					After:        afterVal,
					ExistsBefore: existsBefore,
					ExistsAfter:  existsAfter,
				})
			}
		}
	}

	return diffs
}
