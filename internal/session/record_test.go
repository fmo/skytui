package session

import (
	"slices"
	"testing"
)

func TestRecentPreservesSource(t *testing.T) {
	first := Record{ProjectID: "first"}
	second := Record{ProjectID: "second"}
	last := Record{ProjectID: "last"}
	records := []Record{first, second, last}

	recent := Recent(records, 2)
	if !slices.Equal(recent, []Record{last, second}) {
		t.Fatalf("got %v, want the last two records newest first", recent)
	}
	recent[0].ProjectID = "changed"
	if !slices.Equal(records, []Record{first, second, last}) {
		t.Fatal("selecting or editing recent records changed the source")
	}
}

func TestRecentLimits(t *testing.T) {
	records := []Record{{ProjectID: "only"}}
	if got := Recent(records, 4); !slices.Equal(got, records) {
		t.Fatalf("got %v, want the only available record", got)
	}
	for _, limit := range []int{0, -1} {
		if got := Recent(records, limit); len(got) != 0 {
			t.Errorf("got %d records with limit %d, want none", len(got), limit)
		}
	}
}
