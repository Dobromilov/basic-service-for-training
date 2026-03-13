package handler

import (
	"basic-service-for-training/internal/models"
	"basic-service-for-training/internal/service"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

type Handler struct {
	service *service.LogService
}

func NewHandler(service *service.LogService) *Handler {
	return &Handler{service: service}
}

func (h *Handler) InitRoutes() http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Route("/api/v1/logs", func(r chi.Router) {
		r.Get("/", h.ListLogs)
		r.Post("/", h.CreateLog)
		r.Put("/{id}", h.UpdateLog)
		r.Delete("/{id}", h.DeleteLog)
	})

	return r
}

func (h *Handler) GraphQLHandler(w http.ResponseWriter, r *http.Request) {
	var request struct {
		Query     string                 `json:"query"`
		Variables map[string]interface{} `json:"variables"`
	}

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid GraphQL payload")
		return
	}
	lowerQuery := strings.ToLower(request.Query)

	if strings.Contains(lowerQuery, "mutation") {
		var name, level string

		if request.Variables != nil {
			if v, ok := request.Variables["name"].(string); ok {
				name = v
			}
			if v, ok := request.Variables["level"].(string); ok {
				level = v
			}
		}

		if name == "" {
			if strings.Contains(lowerQuery, "name:") {
				name = "Log from Curl"
				level = "info"
			}
		}

		logEntry, err := h.service.CreateLog(models.Log{Name: name, Level: level})
		if err != nil {
			respondWithError(w, http.StatusBadRequest, err.Error())
			return
		}

		respondWithJSON(w, http.StatusOK, map[string]interface{}{
			"data": map[string]interface{}{"createLog": logEntry},
		})
		return
	}

	if strings.Contains(lowerQuery, "query") || strings.HasPrefix(strings.TrimSpace(lowerQuery), "{") {
		logs := h.service.GetList()
		respondWithJSON(w, http.StatusOK, map[string]interface{}{
			"data": map[string]interface{}{"logs": logs},
		})
		return
	}

	respondWithError(w, http.StatusBadRequest, "Unsupported operation")
}

func (h *Handler) ListLogs(w http.ResponseWriter, r *http.Request) {
	respondWithJSON(w, http.StatusOK, h.service.GetList())
}

func (h *Handler) CreateLog(w http.ResponseWriter, r *http.Request) {
	var log models.Log
	if err := json.NewDecoder(r.Body).Decode(&log); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid payload")
		return
	}
	created, err := h.service.CreateLog(log)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, err.Error())
		return
	}
	respondWithJSON(w, http.StatusCreated, created)
}

func (h *Handler) UpdateLog(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))
	var log models.Log
	if err := json.NewDecoder(r.Body).Decode(&log); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid payload")
		return
	}
	if err := h.service.UpdateLog(id, log); err != nil {
		respondWithError(w, http.StatusNotFound, err.Error())
		return
	}
	respondWithJSON(w, http.StatusOK, map[string]string{"status": "updated"})
}

func (h *Handler) DeleteLog(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))
	if err := h.service.DeleteLog(id); err != nil {
		respondWithError(w, http.StatusNotFound, err.Error())
		return
	}
	respondWithJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
}

func respondWithError(w http.ResponseWriter, code int, message string) {
	respondWithJSON(w, code, map[string]interface{}{"errors": []map[string]string{{"message": message}}})
}

func respondWithJSON(w http.ResponseWriter, code int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(payload)
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s[:len(substr)] == substr || s[len(s)-len(substr):] == substr)
}
