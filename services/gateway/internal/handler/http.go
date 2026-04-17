package handler

import (
	"net/http"

	"plazaco/pkg/httpx"
	"plazaco/services/gateway/internal/config"
	"plazaco/services/gateway/internal/proxy"
	"plazaco/services/gateway/internal/swagger"
)

type HTTP struct {
	cfg config.Config
	mux *http.ServeMux
}

func NewHTTP(cfg config.Config) *HTTP {
	h := &HTTP{cfg: cfg, mux: http.NewServeMux()}
	h.routes()
	return h
}

func (h *HTTP) Handler() http.Handler {
	return h.mux
}

func (h *HTTP) routes() {
	swagger.Register(h.mux)

	h.mux.HandleFunc("GET /health", h.health)

	catalog := http.StripPrefix("/api/v1/catalog", proxy.Forward(h.cfg.CatalogURL))
	users := http.StripPrefix("/api/v1/users", proxy.Forward(h.cfg.UsersURL))
	orders := http.StripPrefix("/api/v1/orders", proxy.Forward(h.cfg.OrdersURL))

	h.mux.Handle("/api/v1/catalog/", catalog)
	h.mux.Handle("/api/v1/users/", users)
	h.mux.Handle("/api/v1/orders/", orders)
}

func (h *HTTP) health(w http.ResponseWriter, r *http.Request) {
	httpx.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok", "service": "gateway"})
}
