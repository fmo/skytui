package csvio

import (
	"os"
	"path/filepath"
	"testing"
)

func TestReplaceRowsReplacesExistingCSV(t *testing.T) {
	path := filepath.Join(t.TempDir(), "records.csv")
	if err := os.WriteFile(path, []byte("1,old\n2,old\n"), 0o600); err != nil {
		t.Fatalf("write original CSV: %v", err)
	}

	if err := ReplaceRows(path, "records-tmp", [][]string{{"3", "new"}}); err != nil {
		t.Fatalf("replace CSV rows: %v", err)
	}

	contents, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read replaced CSV: %v", err)
	}
	if got, want := string(contents), "3,new\n"; got != want {
		t.Errorf("CSV contents = %q, want %q", got, want)
	}
}
