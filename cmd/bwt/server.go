package main

import (
	"net/http"

	"bwt/internal/process"
)

type Server struct {
	service *process.Service
	config  Config
	mux     *http.ServeMux
}

func NewServer(service *process.Service, config Config) *Server {
	server := &Server{
		service: service,
		config:  config,
		mux:     http.NewServeMux(),
	}
	server.routes()
	return server
}

func (s *Server) routes() {
	s.mux.HandleFunc("/healthz", s.handleHealth)
	s.mux.HandleFunc("/api/tanks", s.handleTanks)
	s.mux.HandleFunc("/api/treat", s.handleTreat)
	s.mux.HandleFunc("/api/discharge", s.handleDischarge)
	s.mux.HandleFunc("/api/standard", s.handleStandard)
	s.mux.HandleFunc("/api/manual", s.handleManual)
	s.mux.HandleFunc("/api/inject", s.handleInject)
	s.mux.HandleFunc("/api/report", s.handleReport)
	s.mux.HandleFunc("/api/cycle", s.handleCycle)
	s.mux.HandleFunc("/api/backwash", s.handleBackwash)
	s.mux.HandleFunc("/api/observe", s.handleObserve)
	s.mux.HandleFunc("/api/flow", s.handleFlow)
	s.mux.HandleFunc("/api/minimum", s.handleMinimum)
	s.mux.HandleFunc("/api/reset", s.handleReset)
	s.mux.HandleFunc("/api/transition", s.handleTransition)
	s.mux.HandleFunc("/api/close", s.handleCloseValves)
	s.mux.HandleFunc("/api/authorize", s.handleAuthorize)
	s.mux.HandleFunc("/api/summary", s.handleSummary)
	s.mux.HandleFunc("/api/dose", s.handleDose)
	s.mux.HandleFunc("/api/remaining", s.handleRemaining)
	s.mux.HandleFunc("/api/zones", s.handleZones)
	s.mux.HandleFunc("/api/zone/register", s.handleRegisterZone)
	s.mux.HandleFunc("/api/authorized-discharge", s.handleAuthorizedDischarge)
	s.mux.HandleFunc("/api/entries", s.handleEntries)
	s.mux.HandleFunc("/api/rotate", s.handleRotate)
	s.mux.HandleFunc("/api/status", s.handleStatus)
	s.mux.HandleFunc("/api/backwash-if-required", s.handleBackwashIfRequired)
	s.mux.HandleFunc("/api/monitor-pressure", s.handleMonitorPressure)
	s.mux.HandleFunc("/api/autotick", s.handleAutoTick)
	s.mux.HandleFunc("/", s.handleConsole)
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mux.ServeHTTP(w, r)
}
