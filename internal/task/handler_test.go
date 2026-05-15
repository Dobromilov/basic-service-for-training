package task

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHandlerCreatesAndListsTasks(t *testing.T) {
	mux := http.NewServeMux()
	NewHandler(NewStore()).RegisterRoutes(mux)

	createBody := bytes.NewBufferString(`{"title":"Configure Docker cache","due":"2026-05-21"}`)
	createReq := httptest.NewRequest(http.MethodPost, "/api/tasks", createBody)
	createRec := httptest.NewRecorder()

	mux.ServeHTTP(createRec, createReq)

	if createRec.Code != http.StatusCreated {
		t.Fatalf("expected status 201, got %d: %s", createRec.Code, createRec.Body.String())
	}

	var created Task
	if err := json.NewDecoder(createRec.Body).Decode(&created); err != nil {
		t.Fatalf("decode created task: %v", err)
	}

	if created.ID == 0 || created.Title != "Configure Docker cache" {
		t.Fatalf("unexpected created task: %+v", created)
	}

	listReq := httptest.NewRequest(http.MethodGet, "/api/tasks", nil)
	listRec := httptest.NewRecorder()
	mux.ServeHTTP(listRec, listReq)

	if listRec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", listRec.Code)
	}

	var tasks []Task
	if err := json.NewDecoder(listRec.Body).Decode(&tasks); err != nil {
		t.Fatalf("decode task list: %v", err)
	}

	if len(tasks) != 1 || tasks[0].ID != created.ID {
		t.Fatalf("unexpected task list: %+v", tasks)
	}
}

func TestHandlerRejectsBadTask(t *testing.T) {
	mux := http.NewServeMux()
	NewHandler(NewStore()).RegisterRoutes(mux)

	req := httptest.NewRequest(http.MethodPost, "/api/tasks", bytes.NewBufferString(`{"title":""}`))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", rec.Code)
	}
}
