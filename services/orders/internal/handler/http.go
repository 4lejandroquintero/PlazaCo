package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"plazaco/pkg/httpx"
	"plazaco/services/orders/internal/domain"
	"plazaco/services/orders/internal/repository"
	"plazaco/services/orders/internal/service"
)

type HTTP struct {
	svc *service.OrderService
	mux *http.ServeMux
}

func NewHTTP(svc *service.OrderService) *HTTP {
	h := &HTTP{svc: svc, mux: http.NewServeMux()}
	h.routes()
	return h
}

func (h *HTTP) Handler() http.Handler {
	return h.mux
}

func (h *HTTP) routes() {
	h.mux.HandleFunc("GET /health", h.health)
	h.mux.HandleFunc("POST /orders", h.placeOrder)
	h.mux.HandleFunc("GET /orders/", h.getOrder)
}

func (h *HTTP) health(w http.ResponseWriter, r *http.Request) {
	httpx.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok", "service": "orders"})
}

func (h *HTTP) placeOrder(w http.ResponseWriter, r *http.Request) {
	var in domain.CreateOrderInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "invalid json body")
		return
	}
	o, err := h.svc.PlaceOrder(r.Context(), in)
	if err != nil {
		httpx.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, o)
}

func (h *HTTP) getOrder(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Path[len("/orders/"):]
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || id <= 0 {
		httpx.WriteError(w, http.StatusBadRequest, "invalid order id")
		return
	}
	o, err := h.svc.GetOrder(r.Context(), id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			httpx.WriteError(w, http.StatusNotFound, "order not found")
			return
		}
		httpx.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	httpx.WriteJSON(w, http.StatusOK, o)
}
