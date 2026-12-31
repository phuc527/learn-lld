// Command server chạy API của lab gửi job và thử lại.
package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"jobretry/internal/jobs"
	"jobretry/internal/task"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	manager := jobs.NewManager(jobs.Config{
		Workers:        2,
		Capacity:       20,
		MaxAttempts:    4,
		AttemptTimeout: 2 * time.Second,
		BaseDelay:      2 * time.Second,
		MaxDelay:       10 * time.Second,
	}, task.Run)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})
	manager.Routes(mux)
	srv := &http.Server{Addr: ":8080", Handler: mux, ReadHeaderTimeout: 5 * time.Second}

	shutdownDone := make(chan struct{})
	go func() {
		defer close(shutdownDone)
		<-ctx.Done()
		// Docker giết container sau 10 giây, nên phải xong trước đó.
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		defer cancel()
		// Ngừng nhận request trước, rồi mới chờ job đang chạy.
		if err := srv.Shutdown(shutdownCtx); err != nil {
			log.Printf("shutdown http: %v", err)
		}
		if err := manager.Close(shutdownCtx); err != nil {
			log.Printf("shutdown jobs: %v", err)
		}
	}()

	log.Printf("listening on %s", srv.Addr)
	if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
	<-shutdownDone
}
