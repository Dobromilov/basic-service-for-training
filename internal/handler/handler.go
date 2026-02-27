package handler

import (
	"basic-service-for-training/internal/models"
	"basic-service-for-training/internal/repository"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

type Handler struct {
	repo *repository.MemoryRepo
}

func NewHandler(repo *repository.MemoryRepo) *Handler {
	return &Handler{repo: repo}
}

func (h *Handler) InitRoutes() http.Handler {
	r := chi.NewRouter()

	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Route("/reviews", func(r chi.Router) {
		r.Post("/", h.CreateReview)
		r.Get("/", h.ListReviews)
		r.Route("/{id}", func(r chi.Router) {
			r.Get("/", h.GetReview)
			r.Delete("/", h.DeleteReview)
		})
	})

	return r
}

func (h *Handler) CreateReview(w http.ResponseWriter, r *http.Request) {
	var rev models.Review

	if err := json.NewDecoder(r.Body).Decode(&rev); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	h.repo.Create(rev)

	w.WriteHeader(http.StatusCreated)
	w.Write([]byte("Review created"))
}

func (h *Handler) ListReviews(w http.ResponseWriter, r *http.Request) {
	var rev = h.repo.GetAll()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(rev)
}

func (h *Handler) GetReview(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		http.Error(w, "Invalid ID format", http.StatusBadRequest)
		return
	}

	rev, err := h.repo.GetByID(id)
	if err != nil {
		http.Error(w, "Review not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(rev)
}

func (h *Handler) DeleteReview(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		http.Error(w, "Invalid ID format", http.StatusBadRequest)
		return
	}

	h.repo.Delete(id)

	w.WriteHeader(http.StatusNoContent)
}
