package handler

import (
	"basic-service-for-training/internal/models"
	"basic-service-for-training/internal/service"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

type Handler struct {
	service *service.TicketService
}

func NewHandler(service *service.TicketService) *Handler {
	return &Handler{service: service}
}

func (h *Handler) InitRoutes() http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Route("/api/v1/tickets", func(r chi.Router) {
		r.Post("/", h.CreateTicket)
		r.Get("/", h.ListTickets)
		r.Route("/{id}", func(r chi.Router) {
			r.Get("/", h.GetTicket)
			r.Patch("/status", h.UpdateTicketStatus)
			r.Delete("/", h.DeleteTicket)
		})
	})

	return r
}

func (h *Handler) CreateTicket(w http.ResponseWriter, r *http.Request) {
	var ticket models.Ticket

	if err := json.NewDecoder(r.Body).Decode(&ticket); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}
	defer r.Body.Close()

	created, err := h.service.CreateTicketSaga(ticket)
	if err != nil {
		respondWithError(w, http.StatusConflict, err.Error())
		return
	}
	respondWithJSON(w, http.StatusCreated, created)
}

func (h *Handler) ListTickets(w http.ResponseWriter, r *http.Request) {
	statusFilter := r.URL.Query().Get("status")

	tickets := h.service.GetAll()

	if statusFilter != "" {
		filtered := make([]models.Ticket, 0)
		for _, ticket := range tickets {
			if string(ticket.Status) == statusFilter {
				filtered = append(filtered, ticket)
			}
		}
		tickets = filtered
	}

	respondWithJSON(w, http.StatusOK, tickets)
}

func (h *Handler) GetTicket(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid ID format")
		return
	}

	ticket, err := h.service.GetByID(id)
	if err != nil {
		respondWithError(w, http.StatusNotFound, "Ticket not found")
		return
	}

	respondWithJSON(w, http.StatusOK, ticket)
}

func (h *Handler) UpdateTicketStatus(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid ID format")
		return
	}

	var request struct {
		Status models.Status `json:"status"`
	}

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}

	ticket, err := h.service.UpdateStatus(id, request.Status)
	if err != nil {
		respondWithError(w, http.StatusNotFound, err.Error())
		return
	}

	respondWithJSON(w, http.StatusOK, ticket)
}

func (h *Handler) DeleteTicket(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid ID format")
		return
	}

	if err := h.service.Delete(id); err != nil {
		respondWithError(w, http.StatusNotFound, err.Error())
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func respondWithError(w http.ResponseWriter, code int, message string) {
	respondWithJSON(w, code, map[string]string{"error": message})
}

func respondWithJSON(w http.ResponseWriter, code int, payload interface{}) {
	response, _ := json.Marshal(payload)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	w.Write(response)
}
