package csvio

import (
	"fmt"
	"slices"
)

// RemoveRowsByValue returns the rows whose field at the zero-based column differs from value.
// It preserves their order and returns an error if any row lacks the requested column.
func RemoveRowsByValue(rows [][]string, column int, value string) ([][]string, error) {
	if column < 0 {
		return nil, fmt.Errorf("invalid CSV column index %d", column)
	}

	remaining := make([][]string, 0, len(rows))
	for index, row := range rows {
		if column >= len(row) {
			return nil, fmt.Errorf("CSV row %d: column %d is missing", index+1, column+1)
		}
		if row[column] != value {
			remaining = append(remaining, row)
		}
	}
	return remaining, nil
}

// ReplaceColumnValues replaces matching values at the zero-based column in a copy of rows.
// It returns nil if no values match, or an error if any row lacks the requested column.
func ReplaceColumnValues(rows [][]string, column int, replacement string, matches func(string) bool) ([][]string, error) {
	if column < 0 {
		return nil, fmt.Errorf("invalid CSV column index %d", column)
	}

	var updated [][]string
	for index, row := range rows {
		if column >= len(row) {
			return nil, fmt.Errorf("CSV row %d: column %d is missing", index+1, column+1)
		}
		if !matches(row[column]) {
			continue
		}
		if updated == nil {
			updated = slices.Clone(rows)
		}
		updated[index] = slices.Clone(row)
		updated[index][column] = replacement
	}
	return updated, nil
}
