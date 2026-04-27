package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"voicemore-server/config"
	"voicemore-server/engine"
	"voicemore-server/handler"
	"voicemore-server/middleware"
)

func main() {
	log.SetFlags(log.Ldate | log.Ltime | log.Lmicroseconds)
	log.Println("=== Voicemore Recognition Server ===")

	// Parse configuration
	cfg := config.DefaultConfig()
	cfg.ParseFlags()

	log.Printf("[config] Listen: %s", cfg.ListenAddr())
	log.Printf("[config] Model dir: %s", cfg.ModelDir)
	log.Printf("[config] Provider: %s, Threads: %d", cfg.Provider, cfg.NumThreads)

	// Validate model files
	if err := cfg.Validate(); err != nil {
		log.Fatalf("[config] %v", err)
	}

	// Initialize recognition engine
	eng, err := engine.New(cfg.ModelPath, cfg.TokensPath, cfg.Provider, cfg.NumThreads)
	if err != nil {
		log.Fatalf("[engine] Failed to initialize: %v", err)
	}
	defer eng.Close()

	// Create handlers
	recognizeHandler := handler.NewRecognizeHandler(eng, cfg)
	healthHandler := handler.NewHealthHandler(eng)

	// Setup routes
	mux := http.NewServeMux()
	mux.Handle("/api/v1/recognize", recognizeHandler)
	mux.Handle("/api/v1/health", healthHandler)

	// Apply middleware stack: Logger -> CORS -> RateLimit -> Handler
	rateLimiter := middleware.NewRateLimit(60, time.Minute) // 60 requests per minute per IP
	var h http.Handler = mux
	h = rateLimiter.Wrap(h)
	h = middleware.CORS(h)
	h = middleware.Logger(h)

	// Create HTTP server
	srv := &http.Server{
		Addr:         cfg.ListenAddr(),
		Handler:      h,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Graceful shutdown
	done := make(chan os.Signal, 1)
	signal.Notify(done, os.Interrupt, syscall.SIGTERM)

	go func() {
		log.Printf("[server] Listening on %s", cfg.ListenAddr())
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("[server] Listen error: %v", err)
		}
	}()

	// Wait for shutdown signal
	<-done
	log.Println("[server] Shutting down...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("[server] Shutdown error: %v", err)
	}

	log.Println("[server] Stopped")
}
