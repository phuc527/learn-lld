// Package before là code cần review. Nó CỐ Ý có lỗi, đừng dùng lại.
// Hãy tự tìm lỗi trước khi đọc bảng đáp án trong README.
package before

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"jobretry/internal/task"
)

const maxRetries = 3

type Job struct {
	ID       string `json:"id"`
	Kind     string `json:"kind"`
	Status   string `json:"status"`
	Attempts int    `json:"attempts"`
	Error    string `json:"error"`
}

type Server struct {
	jobs map[string]*Job
	run  task.Runner
}

func NewServer(run task.Runner) *Server {
	return &Server{jobs: map[string]*Job{}, run: run}
}

func (s *Server) Routes(mux *http.ServeMux) {
	mux.HandleFunc("POST /jobs", s.submit)
	mux.HandleFunc("GET /jobs/{id}", s.get)
	mux.HandleFunc("GET /jobs/{id}/retry", s.retry)
}

func (s *Server) submit(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Kind string `json:"kind"`
	}
	json.NewDecoder(r.Body).Decode(&req)

	job := &Job{
		ID:     fmt.Sprint(len(s.jobs) + 1),
		Kind:   req.Kind,
		Status: "RUNNING",
	}
	s.jobs[job.ID] = job
	go s.process(r.Context(), job)

	json.NewEncoder(w).Encode(job)
}

func (s *Server) get(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(s.jobs[r.PathValue("id")])
}

func (s *Server) retry(w http.ResponseWriter, r *http.Request) {
	job := s.jobs[r.PathValue("id")]
	go s.process(r.Context(), job)
	json.NewEncoder(w).Encode(job)
}

func (s *Server) process(ctx context.Context, job *Job) {
	// Thử tối đa 3 lần.
	for i := 0; i <= maxRetries; i++ {
		err := s.run(ctx, job.Kind, i+1)
		job.Attempts++
		if err == nil {
			job.Status = "SUCCEEDED"
			return
		}
		job.Error = err.Error()
	}
	job.Status = "FAILED"
}
