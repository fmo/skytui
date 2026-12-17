package history

import (
	"encoding/csv"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"time"
)

// CSV fields
const (
	completedAtIndex = iota
	durationIndex
	projectIDIndex
	recordIDIndex
)

func readCSVRows(path string) ([][]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return [][]string{}, fmt.Errorf("cant open the file: %w", err)
	}
	defer file.Close()

	csvReader := csv.NewReader(file)
	csvReader.FieldsPerRecord = -1
	rows, err := csvReader.ReadAll()
	if err != nil {
		return [][]string{}, fmt.Errorf("cant read the sessions: %w", err)
	}

	if err := file.Close(); err != nil {
		return [][]string{}, fmt.Errorf("cant close file: %v", err)
	}

	return rows, nil
}

func writeCSV(file *os.File, rows [][]string) error {
	writer := csv.NewWriter(file)
	if err := writer.WriteAll(rows); err != nil {
		return fmt.Errorf("cant write: %w", err)
	}

	return nil
}

func writeCSVFile(rows [][]string, openFile func() (*os.File, error)) (*os.File, error) {
	file, err := openFile()
	if err != nil {
		return nil, fmt.Errorf("cant open file: %w", err)
	}

	if err := writeCSV(file, rows); err != nil {
		cleanupFile(file)
		return nil, err
	}

	if err := file.Close(); err != nil {
		cleanupFile(file)
		return nil, err
	}

	return file, nil
}

func createBackup(prefix, path string, rows [][]string) (string, error) {
	filename := filepath.Join(path, fmt.Sprintf("%s-%s.csv", prefix, time.Now().Format("2006-01-02-15-04-05.000")))

	file, err := writeCSVFile(rows, func() (*os.File, error) {
		return os.OpenFile(filename, os.O_CREATE|os.O_EXCL|os.O_RDWR, 0o600)
	})
	if err != nil {
		return "", fmt.Errorf("cant create the CSV file: %w", err)
	}

	return file.Name(), nil
}

func createTemp(prefix, path string, rows [][]string) (*os.File, error) {
	return writeCSVFile(rows, func() (*os.File, error) {
		return os.CreateTemp(path, fmt.Sprintf("%s-*.csv", prefix))
	})
}

func cleanupFile(file *os.File) {
	file.Close()

	if removeErr := os.Remove(file.Name()); removeErr != nil {
		slog.Error("cant remove file", "remove error", removeErr, "path", file.Name())
	}
}
