package main

import (
	"encoding/json"
	"net/http"
	"path/filepath"

	"bwt/internal/model"
)

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleTanks(w http.ResponseWriter, r *http.Request) {
	tanks := s.service.AllTanks()
	writeJSON(w, http.StatusOK, map[string]interface{}{"tanks": tanks})
}

func (s *Server) handleTreat(w http.ResponseWriter, r *http.Request) {
	id := model.TankID(r.URL.Query().Get("tank"))
	if id == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "tank is required"})
		return
	}
	if err := s.service.Treat(id); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "treated", "tank": string(id)})
}

func (s *Server) handleDischarge(w http.ResponseWriter, r *http.Request) {
	id := model.TankID(r.URL.Query().Get("tank"))
	if id == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "tank is required"})
		return
	}
	if err := s.service.Discharge(id); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "discharging", "tank": string(id)})
}

func (s *Server) handleStandard(w http.ResponseWriter, r *http.Request) {
	value := r.URL.Query().Get("standard")
	standard := model.DischargeStandard(value)
	if standard != model.StandardNearCoast && standard != model.StandardOpenSea {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid standard"})
		return
	}
	if err := s.service.SetDischargeStandard(standard); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok", "standard": string(standard)})
}

func (s *Server) handleManual(w http.ResponseWriter, r *http.Request) {
	manual := r.URL.Query().Get("mode") == "manual"
	if err := s.service.SetManualMode(manual); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok", "manual": boolString(manual)})
}

func (s *Server) handleConsole(w http.ResponseWriter, r *http.Request) {
	path := filepath.Join(s.config.WebDir, "console.html")
	http.ServeFile(w, r, path)
}

func boolString(value bool) string {
	if value {
		return "true"
	}
	return "false"
}

func writeJSON(w http.ResponseWriter, status int, value interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
