// Command server chạy API của lab hệ thống file trong bộ nhớ.
package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"memfs/internal/fs"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	files := fs.New()
	if err := seed(files); err != nil {
		log.Fatal(err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})
	files.Routes(mux)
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

// seed tạo vài mục mẫu để giao diện không trống khi mở lần đầu.
func seed(files *fs.FS) error {
	for _, p := range []string{"/tai-lieu/ghi-chu", "/anh"} {
		if _, err := files.Mkdir(p); err != nil {
			return err
		}
	}
	for p, content := range map[string]string{
		"/doc-truoc.txt":                  "Mọi thứ ở đây nằm trong RAM. Khởi động lại server là về ban đầu.\n",
		"/tai-lieu/ghi-chu/composite.txt": "File và thư mục dùng chung một interface.\n",
	} {
		if _, err := files.Write(p, content, true); err != nil {
			return err
		}
	}
	return nil
}
