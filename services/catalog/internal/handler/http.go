package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"plazaco/pkg/httpx"
	"plazaco/services/catalog/internal/domain"
	"plazaco/services/catalog/internal/repository"
	"plazaco/services/catalog/internal/service"
)

type HTTP struct {
	svc *service.CatalogService
	mux *http.ServeMux
}

func NewHTTP(svc *service.CatalogService) *HTTP {
	h := &HTTP{svc: svc, mux: http.NewServeMux()}
	h.routes()
	return h
}

func (h *HTTP) Handler() http.Handler {
	return h.mux
}

func (h *HTTP) routes() {
	h.mux.HandleFunc("GET /health", h.health)
	h.mux.HandleFunc("GET /products", h.listProducts)
	h.mux.HandleFunc("POST /products", h.createProduct)
	h.mux.HandleFunc("GET /products/", h.getProduct)
}

func (h *HTTP) health(w http.ResponseWriter, r *http.Request) {
	httpx.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok", "service": "catalog"})
}

func (h *HTTP) listProducts(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	items, err := h.svc.ListProducts(r.Context(), limit, offset)
	if err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if items == nil {
		items = []domain.Product{}
	}
	httpx.WriteJSON(w, http.StatusOK, items)
}

func (h *HTTP) createProduct(w http.ResponseWriter, r *http.Request) {
	var in domain.CreateProductInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "invalid json body")
		return
	}
	p, err := h.svc.CreateProduct(r.Context(), in)
	if err != nil {
		httpx.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, p)
}

func (h *HTTP) getProduct(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Path[len("/products/"):]
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || id <= 0 {
		httpx.WriteError(w, http.StatusBadRequest, "invalid product id")
		return
	}
	p, err := h.svc.GetProduct(r.Context(), id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			httpx.WriteError(w, http.StatusNotFound, "product not found")
			return
		}
		httpx.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	httpx.WriteJSON(w, http.StatusOK, p)
}
