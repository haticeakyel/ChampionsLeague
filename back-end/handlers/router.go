package handlers

import "github.com/gorilla/mux"

func NewRouter(handler *TournamentHandler) *mux.Router {
	r := mux.NewRouter()

	r.Use(Logger)
	r.Use(CORS)

	api := r.PathPrefix("/league").Subrouter()

	api.HandleFunc("/initialize", handler.Initialize).Methods("POST", "OPTIONS")
	api.HandleFunc("/play-week", handler.PlayWeek).Methods("POST", "OPTIONS")
	api.HandleFunc("/play-all", handler.PlayAll).Methods("POST", "OPTIONS")
	api.HandleFunc("/predict", handler.GetPredictions).Methods("GET", "OPTIONS")
	api.HandleFunc("/state", handler.GetState).Methods("GET", "OPTIONS")
	api.HandleFunc("/reset", handler.Reset).Methods("POST", "OPTIONS")

	return r
}