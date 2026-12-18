package csvio

import (
	"reflect"
	"testing"
)

func TestMigrate(t *testing.T) {
	original := [][]string{
		{"first", "10"},
		{"second", "20", "existing"},
		{"third", "30"},
	}
	migrateRow := func(row []string) []string {
		if len(row) == 2 {
			return []string{row[0], row[1], "default"}
		}
		return nil
	}
	got := Migrate(original, migrateRow)

	want := [][]string{
		{"first", "10", "default"},
		{"second", "20", "existing"},
		{"third", "30", "default"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("migrated rows = %v, want %v", got, want)
	}
	if first, third := len(original[0]), len(original[2]); first != 2 || third != 2 {
		t.Errorf("original row lengths changed to %d and %d", first, third)
	}
	if updated := Migrate(got, migrateRow); updated != nil {
		t.Errorf("second migration = %v, want nil", updated)
	}
}
