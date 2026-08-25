package filter_test

import (
	"testing"

	"bwt/internal/filter"
	"bwt/internal/flow"
)

func TestFilterCacheInvalidatedOnBackwash(t *testing.T) {
	filterUnit := filter.NewUnit(2.5)
	meter := flow.NewMeter(180)
	meter.BindFilterProbe(filterUnit.IsClogged)
	filterUnit.AddBackwashListener(func() error {
		meter.InvalidateFilterState()
		return nil
	})
	filterUnit.ObservePressure(3.0)
	meter.SetFilterClogged(true)
	if err := filterUnit.Backwash(); err != nil {
		t.Fatal(err)
	}
	if meter.IsFilterClogged() {
		t.Fatal("flow cache must be invalidated after backwash")
	}
}