package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/croco-br/factory-demo/internal/store"
)

// testMux returns a mux backed by a fresh store, so a test's requests share
// one server state.
func testMux() *http.ServeMux {
	return routes(store.New())
}

// do runs a request through mux and returns the response.
func do(mux *http.ServeMux, method, path, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

func decode[T any](t *testing.T, rec *httptest.ResponseRecorder) T {
	t.Helper()
	var v T
	if err := json.Unmarshal(rec.Body.Bytes(), &v); err != nil {
		t.Fatalf("decode %s: %v", rec.Body.String(), err)
	}
	return v
}

func TestHealthz(t *testing.T) {
	rec := do(testMux(), http.MethodGet, "/healthz", "")
	if rec.Code != http.StatusOK || rec.Body.String() != "ok\n" {
		t.Fatalf("want 200 ok, got %d %q", rec.Code, rec.Body.String())
	}
}

func TestMethodNotAllowed(t *testing.T) {
	rec := do(testMux(), http.MethodPost, "/healthz", "")
	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("want 405, got %d", rec.Code)
	}
}

func TestCreateTask(t *testing.T) {
	rec := do(testMux(), http.MethodPost, "/tasks", `{"title":"  ship it  "}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("want 201, got %d", rec.Code)
	}
	task := decode[store.Task](t, rec)
	if task.ID != 1 || task.Title != "ship it" || task.Done {
		t.Errorf("unexpected task %+v", task)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("want application/json, got %q", ct)
	}
}

func TestCreateTaskValidation(t *testing.T) {
	for name, body := range map[string]string{
		"empty title":  `{"title":"   "}`,
		"long title":   `{"title":"` + strings.Repeat("x", 201) + `"}`,
		"bad json":     `{"title":`,
		"empty body":   ``,
		"wrong type":   `{"title":42}`,
		"array body":   `[1,2,3]`,
		"nul in title": "{\"title\":\"a\x00b\"}",
	} {
		t.Run(name, func(t *testing.T) {
			rec := do(testMux(), http.MethodPost, "/tasks", body)
			if rec.Code != http.StatusBadRequest {
				t.Errorf("want 400, got %d", rec.Code)
			}
			if decode[map[string]string](t, rec)["error"] == "" {
				t.Error("want error message")
			}
		})
	}
}

func TestListTasks(t *testing.T) {
	mux := testMux()
	do(mux, http.MethodPost, "/tasks", `{"title":"a"}`)
	do(mux, http.MethodPost, "/tasks", `{"title":"b"}`)
	rec := do(mux, http.MethodGet, "/tasks", "")
	tasks := decode[[]store.Task](t, rec)
	if len(tasks) != 2 || tasks[0].Title != "a" || tasks[1].Title != "b" {
		t.Errorf("unexpected list %+v", tasks)
	}
}

func TestListEmpty(t *testing.T) {
	rec := do(testMux(), http.MethodGet, "/tasks", "")
	if tasks := decode[[]store.Task](t, rec); len(tasks) != 0 {
		t.Errorf("want empty list, got %+v", tasks)
	}
}

func TestGetTask(t *testing.T) {
	mux := testMux()
	do(mux, http.MethodPost, "/tasks", `{"title":"find me"}`)
	rec := do(mux, http.MethodGet, "/tasks/1", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("want 200, got %d", rec.Code)
	}
	if task := decode[store.Task](t, rec); task.Title != "find me" {
		t.Errorf("unexpected task %+v", task)
	}
}

func TestGetTaskNotFound(t *testing.T) {
	rec := do(testMux(), http.MethodGet, "/tasks/99", "")
	if rec.Code != http.StatusNotFound {
		t.Errorf("want 404, got %d", rec.Code)
	}
}

func TestBadTaskID(t *testing.T) {
	for _, path := range []string{"/tasks/abc", "/tasks/0", "/tasks/-1", "/tasks/99999999999999999999"} {
		t.Run(path, func(t *testing.T) {
			for _, method := range []string{http.MethodGet, http.MethodPut, http.MethodDelete} {
				rec := do(testMux(), method, path, `{}`)
				if rec.Code != http.StatusBadRequest {
					t.Errorf("%s %s: want 400, got %d", method, path, rec.Code)
				}
			}
		})
	}
}

func TestUpdateTask(t *testing.T) {
	mux := testMux()
	do(mux, http.MethodPost, "/tasks", `{"title":"before"}`)
	rec := do(mux, http.MethodPut, "/tasks/1", `{"title":"after","done":true}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("want 200, got %d", rec.Code)
	}
	task := decode[store.Task](t, rec)
	if task.Title != "after" || !task.Done {
		t.Errorf("unexpected task %+v", task)
	}
}

func TestUpdateTaskNotFound(t *testing.T) {
	rec := do(testMux(), http.MethodPut, "/tasks/99", `{"title":"x"}`)
	if rec.Code != http.StatusNotFound {
		t.Errorf("want 404, got %d", rec.Code)
	}
}

func TestUpdateTaskValidation(t *testing.T) {
	mux := testMux()
	do(mux, http.MethodPost, "/tasks", `{"title":"keep"}`)
	for name, body := range map[string]string{
		"empty title": `{"title":" "}`,
		"bad json":    `not json`,
	} {
		t.Run(name, func(t *testing.T) {
			if rec := do(mux, http.MethodPut, "/tasks/1", body); rec.Code != http.StatusBadRequest {
				t.Errorf("want 400, got %d", rec.Code)
			}
		})
	}
}

func TestDeleteTask(t *testing.T) {
	mux := testMux()
	do(mux, http.MethodPost, "/tasks", `{"title":"gone"}`)
	rec := do(mux, http.MethodDelete, "/tasks/1", "")
	if rec.Code != http.StatusNoContent {
		t.Fatalf("want 204, got %d", rec.Code)
	}
	if rec := do(mux, http.MethodGet, "/tasks/1", ""); rec.Code != http.StatusNotFound {
		t.Errorf("want 404 after delete, got %d", rec.Code)
	}
}

func TestDeleteTaskNotFound(t *testing.T) {
	if rec := do(testMux(), http.MethodDelete, "/tasks/99", ""); rec.Code != http.StatusNotFound {
		t.Errorf("want 404, got %d", rec.Code)
	}
}
