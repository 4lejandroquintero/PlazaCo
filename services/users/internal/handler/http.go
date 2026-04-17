package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"plazaco/pkg/httpx"
	"plazaco/services/users/internal/domain"
	"plazaco/services/users/internal/repository"
	"plazaco/services/users/internal/service"
)

type HTTP struct {
	svc *service.UserService
	mux *http.ServeMux
}

func NewHTTP(svc *service.UserService) *HTTP {
	h := &HTTP{svc: svc, mux: http.NewServeMux()}
	h.routes()
	return h
}

func (h *HTTP) Handler() http.Handler {
	return h.mux
}

func (h *HTTP) routes() {
	h.mux.HandleFunc("GET /health", h.health)
	h.mux.HandleFunc("POST /users", h.register)
	h.mux.HandleFunc("GET /users/", h.getUser)
}

func (h *HTTP) health(w http.ResponseWriter, r *http.Request) {
	httpx.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok", "service": "users"})
}

func (h *HTTP) register(w http.ResponseWriter, r *http.Request) {
	var in domain.RegisterInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "invalid json body")
		return
	}
	u, err := h.svc.Register(r.Context(), in)
	if err != nil {
		if errors.Is(err, repository.ErrEmailTaken) {
			httpx.WriteError(w, http.StatusConflict, err.Error())
			return
		}
		httpx.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, u)
}

func (h *HTTP) getUser(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Path[len("/users/"):]
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || id <= 0 {
		httpx.WriteError(w, http.StatusBadRequest, "invalid user id")
		return
	}
	u, err := h.svc.GetUser(r.Context(), id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			httpx.WriteError(w, http.StatusNotFound, "user not found")
			return
		}
		httpx.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	httpx.WriteJSON(w, http.StatusOK, u)
}
