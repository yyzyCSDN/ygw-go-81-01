package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"bwt/internal/filter"
	"bwt/internal/flow"
	"bwt/internal/lock"
	"bwt/internal/process"
	"bwt/internal/record"
	"bwt/internal/uv"
	"bwt/internal/valve"
)

func TestServerHealth(t *testing.T) {
	service := newTestService(t)
	server := NewServer(service, DefaultConfig())
	request := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	recorder := httptest.NewRecorder()
	server.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("health status = %d, want 200", recorder.Code)
	}
}

func TestServerReport(t *testing.T) {
	service := newTestService(t)
	service.RegisterTank("T1", 120)
	server := NewServer(service, DefaultConfig())
	request := httptest.NewRequest(http.MethodGet, "/api/report", nil)
	recorder := httptest.NewRecorder()
	server.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("report status = %d, want 200", recorder.Code)
	}
}

func newTestService(t *testing.T) *process.Service {
	t.Helper()
	filterUnit := filter.NewUnit(2.5)
	uvUnit := uv.NewUnit()
	meter := flow.NewMeter(180)
	meter.BindFilterProbe(filterUnit.IsClogged)
	filterUnit.AddBackwashListener(func() error {
		meter.InvalidateFilterState()
		return nil
	})
	valves := valve.NewController(8*time.Second, nopConfirmer{})
	valves.Register("injection-main")
	valves.Register("discharge-main")
	store := process.NewTankStore()
	interlock := lock.NewInterlock(nil, meter, 8*time.Second)
	journal := record.NewJournal(t.TempDir())
	return process.NewService(process.Options{
		Filter: filterUnit,
		UV:     uvUnit,
		Flow:   meter,
		Valves: valves,
		Lock:   interlock,
		Record: journal,
		Store:  store,
	})
}
