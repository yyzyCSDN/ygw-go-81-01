package main

import (
	"net/http"
	"strconv"

	"bwt/internal/model"
)

func (s *Server) handleZones(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]interface{}{"zones": s.service.ListZones()})
}

func (s *Server) handleRegisterZone(w http.ResponseWriter, r *http.Request) {
	id := model.ZoneID(r.URL.Query().Get("zone"))
	name := r.URL.Query().Get("name")
	if id == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "zone is required"})
		return
	}
	s.service.RegisterZone(model.Zone{ID: id, Name: name})
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok", "zone": string(id)})
}

func (s *Server) handleAuthorizedDischarge(w http.ResponseWriter, r *http.Request) {
	id := model.TankID(r.URL.Query().Get("tank"))
	zone := model.ZoneID(r.URL.Query().Get("zone"))
	if err := s.service.Coordinator().Execute(id, zone); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "discharging", "tank": string(id)})
}

func (s *Server) handleEntries(w http.ResponseWriter, r *http.Request) {
	entries := s.service.LoadEntries()
	writeJSON(w, http.StatusOK, map[string]interface{}{"entries": entries})
}

func (s *Server) handleRotate(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.ParseInt(r.URL.Query().Get("limit"), 10, 64)
	if limit > 0 && s.service.RecordSummary().Entries < int(limit) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "below-limit"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
