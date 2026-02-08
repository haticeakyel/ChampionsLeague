package handlers

import (
	"encoding/json"
	"net/http"

	"league/models"
	"league/services"
)

type TournamentHandler struct {
	tournamentSvc *services.TournamentService
}

func NewTournamentHandler(tournamentSvc *services.TournamentService) *TournamentHandler {
	return &TournamentHandler{
		tournamentSvc: tournamentSvc,
	}
}

func (h *TournamentHandler) Initialize(w http.ResponseWriter, r *http.Request) {
	var req models.InitializeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	resp, err := h.tournamentSvc.Initialize(req.Teams, req.Powers)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	h.respondJSON(w, http.StatusOK, resp)
}

func (h *TournamentHandler) PlayWeek(w http.ResponseWriter, r *http.Request) {
	teams, err := h.tournamentSvc.PlayNextWeek()
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	h.respondJSON(w, http.StatusOK, teams)
}

func (h *TournamentHandler) PlayAll(w http.ResponseWriter, r *http.Request) {
	teams, err := h.tournamentSvc.PlayAllWeeks()
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	h.respondJSON(w, http.StatusOK, teams)
}

func (h *TournamentHandler) GetPredictions(w http.ResponseWriter, r *http.Request) {
	predictions, err := h.tournamentSvc.GetPredictions()
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	h.respondJSON(w, http.StatusOK, predictions)
}

func (h *TournamentHandler) GetState(w http.ResponseWriter, r *http.Request) {
	state, err := h.tournamentSvc.GetState()
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	h.respondJSON(w, http.StatusOK, state)
}

func (h *TournamentHandler) Reset(w http.ResponseWriter, r *http.Request) {
	h.tournamentSvc.Reset()
	h.respondJSON(w, http.StatusOK, map[string]string{"status": "reset"})
}

func (h *TournamentHandler) respondJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}