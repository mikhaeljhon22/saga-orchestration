package main

import (
	"encoding/json"
	"log"
	"net/http"
)

var balance = 1000

type ChargeRequest struct {
	OrderID string `json:"order_id"`
	Amount  int    `json:"amount"`
}

func charge(w http.ResponseWriter, r *http.Request) {
	var req ChargeRequest
	json.NewDecoder(r.Body).Decode(&req)

	if balance < req.Amount {
		http.Error(w, "insufficient balance", http.StatusBadRequest)
		return
	}

	balance -= req.Amount
	log.Println("Charged:", req.Amount, "Balance:", balance)
	w.WriteHeader(http.StatusOK)
}

func refund(w http.ResponseWriter, r *http.Request) {
	var req ChargeRequest
	json.NewDecoder(r.Body).Decode(&req)

	balance += req.Amount
	log.Println("Refunded:", req.Amount, "Balance:", balance)
	w.WriteHeader(http.StatusOK)
}

func main() {
	http.HandleFunc("/charge", charge)
	http.HandleFunc("/refund", refund)

	log.Println("Payment service running on :8001")
	log.Fatal(http.ListenAndServe(":8001", nil))
}
