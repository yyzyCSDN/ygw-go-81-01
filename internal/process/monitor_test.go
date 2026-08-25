package process

import (
	"errors"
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

// recordingConfirmer records the valve operations the automatic control
// component attempts, so a test can prove auto stopped issuing commands once
// manual mode was engaged.
type recordingConfirmer struct {
	calls []model.ValveID
}

func (r *recordingConfirmer) Confirm(id model.ValveID, want model.ValvePosition) error {
	r.calls = append(r.calls, id)
	return nil
}

func newManualTestService(t *testing.T, confirmer valve.Confirmer) *Service {
	t.Helper()
	filterUnit := filter.NewUnit(2.5)
	uvUnit := uv.NewUnit()
	meter := flow.NewMeter(180)
	meter.BindFilterProbe(filterUnit.IsClogged)
	filterUnit.AddBackwashListener(func() error {
		meter.InvalidateFilterState()
		return nil
	})
	valves := valve.NewController(8*time.Second, confirmer)
	valves.Register("injection-main")
	valves.Register("discharge-main")
	valves.Register("discharge-T1")
	store := NewTankStore()
	interlock := lock.NewInterlock(nil, meter, 8*time.Second)
	journal := record.NewJournal(t.TempDir())
	svc := NewService(Options{
		Filter: filterUnit,
		UV:     uvUnit,
		Flow:   meter,
		Valves: valves,
		Lock:   interlock,
		Record: journal,
		Store:  store,
	})
	svc.RegisterTank("T1", 120)
	return svc
}

// TestManualModeSyncsAndSuppressesAuto reproduces the reported defect: after
// the operator switches ballast water handling to manual mode, the automatic
// control component must (1) reflect that state on the auto flag and (2) stop
// issuing valve commands on AutoTick. Previously SetManualMode only flipped
// the manual flag without syncing the auto flag, and dispatchPending never
// consulted the manual flag, so automatic valve operations kept firing and
// clobbered whatever the operator had just done by hand.
func TestManualModeSyncsAndSuppressesAuto(t *testing.T) {
	confirmer := &recordingConfirmer{}
	svc := newManualTestService(t, confirmer)
	// T1 is treated, so dispatchPending would otherwise open discharge-T1.
	svc.store.SetState("T1", model.TankTreated, model.PhaseIdle)

	if err := svc.SetManualMode(true); err != nil {
		t.Fatalf("SetManualMode(true) = %v", err)
	}

	// Manual state must sync to the automatic control component.
	if svc.IsAuto() {
		t.Fatalf("IsAuto() = true after entering manual mode; auto must be false")
	}
	if !svc.IsManual() {
		t.Fatalf("IsManual() = false after entering manual mode")
	}

	// AutoTick must stop dispatching valve operations while manual is active.
	before := len(confirmer.calls)
	err := svc.AutoTick()
	if !errors.Is(err, model.ErrManualOverride) {
		t.Fatalf("AutoTick() in manual mode = %v, want %v", err, model.ErrManualOverride)
	}
	if got := len(confirmer.calls); got != before {
		t.Fatalf("confirmer calls during manual mode = %d, want %d (auto must not issue valve ops)", got, before)
	}
}

// TestAutoResumesAfterManual ensures leaving manual mode re-enables automatic
// operation: the auto flag is restored and AutoTick dispatches again (the
// confirmer observes the valve operation) rather than continuing to suppress.
func TestAutoResumesAfterManual(t *testing.T) {
	confirmer := &recordingConfirmer{}
	svc := newManualTestService(t, confirmer)
	svc.store.SetState("T1", model.TankTreated, model.PhaseIdle)

	if err := svc.SetManualMode(true); err != nil {
		t.Fatalf("SetManualMode(true) = %v", err)
	}
	if err := svc.SetManualMode(false); err != nil {
		t.Fatalf("SetManualMode(false) = %v", err)
	}

	if !svc.IsAuto() {
		t.Fatalf("IsAuto() = false after leaving manual mode; auto must be restored")
	}
	if svc.IsManual() {
		t.Fatalf("IsManual() = true after leaving manual mode")
	}

	// With auto restored, AutoTick must not be suppressed and must reach the
	// discharge valve. WaitStable inside the interlock uses a 8s timeout but
	// flow is 0 (below minimum), so RequestDischarge blocks the discharge path
	// via Discharge(); however dispatchPending calls OpenDischarge directly,
	// bypassing the interlock, so the confirmer should observe discharge-T1.
	before := len(confirmer.calls)
	_ = svc.AutoTick()
	if got := len(confirmer.calls); got <= before {
		t.Fatalf("confirmer calls after resuming auto = %d, want > %d", got, before)
	}
}

// TestManualModeRoundTrip verifies that re-entering the same mode is rejected
// (ErrAlreadyManual) so the operator gets clear feedback and the auto/manual
// flags are not toggled spuriously, and that a full manual->auto->manual
// round trip keeps both flags consistent throughout.
func TestManualModeRoundTrip(t *testing.T) {
	confirmer := &recordingConfirmer{}
	svc := newManualTestService(t, confirmer)

	// auto initially.
	if !svc.IsAuto() || svc.IsManual() {
		t.Fatalf("initial state = {auto:%v manual:%v}, want {auto:true manual:false}", svc.IsAuto(), svc.IsManual())
	}
	if err := svc.SetManualMode(true); err != nil {
		t.Fatalf("SetManualMode(true) = %v", err)
	}
	if svc.IsAuto() || !svc.IsManual() {
		t.Fatalf("after manual = {auto:%v manual:%v}, want {auto:false manual:true}", svc.IsAuto(), svc.IsManual())
	}
	// Re-entering the same mode is a no-op error.
	if err := svc.SetManualMode(true); !errors.Is(err, model.ErrAlreadyManual) {
		t.Fatalf("second SetManualMode(true) = %v, want %v", err, model.ErrAlreadyManual)
	}
	// Back to auto.
	if err := svc.SetManualMode(false); err != nil {
		t.Fatalf("SetManualMode(false) = %v", err)
	}
	if !svc.IsAuto() || svc.IsManual() {
		t.Fatalf("after resume = {auto:%v manual:%v}, want {auto:true manual:false}", svc.IsAuto(), svc.IsManual())
	}
}
