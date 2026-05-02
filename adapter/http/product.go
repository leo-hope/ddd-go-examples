// Package httphandler implements the HTTP adapter layer, translating HTTP
// requests into application commands and JSON-serialising the results.
package httphandler

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"

	appproduct "github.com/leo-hope/ddd-go-examples/application/product"
)

// ProductHandler wires the product application service to HTTP routes.
type ProductHandler struct {
	svc *appproduct.ProductAppService
}

func NewProductHandler(svc *appproduct.ProductAppService) *ProductHandler {
	return &ProductHandler{svc: svc}
}

// RegisterRoutes registers all product endpoints on the given mux.
func (h *ProductHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /product/create", h.createProduct)
	mux.HandleFunc("POST /product/update", h.updateProduct)
	mux.HandleFunc("GET /product/get", h.getProduct)
	mux.HandleFunc("GET /product/query", h.queryProducts)
	mux.HandleFunc("POST /product/activate", h.activateProduct)
	mux.HandleFunc("POST /product/deactivate", h.deactivateProduct)
	mux.HandleFunc("POST /product/delete", h.deleteProduct)
}

func (h *ProductHandler) createProduct(w http.ResponseWriter, r *http.Request) {
	var cmd appproduct.CreateProductCommand
	if err := json.NewDecoder(r.Body).Decode(&cmd); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	result, err := h.svc.CreateProduct(r.Context(), &cmd)
	writeResult(w, result, err)
}

func (h *ProductHandler) updateProduct(w http.ResponseWriter, r *http.Request) {
	var cmd appproduct.UpdateProductCommand
	if err := json.NewDecoder(r.Body).Decode(&cmd); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	result, err := h.svc.UpdateProduct(r.Context(), &cmd)
	writeResult(w, result, err)
}

func (h *ProductHandler) getProduct(w http.ResponseWriter, r *http.Request) {
	cmd := appproduct.GetProductCommand{ProductID: r.URL.Query().Get("productId")}
	result, err := h.svc.GetProduct(r.Context(), &cmd)
	writeResult(w, result, err)
}

func (h *ProductHandler) queryProducts(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	pageNum, _ := strconv.Atoi(q.Get("pageNum"))
	pageSize, _ := strconv.Atoi(q.Get("pageSize"))
	cmd := &appproduct.QueryProductCommand{
		ProductID: q.Get("productId"),
		Name:      q.Get("name"),
	}
	cmd.PageNum = pageNum
	cmd.PageSize = pageSize
	result, err := h.svc.QueryProducts(r.Context(), cmd)
	writeResult(w, result, err)
}

func (h *ProductHandler) activateProduct(w http.ResponseWriter, r *http.Request) {
	cmd := appproduct.ActivateProductCommand{
		ProductID: r.URL.Query().Get("productId"),
		Operator:  r.URL.Query().Get("operator"),
	}
	result, err := h.svc.ActivateProduct(r.Context(), &cmd)
	writeResult(w, result, err)
}

func (h *ProductHandler) deactivateProduct(w http.ResponseWriter, r *http.Request) {
	cmd := appproduct.DeactivateProductCommand{
		ProductID: r.URL.Query().Get("productId"),
		Operator:  r.URL.Query().Get("operator"),
	}
	result, err := h.svc.DeactivateProduct(r.Context(), &cmd)
	writeResult(w, result, err)
}

func (h *ProductHandler) deleteProduct(w http.ResponseWriter, r *http.Request) {
	cmd := appproduct.RemoveProductCommand{
		ProductID: r.URL.Query().Get("productId"),
		Operator:  r.URL.Query().Get("operator"),
	}
	result, err := h.svc.RemoveProduct(r.Context(), &cmd)
	writeResult(w, result, err)
}

// ── helpers ───────────────────────────────────────────────────────────────────

func writeResult(w http.ResponseWriter, result any, err error) {
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

// Ensure unused import is referenced (context is used in handler signatures via r.Context()).
var _ context.Context
