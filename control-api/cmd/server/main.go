package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"controlplane/control-api/internal/api"
)

func main() {
	logger := log.New(os.Stdout, "CONTROL-API: ", log.LstdFlags)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// In a real scenario, we might swap this for a persistent backend (e.g. Postgres)
	// based on configuration. For now, we use the reference memory backend.
	backend := api.NewMemoryBackend()

	srv := api.NewServer(backend, logger)

	httpSrv := &http.Server{
		Addr:    ":" + port,
		Handler: srv,
	}

	// Server run context
	serverCtx, serverStopCtx := context.WithCancel(context.Background())

	// Listen for syscall signals for process to interrupt/quit
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGHUP, syscall.SIGINT, syscall.SIGTERM, syscall.SIGQUIT)

	go func() {
		<-sig

		// Shutdown signal with grace period of 30 seconds
		shutdownCtx, cancel := context.WithTimeout(serverCtx, 30*time.Second)
		defer cancel()

		go func() {
			<-shutdownCtx.Done()
			if shutdownCtx.Err() == context.DeadlineExceeded {
				logger.Fatal("graceful shutdown timed out.. forcing exit.")
			}
		}()

		// Trigger graceful shutdown
		logger.Println("server shutting down...")
		if err := httpSrv.Shutdown(shutdownCtx); err != nil {
			logger.Fatal(err)
		}
		serverStopCtx()
	}()

	logger.Println("server listening on :8080")
	if err := httpSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		logger.Fatal(err)
	}

	// Wait for server context to be stopped
	<-serverCtx.Done()
	logger.Println("server exited")
}
