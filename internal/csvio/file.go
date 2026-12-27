package csvio

import (
	"encoding/csv"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"time"
)

func Append(path string, row []string) error {
	file, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return err
	}
	defer file.Close()

	csvWriter := csv.NewWriter(file)
	if err := csvWriter.Write(row); err != nil {
		return err
	}
	csvWriter.Flush()

	if err := csvWriter.Error(); err != nil {
		return err
	}

	return file.Close()
}

// ReadRows reads a CSV file, allowing rows with different field counts.
func ReadRows(path string) ([][]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return [][]string{}, fmt.Errorf("cant open the file: %w", err)
	}
	defer file.Close()

	csvReader := csv.NewReader(file)
	csvReader.FieldsPerRecord = -1
	rows, err := csvReader.ReadAll()
	if err != nil {
		return [][]string{}, fmt.Errorf("cant read CSV rows: %w", err)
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
		CleanupFile(file)
		return nil, err
	}

	if err := file.Close(); err != nil {
		CleanupFile(file)
		return nil, err
	}

	return file, nil
}

// CreateBackup writes rows to a timestamped CSV file without overwriting an existing file.
func CreateBackup(prefix, path string, rows [][]string) (string, error) {
	filename := filepath.Join(path, fmt.Sprintf("%s-%s.csv", prefix, time.Now().Format("2006-01-02-15-04-05.000")))

	file, err := writeCSVFile(rows, func() (*os.File, error) {
		return os.OpenFile(filename, os.O_CREATE|os.O_EXCL|os.O_RDWR, 0o600)
	})
	if err != nil {
		return "", fmt.Errorf("cant create the CSV file: %w", err)
	}

	return file.Name(), nil
}

// CreateTemp writes rows to a temporary CSV file and returns the closed file.
func CreateTemp(prefix, path string, rows [][]string) (*os.File, error) {
	return writeCSVFile(rows, func() (*os.File, error) {
		return os.CreateTemp(path, fmt.Sprintf("%s-*.csv", prefix))
	})
}

// ReplaceWithBackup saves the original rows before replacing the CSV at path.
func ReplaceWithBackup(path, backupPrefix, tempPrefix string, original, replacement [][]string, prepare func() error) error {
	dir := filepath.Dir(path)
	if _, err := CreateBackup(backupPrefix, dir, original); err != nil {
		return fmt.Errorf("create CSV backup: %w", err)
	}

	if prepare != nil {
		if err := prepare(); err != nil {
			return fmt.Errorf("cant prep: %w", err)
		}
	}

	return ReplaceRows(path, tempPrefix, replacement)
}

// ReplaceRows writes rows to a temporary file beside path and renames it over path.
func ReplaceRows(path, tempPrefix string, rows [][]string) error {
	file, err := CreateTemp(tempPrefix, filepath.Dir(path), rows)
	if err != nil {
		return fmt.Errorf("write temporary CSV: %w", err)
	}
	if err := os.Rename(file.Name(), path); err != nil {
		CleanupFile(file)
		return fmt.Errorf("replace CSV file: %w", err)
	}
	return nil
}

// CleanupFile closes and removes a file, logging any removal error.
func CleanupFile(file *os.File) {
	file.Close()

	if removeErr := os.Remove(file.Name()); removeErr != nil {
		slog.Error("cant remove file", "remove error", removeErr, "path", file.Name())
	}
}
