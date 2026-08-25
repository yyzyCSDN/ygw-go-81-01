package process

import (
	"testing"
	"time"

	"bwt/internal/filter"
	"bwt/internal/flow"
	"bwt/internal/lock"
	"bwt/internal/model"
	"bwt/internal/record"
	"bwt/internal/uv"
	"bwt/internal/valve"
)

// newService builds a Service wired with the same dependencies the real server uses,
// so the dose-redeploy path can be exercised end to end.
func newService(t *testing.T) *Service {
	t.Helper()
	filterUnit := filter.NewUnit(2.5)
	uvUnit := uv.NewUnit()
	meter := flow.NewMeter(180)
	meter.BindFilterProbe(filterUnit.IsClogged)
	valves := valve.NewController(8*time.Second, nopConfirmer{})
	valves.Register("injection-main")
	valves.Register("discharge-main")
	store := NewTankStore()
	interlock := lock.NewInterlock(nil, meter, 8*time.Second)
	journal := record.NewJournal(t.TempDir())
	return NewService(Options{
		Filter: filterUnit,
		UV:     uvUnit,
		Flow:   meter,
		Valves: valves,
		Lock:   interlock,
		Record: journal,
		Store:  store,
	})
}

type nopConfirmer struct{}

func (nopConfirmer) Confirm(id model.ValveID, want model.ValvePosition) error { return nil }

// TestSetDischargeStandardRedeploysDoseSequence guards the bug where switching
// the discharge standard (e.g. near-coast -> open-sea when leaving for the open
// sea) only updated the stored standard but never re-pushed the matching dose
// sequence to the UV unit. The UV side kept reading the old sequence, so the
// discharged water failed the new standard.
func TestSetDischargeStandardRedeploysDoseSequence(t *testing.T) {
	service := newService(t)

	// Freshly booted service runs the near-coast standard, whose sequence
	// sums to 80+90+100 = 270.
	if got, want := service.Standard(), model.StandardNearCoast; got != want {
		t.Fatalf("initial standard = %s, want %s", got, want)
	}
	if got, want := service.uv.CurrentDose(), 270; got != want {
		t.Fatalf("initial UV dose = %d, want %d", got, want)
	}

	// Switch to the open-sea standard. The UV unit must immediately read the
	// new sequence (40+60+80 = 180), not the stale near-coast value (270).
	if err := service.SetDischargeStandard(model.StandardOpenSea); err != nil {
		t.Fatalf("SetDischargeStandard: %v", err)
	}
	if got, want := service.Standard(), model.StandardOpenSea; got != want {
		t.Fatalf("standard after switch = %s, want %s", got, want)
	}
	if got, want := service.uv.CurrentDose(), 180; got != want {
		t.Fatalf("UV dose after switch = %d, want %d (sequence was not redeployed)", got, want)
	}

	// Switching back must redeploy the near-coast sequence again — the UV
	// unit must never accumulate doses across switches.
	if err := service.SetDischargeStandard(model.StandardNearCoast); err != nil {
		t.Fatalf("SetDischargeStandard back: %v", err)
	}
	if got, want := service.uv.CurrentDose(), 270; got != want {
		t.Fatalf("UV dose after switching back = %d, want %d (doses must not accumulate)", got, want)
	}
}
