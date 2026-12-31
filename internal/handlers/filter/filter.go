package filter

import "regress/internal/shared"

// Diff фильтрует сравнения
func Diff(comparisons []shared.Comparison) (filtered []shared.Comparison) {
	filtered = make([]shared.Comparison, 0, len(comparisons))
	for _, comparison := range comparisons {
		if !comparison.ExistsInBoth() {
			filtered = append(filtered, comparison)
			continue
		}

		differences := make([]shared.Difference, 0, len(comparison.Differences))
		for _, diff := range comparison.Differences {
			if diff.Equal() {
				continue
			}
			differences = append(differences, diff)
		}
		if len(differences) == 0 {
			continue
		}

		comparison.Differences = differences
		filtered = append(filtered, comparison)
	}
	return filtered
}
