// Command server chạy API của lab stack.
package main

import (
	"cmp"
	"context"
	"errors"
	"log"
	"net/http"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"stacklab/internal/stack"
	"stacklab/internal/stackapi"
)

const capacity = 12 // Nhỏ, để cả stack vừa màn hình và dễ thử lúc đầy.

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	numbers := seeded(cmp.Compare[int], 5, 3, 8, 3)
	words := seeded(strings.Compare, "xoài", "cam", "táo")

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})
	stackapi.Routes(mux, "numbers", numbers, stackapi.CleanNumber)
	stackapi.Routes(mux, "words", words, stackapi.CleanWord)
	stackapi.RaceRoute(mux)
	srv := &http.Server{Addr: ":8080", Handler: mux, ReadHeaderTimeout: 5 * time.Second}

	shutdownDone := make(chan struct{})
	go func() {
		defer close(shutdownDone)
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			log.Printf("shutdown: %v", err)
		}
	}()

	log.Printf("listening on %s", srv.Addr)
	if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
	<-shutdownDone
}

// seeded tạo stack có sẵn vài giá trị, để giao diện không trống khi mở lần đầu.
func seeded[T any](compare func(a, b T) int, values ...T) *stack.SyncStack[T] {
	s := stack.NewSync(capacity, compare)
	for _, v := range values {
		if err := s.Push(v); err != nil {
			log.Fatal(err)
		}
	}
	return s
}
