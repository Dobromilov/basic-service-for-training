package handler

import (
	"basic-service-for-training/internal/models"
	"basic-service-for-training/internal/service"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
)

type LikeHandler struct {
	likeService *service.LikeService
}

func NewLikeHandler(likeService *service.LikeService) *LikeHandler {
	return &LikeHandler{
		likeService: likeService,
	}
}

func (h *LikeHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/health", h.HealthCheck)
	mux.HandleFunc("/api/likes", h.HandleLikes)
	mux.HandleFunc("/api/likes/", h.HandleLikeByID)
	mux.HandleFunc("/graphql", h.HandleGraphQL)
}

func (h *LikeHandler) HealthCheck(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *LikeHandler) HandleLikes(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		h.GetAllLikes(w, r)
	case http.MethodPost:
		h.CreateLike(w, r)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func (h *LikeHandler) HandleLikeByID(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/api/likes/")
	id, err := strconv.Atoi(path)
	if err != nil {
		http.Error(w, "Invalid like ID", http.StatusBadRequest)
		return
	}

	switch r.Method {
	case http.MethodGet:
		h.GetLikeByID(w, r, id)
	case http.MethodPut:
		h.UpdateLike(w, r, id)
	case http.MethodDelete:
		h.DeleteLike(w, r, id)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func (h *LikeHandler) GetAllLikes(w http.ResponseWriter, r *http.Request) {
	likes := h.likeService.GetAll()
	writeJSON(w, http.StatusOK, likes)
}

func (h *LikeHandler) GetLikeByID(w http.ResponseWriter, r *http.Request, id int) {
	like, err := h.likeService.GetByID(id)
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "like not found"})
		return
	}
	writeJSON(w, http.StatusOK, like)
}

func (h *LikeHandler) CreateLike(w http.ResponseWriter, r *http.Request) {
	var req models.Like
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}

	createdLike, err := h.likeService.Create(req)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusCreated, createdLike)
}

func (h *LikeHandler) UpdateLike(w http.ResponseWriter, r *http.Request, id int) {
	var req models.Like
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}

	updatedLike, err := h.likeService.Update(id, req)
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "like not found"})
		return
	}
	writeJSON(w, http.StatusOK, updatedLike)
}

func (h *LikeHandler) DeleteLike(w http.ResponseWriter, r *http.Request, id int) {
	if err := h.likeService.Delete(id); err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "like not found"})
		return
	}
	writeJSON(w, http.StatusNoContent, nil)
}

type graphQLRequest struct {
	Query     string                 `json:"query"`
	Variables map[string]interface{} `json:"variables"`
}

func (h *LikeHandler) HandleGraphQL(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req graphQLRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid graphql request"})
		return
	}

	query := strings.ToLower(req.Query)
	if strings.Contains(query, "mutation") && strings.Contains(query, "createlike") {
		user, target := getCreateLikeInput(req)
		createdLike, err := h.likeService.Create(models.Like{
			User:   user,
			Target: target,
		})
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]interface{}{
				"errors": []map[string]string{{"message": err.Error()}},
			})
			return
		}

		writeJSON(w, http.StatusOK, map[string]interface{}{
			"data": map[string]interface{}{
				"createLike": createdLike,
			},
		})
		return
	}

	if strings.Contains(query, "likes") {
		writeJSON(w, http.StatusOK, map[string]interface{}{
			"data": map[string]interface{}{
				"likes": h.likeService.GetAll(),
			},
		})
		return
	}

	writeJSON(w, http.StatusBadRequest, map[string]interface{}{
		"errors": []map[string]string{{"message": "unsupported graphql operation"}},
	})
}

func getCreateLikeInput(req graphQLRequest) (string, string) {
	user, _ := req.Variables["user"].(string)
	target, _ := req.Variables["target"].(string)

	if user == "" {
		user = extractArg(req.Query, "user")
	}
	if target == "" {
		target = extractArg(req.Query, "target")
	}

	return user, target
}

func extractArg(query, name string) string {
	key := name + ":"
	i := strings.Index(query, key)
	if i == -1 {
		return ""
	}

	rest := query[i+len(key):]
	start := strings.Index(rest, "\"")
	if start == -1 {
		return ""
	}
	rest = rest[start+1:]
	end := strings.Index(rest, "\"")
	if end == -1 {
		return ""
	}
	return rest[:end]
}

func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	if data == nil {
		w.WriteHeader(status)
		return
	}
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}
