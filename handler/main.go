// handler/order_handler.go
package handler

import (
	"encoding/json"
	"net/http"
	"orchestration/model"
	orchestrator "orchestration/orchestration"
)

type OrderHandler struct {
	orchestrator *orchestrator.OrderOrchestrator
}

func NewOrderHandler(o *orchestrator.OrderOrchestrator) *OrderHandler {
	return &OrderHandler{orchestrator: o}
}

func (h *OrderHandler) Create(w http.ResponseWriter, r *http.Request) {
	var order model.Order
	if err := json.NewDecoder(r.Body).Decode(&order); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	state, err := h.orchestrator.CreateOrder(order)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(state)
}
