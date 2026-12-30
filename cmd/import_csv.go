package cmd

import (
	"database/sql"
	"encoding/csv"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
	"uuid"

	"github.com/fmo/skytui/v2/internal/project"
	"github.com/fmo/skytui/v2/internal/storage"
	"github.com/spf13/cobra"
)

func newImportCSVCommand(databasePath string) *cobra.Command {
	return &cobra.Command{
		Use:   "import-csv",
		Short: "Import SkyTUI v2 CSV data into an empty SQLite database",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			projects, sessions, err := importCSV(databasePath)
			if err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Imported %d projects and %d sessions.\n", projects, sessions)
			return nil
		},
	}
}

func importCSV(databasePath string) (int, int, error) {
	dir := filepath.Dir(databasePath)
	projects, err := readImportCSV(filepath.Join(dir, "projects.csv"), 3)
	if err != nil {
		return 0, 0, err
	}
	sessions, err := readImportCSV(filepath.Join(dir, "sessions.csv"), 4)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return 0, 0, err
	}

	db, err := storage.Open(databasePath)
	if err != nil {
		return 0, 0, err
	}
	defer db.Close()

	tx, err := db.Begin()
	if err != nil {
		return 0, 0, fmt.Errorf("begin CSV import: %w", err)
	}
	defer tx.Rollback()

	var hasData bool
	if err := tx.QueryRow("SELECT EXISTS (SELECT 1 FROM projects) OR EXISTS (SELECT 1 FROM sessions)").Scan(&hasData); err != nil {
		return 0, 0, fmt.Errorf("check database before import: %w", err)
	}
	if hasData {
		return 0, 0, errors.New("CSV import requires an empty SQLite database")
	}

	if err := importProjects(tx, projects); err != nil {
		return 0, 0, err
	}
	if err := importSessions(tx, sessions); err != nil {
		return 0, 0, err
	}
	if err := tx.Commit(); err != nil {
		return 0, 0, fmt.Errorf("commit CSV import: %w", err)
	}
	return len(projects), len(sessions), nil
}

func readImportCSV(path string, fields int) ([][]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	reader := csv.NewReader(file)
	reader.FieldsPerRecord = fields
	rows, err := reader.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", filepath.Base(path), err)
	}
	return rows, nil
}

func importProjects(tx *sql.Tx, rows [][]string) error {
	names := make([]string, 0, len(rows))
	for index, row := range rows {
		id, err := project.ParseID(row[0])
		if err != nil {
			return fmt.Errorf("projects.csv record %d: %w", index+1, err)
		}
		name := strings.TrimSpace(row[1])
		if name == "" {
			return fmt.Errorf("projects.csv record %d: %w", index+1, project.ErrNameRequired)
		}
		if slices.ContainsFunc(names, func(saved string) bool { return strings.EqualFold(saved, name) }) {
			return fmt.Errorf("projects.csv record %d: %w", index+1, project.ErrNameExists)
		}
		active, err := strconv.ParseBool(strings.TrimSpace(row[2]))
		if err != nil {
			return fmt.Errorf("projects.csv record %d active flag: %w", index+1, err)
		}

		if _, err := tx.Exec("INSERT INTO projects (id, name, active) VALUES (?, ?, ?)", id, name, active); err != nil {
			return fmt.Errorf("insert projects.csv record %d: %w", index+1, err)
		}
		names = append(names, name)
	}
	return nil
}

func importSessions(tx *sql.Tx, rows [][]string) error {
	for index, row := range rows {
		completedAt, err := time.Parse(time.RFC3339Nano, row[0])
		if err != nil {
			return fmt.Errorf("sessions.csv record %d completion time: %w", index+1, err)
		}
		duration, err := time.ParseDuration(row[1])
		if err != nil {
			return fmt.Errorf("sessions.csv record %d duration: %w", index+1, err)
		}
		projectID, err := project.ParseID(row[2])
		if err != nil {
			return fmt.Errorf("sessions.csv record %d: %w", index+1, err)
		}
		recordID, err := uuid.Parse(row[3])
		if err != nil {
			return fmt.Errorf("sessions.csv record %d ID: %w", index+1, err)
		}

		if _, err := tx.Exec(`
			INSERT INTO sessions (id, completed_at, duration_ns, project_id)
			VALUES (?, ?, ?, ?)
		`, recordID.String(), completedAt.Format(time.RFC3339Nano), duration.Nanoseconds(), projectID); err != nil {
			return fmt.Errorf("insert sessions.csv record %d: %w", index+1, err)
		}
	}
	return nil
}
