package csvio

import "fmt"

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
