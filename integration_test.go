package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/croco-br/factory-demo/internal/store"
)

// TestTaskLifecycle drives the real HTTP server end to end: create, list,
// get, update, delete. This is the seed integration test.
func TestTaskLifecycle(t *testing.T) {
	srv := httptest.NewServer(routes(store.New()))
	t.Cleanup(srv.Close)
	client := srv.Client()

	// create
	res, err := client.Post(srv.URL+"/tasks", "application/json",
		bytes.NewBufferString(`{"title":"integration task"}`))
	if err != nil {
		t.Fatalf("POST /tasks: %v", err)
	}
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("POST /tasks: want 201, got %d", res.StatusCode)
	}
	var created store.Task
	mustDecode(t, res, &created)

	// list contains it
	res, err = client.Get(srv.URL + "/tasks")
	if err != nil {
		t.Fatalf("GET /tasks: %v", err)
	}
	var tasks []store.Task
	mustDecode(t, res, &tasks)
	if len(tasks) != 1 || tasks[0].ID != created.ID {
		t.Fatalf("GET /tasks: want [%+v], got %+v", created, tasks)
	}

	// get by id
	res, err = client.Get(fmt.Sprintf("%s/tasks/%d", srv.URL, created.ID))
	if err != nil {
		t.Fatalf("GET /tasks/%d: %v", created.ID, err)
	}
	var got store.Task
	mustDecode(t, res, &got)
	if got.Title != "integration task" {
		t.Errorf("GET by id: unexpected task %+v", got)
	}

	// update marks done
	body, _ := json.Marshal(map[string]any{"title": "integration task", "done": true})
	req, err := http.NewRequest(http.MethodPut, srv.URL+"/tasks/1", bytes.NewReader(body))
	if err != nil {
		t.Fatalf("PUT request: %v", err)
	}
	res, err = client.Do(req)
	if err != nil {
		t.Fatalf("PUT /tasks/1: %v", err)
	}
	if res.StatusCode != http.StatusOK {
		t.Fatalf("PUT /tasks/1: want 200, got %d", res.StatusCode)
	}
	var updated store.Task
	mustDecode(t, res, &updated)
	if !updated.Done {
		t.Errorf("PUT: want done=true, got %+v", updated)
	}

	// delete clears it
	req, err = http.NewRequest(http.MethodDelete, srv.URL+"/tasks/1", nil)
	if err != nil {
		t.Fatalf("DELETE request: %v", err)
	}
	res, err = client.Do(req)
	if err != nil {
		t.Fatalf("DELETE /tasks/1: %v", err)
	}
	if res.StatusCode != http.StatusNoContent {
		t.Fatalf("DELETE /tasks/1: want 204, got %d", res.StatusCode)
	}

	// gone
	res, err = client.Get(srv.URL + "/tasks/1")
	if err != nil {
		t.Fatalf("GET after delete: %v", err)
	}
	if res.StatusCode != http.StatusNotFound {
		t.Errorf("GET after delete: want 404, got %d", res.StatusCode)
	}
	_, _ = io.Copy(io.Discard, res.Body)
}

func mustDecode(t *testing.T, res *http.Response, dst any) {
	t.Helper()
	defer res.Body.Close()
	if err := json.NewDecoder(res.Body).Decode(dst); err != nil {
		t.Fatalf("decode response: %v", err)
	}
}
