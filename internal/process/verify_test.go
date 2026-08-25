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

func newVerifyService05(t *testing.T) (*process.Service, *uv.Unit) {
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
	valves := valve.NewController(8*time.Second, okConfirmer05{})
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

type okConfirmer05 struct{}

func (okConfirmer05) Confirm(id model.ValveID, want model.ValvePosition) error {
	return nil
}

func TestDoseSeqRedispatchedOnStdSwitch(t *testing.T) {
	svc, uvUnit := newVerifyService05(t)
	if err := svc.SetDischargeStandard(model.StandardOpenSea); err != nil {
		t.Fatal(err)
	}
	want := model.TotalDose(model.DoseSequence(model.StandardOpenSea))
	if got := uvUnit.CurrentDose(); got != want {
		t.Fatalf("uv dose = %d, want %d", got, want)
	}
}
