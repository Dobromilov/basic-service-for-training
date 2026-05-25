package task

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCreateAndListTasks(t *testing.T) {
	mux := http.NewServeMux()
	NewHandler(NewStore()).RegisterRoutes(mux)

	create := httptest.NewRecorder()
	mux.ServeHTTP(create, httptest.NewRequest(http.MethodPost, "/api/tasks",
		bytes.NewBufferString(`{"title":"Security audit","due":"2026-05-31"}`)))
	if create.Code != http.StatusCreated {
		t.Fatalf("expected status 201, got %d", create.Code)
	}

	list := httptest.NewRecorder()
	mux.ServeHTTP(list, httptest.NewRequest(http.MethodGet, "/api/tasks", nil))

	var tasks []Task
	if err := json.NewDecoder(list.Body).Decode(&tasks); err != nil {
		t.Fatalf("decode tasks: %v", err)
	}
	if len(tasks) != 1 || tasks[0].Due != "2026-05-31" {
		t.Fatalf("unexpected tasks: %+v", tasks)
	}
}

func TestCreateRejectsEmptyTitle(t *testing.T) {
	mux := http.NewServeMux()
	NewHandler(NewStore()).RegisterRoutes(mux)

	response := httptest.NewRecorder()
	mux.ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/api/tasks",
		bytes.NewBufferString(`{"title":"","due":"2026-05-31"}`)))
	if response.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", response.Code)
	}
}
