package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// TestManualModeEndpoint is an HTTP-layer smoke test for the manual toggle:
// switching to manual mode must report back manual=true, and the resulting
// service status must expose a consistent {Manual:true, Auto:false} pair. The
// deeper dispatch-suppression regression is covered in
// internal/process/monitor_test.go.
func TestManualModeEndpoint(t *testing.T) {
	service := newTestService(t)
	service.RegisterTank("T1", 120)
	server := NewServer(service, DefaultConfig())

	req := httptest.NewRequest(http.MethodGet, "/api/manual?mode=manual", nil)
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("manual endpoint status = %d, want 200", rec.Code)
	}

	status := service.Status()
	if !status.Manual {
		t.Fatalf("status.Manual = false after manual mode; want true")
	}
	if status.Auto {
		t.Fatalf("status.Auto = true after manual mode; want false (auto must sync to manual state)")
	}

	// Leaving manual mode must restore auto.
	req = httptest.NewRequest(http.MethodGet, "/api/manual?mode=auto", nil)
	rec = httptest.NewRecorder()
	server.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("auto endpoint status = %d, want 200", rec.Code)
	}
	status = service.Status()
	if status.Manual {
		t.Fatalf("status.Manual = true after auto mode; want false")
	}
	if !status.Auto {
		t.Fatalf("status.Auto = false after auto mode; want true")
	}
}
