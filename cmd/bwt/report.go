package main

import (
	"net/http"

	"bwt/internal/model"
)

func (s *Server) handleReport(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.service.Report())
}

func (s *Server) handleInject(w http.ResponseWriter, r *http.Request) {
	id := model.TankID(r.URL.Query().Get("tank"))
	if id == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "tank is required"})
		return
	}
	if err := s.service.Inject(id); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "injecting", "tank": string(id)})
}

func (s *Server) handleCycle(w http.ResponseWriter, r *http.Request) {
	id := model.TankID(r.URL.Query().Get("tank"))
	if id == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "tank is required"})
		return
	}
	if err := s.service.Cycle(id); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "cycled", "tank": string(id)})
}

func (s *Server) handleBackwash(w http.ResponseWriter, r *http.Request) {
	if err := s.service.Backwash(); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "backwashed"})
}
