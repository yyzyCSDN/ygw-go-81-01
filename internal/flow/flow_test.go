package flow

import "testing"

// TestInvalidateFilterStateReprobes ensures that after a backwash invalidates
// the cached filter state, the flow side re-probes the live filter unit and
// observes the freshly-written "online" value rather than the stale cached
// "clogged" value. This is the regression that caused a restored filter to be
// treated as still clogged and trigger an unwanted throttle-down.
func TestInvalidateFilterStateReprobes(t *testing.T) {
	meter := NewMeter(180)

	// Simulate a live filter probe: starts clogged, then recovers after backwash.
	clogged := true
	meter.BindFilterProbe(func() bool { return clogged })

	if !meter.IsFilterClogged() {
		t.Fatal("expected clogged before backwash")
	}

	// Backwash completes: the live filter unit flips to online, and its
	// backwash listener calls InvalidateFilterState() on the meter.
	clogged = false
	meter.InvalidateFilterState()

	// Both reader entry points must now reflect the recovered (online) state.
	if meter.IsFilterClogged() {
		t.Fatal("IsFilterClogged returned stale clogged value after backwash")
	}
	if meter.FilterClogged() {
		t.Fatal("FilterClogged returned stale clogged value after backwash")
	}
}

// TestCacheStaysValidAcrossReads guards against re-probing on every read once
// the cache has been refreshed, which would defeat the purpose of the cache.
func TestCacheStaysValidAcrossReads(t *testing.T) {
	meter := NewMeter(180)
	probes := 0
	meter.BindFilterProbe(func() bool {
		probes++
		return true
	})

	// Initial bind probes once.
	if probes != 1 {
		t.Fatalf("probes after bind = %d, want 1", probes)
	}

	_ = meter.IsFilterClogged()
	_ = meter.FilterClogged()
	_ = meter.IsFilterClogged()

	// Cache is valid: no additional probes should have occurred.
	if probes != 1 {
		t.Fatalf("probes after cached reads = %d, want 1", probes)
	}

	// After invalidation exactly one further probe happens on next read.
	meter.InvalidateFilterState()
	_ = meter.IsFilterClogged()
	if probes != 2 {
		t.Fatalf("probes after invalidation = %d, want 2", probes)
	}
}
