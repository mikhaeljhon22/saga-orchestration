package main

import (
	"log"
	"net/http"
)

func main() {
	http.HandleFunc("/create", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("shipping created"))
	})

	log.Println("Shipping service running on :8003")
	log.Fatal(http.ListenAndServe(":8003", nil))
}
