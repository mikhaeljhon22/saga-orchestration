package main

import (
	"encoding/json"
	"log"
	"net/http"
)

var stock = 5

type ReserveRequest struct {
	OrderID string `json:"order_id"`
	Qty     int    `json:"qty"`
}

func reserve(w http.ResponseWriter, r *http.Request) {
	var req ReserveRequest
	json.NewDecoder(r.Body).Decode(&req)

	// mengirim publish kafka dari req
	w.WriteHeader(http.StatusOK)
}

func release(w http.ResponseWriter, r *http.Request) {
	var req ReserveRequest
	json.NewDecoder(r.Body).Decode(&req)

	// ambil consume kafka
	w.WriteHeader(http.StatusOK)
}

func main() {
	http.HandleFunc("/reserve", reserve)
	http.HandleFunc("/release", release)

	log.Println("Inventory service running on :8002")
	log.Fatal(http.ListenAndServe(":8002", nil))
}
