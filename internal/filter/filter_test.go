package filter

import (
	"testing"

	"bwt/internal/model"
)

// TestCompleteBackwashNotifiesListeners ensures that completing a backwash
// fires the registered listeners. The flow meter relies on this notification to
// invalidate its cached (stale) "clogged" state; without it the flow side keeps
// treating a restored filter as clogged and wrongly throttles down.
func TestCompleteBackwashNotifiesListeners(t *testing.T) {
	unit := NewUnit(2.5)

	// Drive the unit into the clogged then backwashing state by hand so we can
	// exercise CompleteBackwash directly.
	unit.state = model.FilterClogged
	if err := unit.BeginBackwash(); err != nil {
		t.Fatalf("BeginBackwash: %v", err)
	}

	notified := false
	unit.AddBackwashListener(func() error {
		notified = true
		return nil
	})

	if err := unit.CompleteBackwash(); err != nil {
		t.Fatalf("CompleteBackwash: %v", err)
	}
	if !notified {
		t.Fatal("backwash listener was not notified on completion")
	}
	if got := unit.State(); got != model.FilterOnline {
		t.Fatalf("state = %s, want online", got)
	}
}

// TestBackwashFiresListeners covers the full Begin+Complete convenience path.
func TestBackwashFiresListeners(t *testing.T) {
	unit := NewUnit(2.5)
	unit.state = model.FilterClogged

	calls := 0
	unit.AddBackwashListener(func() error {
		calls++
		return nil
	})

	if err := unit.Backwash(); err != nil {
		t.Fatalf("Backwash: %v", err)
	}
	if calls != 1 {
		t.Fatalf("listener calls = %d, want 1", calls)
	}
}
