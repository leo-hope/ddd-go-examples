package httphandler

import (
	"encoding/json"
	"net/http"

	apporder "github.com/leo-hope/ddd-go-examples/application/order"
)

// OrderHandler wires the order application service to HTTP routes.
type OrderHandler struct {
	svc *apporder.OrderAppService
}

func NewOrderHandler(svc *apporder.OrderAppService) *OrderHandler {
	return &OrderHandler{svc: svc}
}

// RegisterRoutes registers all order endpoints on the given mux.
func (h *OrderHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /order/create", h.createOrder)
	mux.HandleFunc("POST /order/pay", h.orderPay)
}

func (h *OrderHandler) createOrder(w http.ResponseWriter, r *http.Request) {
	var cmd apporder.CreateOrderCommand
	if err := json.NewDecoder(r.Body).Decode(&cmd); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	result, err := h.svc.CreateOrder(r.Context(), &cmd)
	writeResult(w, result, err)
}

func (h *OrderHandler) orderPay(w http.ResponseWriter, r *http.Request) {
	var cmd apporder.OrderPayCommand
	if err := json.NewDecoder(r.Body).Decode(&cmd); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	result, err := h.svc.OrderPay(r.Context(), &cmd)
	writeResult(w, result, err)
}
