package main

import (
	"context"
	"league/handlers"
	"league/services"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	cfg := handlers.Load()

	fixtureGen := services.NewFixtureGenerator()
	matchSimulator := services.NewMatchSimulator()
	predictionSvc := services.NewPredictionService(matchSimulator)
	tournamentSvc := services.NewTournamentService(fixtureGen, matchSimulator, predictionSvc)

	tournamentHandler := handlers.NewTournamentHandler(tournamentSvc)

	r := handlers.NewRouter(tournamentHandler)

	srv := &http.Server{
		Addr:         cfg.Server.Address(),
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		log.Printf("Server starting on %s", cfg.Server.Address())
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed to start: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Server shutting down...")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server stopped")
}