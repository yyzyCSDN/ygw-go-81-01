package process_test

import (
	"testing"
	"time"

	"bwt/internal/filter"
	"bwt/internal/flow"
	"bwt/internal/lock"
	"bwt/internal/model"
	"bwt/internal/process"
	"bwt/internal/record"
	"bwt/internal/uv"
	"bwt/internal/valve"
)

func newVerifyService01(t *testing.T) (*process.Service, *uv.Unit) {
	t.Helper()
	filterUnit := filter.NewUnit(2.5)
	uvUnit := uv.NewUnit()
	meter := flow.NewMeter(180)
	meter.SetFlow(180)
	meter.BindFilterProbe(filterUnit.IsClogged)
	filterUnit.AddBackwashListener(func() error {
		meter.InvalidateFilterState()
		return nil
	})
	valves := valve.NewController(8*time.Second, okConfirmer01{})
	valves.Register("injection-main")
	valves.Register("discharge-main")
	store := process.NewTankStore()
	interlock := lock.NewInterlock(nil, meter, 8*time.Second)
	journal := record.NewJournal(t.TempDir())
	svc := process.NewService(process.Options{
		Filter: filterUnit,
		UV:     uvUnit,
		Flow:   meter,
		Valves: valves,
		Lock:   interlock,
		Record: journal,
		Store:  store,
	})
	return svc, uvUnit
}

type okConfirmer01 struct{}

func (okConfirmer01) Confirm(id model.ValveID, want model.ValvePosition) error {
	return nil
}

func TestTreatErrorNotSwallowed(t *testing.T) {
	svc, uvUnit := newVerifyService01(t)
	svc.RegisterTank("T1", 100)
	uvUnit.SetFailed(true)
	if err := svc.Treat("T1"); err == nil {
		t.Fatal("treatment start failure must be reported")
	}
	if svc.TankStatus("T1") != model.TankError {
		t.Fatalf("tank state = %s, want error", svc.TankStatus("T1"))
	}
}
