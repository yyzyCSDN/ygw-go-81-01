package main

import (
	"net/http"
	"strconv"

	"bwt/internal/model"
)

func (s *Server) handleObserve(w http.ResponseWriter, r *http.Request) {
	pressure, _ := strconv.ParseFloat(r.URL.Query().Get("pressure"), 64)
	state := s.service.ObservePressure(pressure)
	writeJSON(w, http.StatusOK, map[string]string{"filter": string(state)})
}

func (s *Server) handleFlow(w http.ResponseWriter, r *http.Request) {
	value, _ := strconv.ParseFloat(r.URL.Query().Get("value"), 64)
	s.service.SetFlow(value)
	writeJSON(w, http.StatusOK, map[string]float64{"flow": value})
}

func (s *Server) handleMinimum(w http.ResponseWriter, r *http.Request) {
	value, _ := strconv.ParseFloat(r.URL.Query().Get("value"), 64)
	s.service.SetMinimumFlow(value)
	writeJSON(w, http.StatusOK, map[string]float64{"minimum": value})
}

func (s *Server) handleReset(w http.ResponseWriter, r *http.Request) {
	id := model.TankID(r.URL.Query().Get("tank"))
	if err := s.service.ResetTank(id); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "reset", "tank": string(id)})
}

func (s *Server) handleTransition(w http.ResponseWriter, r *http.Request) {
	id := model.TankID(r.URL.Query().Get("tank"))
	next := model.TankState(r.URL.Query().Get("state"))
	if !s.service.TransitionTank(id, next) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid transition"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok", "tank": string(id)})
}

func (s *Server) handleCloseValves(w http.ResponseWriter, r *http.Request) {
	if err := s.service.CloseValves(); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "closed"})
}

func (s *Server) handleAuthorize(w http.ResponseWriter, r *http.Request) {
	zone := model.ZoneID(r.URL.Query().Get("zone"))
	flow, _ := strconv.ParseFloat(r.URL.Query().Get("flow"), 64)
	dose, _ := strconv.Atoi(r.URL.Query().Get("dose"))
	allowed := s.service.AuthorizeDischarge(zone, flow, dose)
	writeJSON(w, http.StatusOK, map[string]bool{"allowed": allowed})
}

func (s *Server) handleSummary(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.service.RecordSummary())
}

func (s *Server) handleDose(w http.ResponseWriter, r *http.Request) {
	volume, _ := strconv.ParseFloat(r.URL.Query().Get("volume"), 64)
	dose := s.service.DoseForVolume(volume)
	writeJSON(w, http.StatusOK, map[string]int{"dose": dose})
}

func (s *Server) handleRemaining(w http.ResponseWriter, r *http.Request) {
	target, _ := strconv.Atoi(r.URL.Query().Get("target"))
	remaining := s.service.RemainingDose(target)
	writeJSON(w, http.StatusOK, map[string]int{"remaining": remaining})
}

func (s *Server) handleBackwashIfRequired(w http.ResponseWriter, r *http.Request) {
	pressure, _ := strconv.ParseFloat(r.URL.Query().Get("pressure"), 64)
	backwashed := s.service.BackwashIfRequired(pressure)
	writeJSON(w, http.StatusOK, map[string]bool{"backwashed": backwashed})
}

func (s *Server) handleMonitorPressure(w http.ResponseWriter, r *http.Request) {
	pressure, _ := strconv.ParseFloat(r.URL.Query().Get("pressure"), 64)
	clogged := s.service.MonitorPressure(pressure)
	writeJSON(w, http.StatusOK, map[string]bool{"clogged": clogged})
}

func (s *Server) handleAutoTick(w http.ResponseWriter, r *http.Request) {
	if err := s.service.AutoTick(); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
