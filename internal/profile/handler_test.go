package profile

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCreateAndListProfiles(t *testing.T) {
	mux := http.NewServeMux()
	NewHandler(NewStore()).RegisterRoutes(mux)

	create := httptest.NewRecorder()
	mux.ServeHTTP(create, httptest.NewRequest(http.MethodPost, "/api/profiles",
		bytes.NewBufferString(`{"name":"Ivan","phone":"+7-999-100-20-30"}`)))
	if create.Code != http.StatusCreated {
		t.Fatalf("expected status 201, got %d", create.Code)
	}

	list := httptest.NewRecorder()
	mux.ServeHTTP(list, httptest.NewRequest(http.MethodGet, "/api/profiles", nil))

	var profiles []Profile
	if err := json.NewDecoder(list.Body).Decode(&profiles); err != nil {
		t.Fatalf("decode profiles: %v", err)
	}
	if len(profiles) != 1 || profiles[0].Phone != "+7-999-100-20-30" {
		t.Fatalf("unexpected profiles: %+v", profiles)
	}
}

func TestCreateRejectsEmptyName(t *testing.T) {
	mux := http.NewServeMux()
	NewHandler(NewStore()).RegisterRoutes(mux)

	response := httptest.NewRecorder()
	mux.ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/api/profiles",
		bytes.NewBufferString(`{"name":"","phone":"123"}`)))
	if response.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", response.Code)
	}
}
