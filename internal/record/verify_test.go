package record_test

import (
	"os"
	"testing"

	"bwt/internal/model"
	"bwt/internal/record"
)

func TestRecordHandleClosed(t *testing.T) {
	journal := record.NewJournal(t.TempDir())
	for i := 0; i < 20; i++ {
		if err := journal.Append(record.NewEntry("T1", model.PhaseTreating)); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Remove(journal.Path()); err != nil {
		t.Fatalf("journal file is still held open: %v", err)
	}
}