package main

import (
	"balancer/internal/balancer"
	"balancer/internal/config"
	healthchecker "balancer/internal/health-checker"
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/hashicorp/go-hclog"
)

func main() {
	log := hclog.Default()

	cfg, err := config.LoadConfig("config.yaml")
	if err != nil {
		log.Error("Error to load config", "config", err)
		os.Exit(1)
	}
	if len(cfg.Backends) == 0 {
		log.Error("backends equal 0")
		os.Exit(1)
	}

	mux := http.NewServeMux()

	checker := healthchecker.NewChecker(log, cfg.Backends)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	checker.Start(ctx)

	lb := balancer.NewLoadBalancer(log, cfg.Backends, checker)

	mux.Handle("/api/{path...}", lb)

	srv := &http.Server{
		Addr:    cfg.Server.Port,
		Handler: mux,
	}

	log.Info("The server was opened", "port", cfg.Server.Port)

	go func() {
		quit := make(chan os.Signal, 1)
		signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
		<-quit

		log.Info("Shutting down server...")

		shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer shutdownCancel()

		if err := srv.Shutdown(shutdownCtx); err != nil {
			log.Error("Error to shutdown server", "error", err)
		}
		cancel()
	}()

	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Error("Error to start server", "error", err)
		os.Exit(1)
	}

	log.Info("Server stopped")
}
