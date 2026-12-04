package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"stream-analytics/internal/analytics"
	"stream-analytics/internal/api"
	"stream-analytics/internal/cache"
	"stream-analytics/internal/processor"
)

func main() {
	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	redisAddr := os.Getenv("REDIS_ADDR")
	if redisAddr == "" {
		redisAddr = "localhost:6379"
	}

	redisPassword := os.Getenv("REDIS_PASSWORD")

	redisCache := cache.NewRedisCache(redisAddr, redisPassword, 0)
	defer redisCache.Close()

	pingCtx, cancelPing := context.WithTimeout(ctx, 5*time.Second)
	err := redisCache.Ping(pingCtx)
	cancelPing()

	if err != nil {
		log.Fatalf("Redis connection failed: %v", err)
	}

	log.Println("Connected to Redis")

	analyzer := analytics.NewAnalyzer(50)
	eventProcessor := processor.NewProcessor(analyzer, 1000)
	eventProcessor.Run(ctx)

	httpAPI := api.NewAPI(eventProcessor, redisCache)
	go httpAPI.CollectResults(ctx)

	server := &http.Server{
		Addr:              ":8080",
		Handler:           httpAPI.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	serverErrors := make(chan error, 1)

	go func() {
		log.Println("Stream Analytics started on :8080")
		serverErrors <- server.ListenAndServe()
	}()

	select {
	case err := <-serverErrors:
		if !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("HTTP server error: %v", err)
		}

	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(
			context.Background(),
			5*time.Second,
		)
		defer cancel()

		if err := server.Shutdown(shutdownCtx); err != nil {
			log.Printf("HTTP shutdown error: %v", err)
		}
	}
}
