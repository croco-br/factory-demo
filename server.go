// factory-demo: small HTTP service the Software Factory implements against.
package main

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/croco-br/factory-demo/internal/store"
)

const maxBodyBytes = 1 << 20 // 1 MiB

// server holds the task store the HTTP handlers act on.
type server struct {
	tasks *store.Store
}

// routes wires the service endpoints onto a mux backed by s.
func routes(s *store.Store) *http.ServeMux {
	srv := &server{tasks: s}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok\n"))
	})
	mux.HandleFunc("GET /tasks", srv.list)
	mux.HandleFunc("POST /tasks", srv.create)
	mux.HandleFunc("GET /tasks/{id}", srv.get)
	mux.HandleFunc("PUT /tasks/{id}", srv.update)
	mux.HandleFunc("DELETE /tasks/{id}", srv.remove)
	return mux
}

func (s *server) list(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, s.tasks.List())
}

func (s *server) create(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Title string `json:"title"`
	}
	if !decodeBody(w, r, &in) || !checkTitle(w, in.Title) {
		return
	}
	task := s.tasks.Create(strings.TrimSpace(in.Title))
	writeJSON(w, http.StatusCreated, task)
}

func (s *server) get(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	task, err := s.tasks.Get(id)
	if err != nil {
		writeErr(w, http.StatusNotFound, "task not found")
		return
	}
	writeJSON(w, http.StatusOK, task)
}

func (s *server) update(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var in struct {
		Title string `json:"title"`
		Done  bool   `json:"done"`
	}
	if !decodeBody(w, r, &in) || !checkTitle(w, in.Title) {
		return
	}
	task, err := s.tasks.Update(id, strings.TrimSpace(in.Title), in.Done)
	if err != nil {
		writeErr(w, http.StatusNotFound, "task not found")
		return
	}
	writeJSON(w, http.StatusOK, task)
}

func (s *server) remove(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if err := s.tasks.Delete(id); err != nil {
		writeErr(w, http.StatusNotFound, "task not found")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// decodeBody decodes a JSON request body capped at maxBodyBytes. On failure
// it writes the error response and returns false.
func decodeBody(w http.ResponseWriter, r *http.Request, dst any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	if err := json.NewDecoder(r.Body).Decode(dst); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON body")
		return false
	}
	return true
}

// checkTitle validates a task title is present and bounded. On failure it
// writes the error response and returns false.
func checkTitle(w http.ResponseWriter, title string) bool {
	title = strings.TrimSpace(title)
	if title == "" || len(title) > 200 {
		writeErr(w, http.StatusBadRequest, "title must be 1-200 characters")
		return false
	}
	return true
}

// pathID parses the {id} path value as a positive integer task ID. On failure
// it writes the error response and returns false.
func pathID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id < 1 {
		writeErr(w, http.StatusBadRequest, "invalid task id")
		return 0, false
	}
	return id, true
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		slog.Error("write response", "err", err)
	}
}

func writeErr(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]string{"error": msg})
}
