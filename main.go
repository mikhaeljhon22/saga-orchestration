package main

import (
	"log"
	"net/http"
	"orchestration/client"
	"orchestration/handler"
	orchestrator "orchestration/orchestration"
)

func main() {
	payment := client.NewPaymentClient("http://localhost:8001")
	inventory := client.NewInventoryClient("http://localhost:8002")
	shipping := client.NewShippingClient("http://localhost:8003")

	orderOrchestrator := orchestrator.NewOrderOrchestrator(
		payment,
		inventory,
		shipping,
	)

	handler := handler.NewOrderHandler(orderOrchestrator)

	http.HandleFunc("/orders", handler.Create)

	log.Println("Server running on :8000")
	log.Fatal(http.ListenAndServe(":8000", nil))
}
