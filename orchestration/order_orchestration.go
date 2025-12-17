// orchestrator/order_orchestrator.go
package orchestrator

import (
	"context"
	"errors"
	"fmt"
	"time"

	"orchestration/client"
	"orchestration/model"
)

type OrderOrchestrator struct {
	payment   *client.PaymentClient
	inventory *client.InventoryClient
	shipping  *client.ShippingClient
}

type OrderState struct {
	PaymentStatus   string
	InventoryStatus string
	ShippingStatus  string
}

func NewOrderOrchestrator(
	payment *client.PaymentClient,
	inventory *client.InventoryClient,
	shipping *client.ShippingClient,
) *OrderOrchestrator {
	return &OrderOrchestrator{
		payment:   payment,
		inventory: inventory,
		shipping:  shipping,
	}
}

func (o *OrderOrchestrator) cancelPayment(ctx context.Context, orderID string) {
	fmt.Println("Compensating: refund payment for", orderID)
	_ = o.payment.Refund(ctx, orderID)
}

func (o *OrderOrchestrator) cancelInventory(ctx context.Context, orderID string) {
	fmt.Println("Compensating: release inventory for", orderID)
	_ = o.inventory.Release(ctx, orderID)
}

func (o *OrderOrchestrator) cancelShipping(ctx context.Context, orderID string) {
	fmt.Println("Compensating: cancel shipping for", orderID)
	_ = o.shipping.Cancel(ctx, orderID)
}

func (o *OrderOrchestrator) CreateOrder(order model.Order) (*OrderState, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	state := &OrderState{}

	if err := o.payment.Charge(ctx, order.ID, order.Amount); err != nil {
		state.PaymentStatus = "failed"
		return state, errors.New("order failed: payment error")
	}
	state.PaymentStatus = "charged"

	if err := o.inventory.Reserve(ctx, order.ID, order.Items); err != nil {
		state.InventoryStatus = "failed"
		if state.PaymentStatus == "charged" {
			o.cancelPayment(ctx, order.ID)
			state.PaymentStatus = "refunded"
		}
		return state, errors.New("order failed: inventory error")
	}
	state.InventoryStatus = "reserved"

	if err := o.shipping.Create(ctx, order.ID); err != nil {
		state.ShippingStatus = "failed"
		if state.InventoryStatus == "reserved" {
			o.cancelInventory(ctx, order.ID)
			state.InventoryStatus = "released"
		}
		if state.PaymentStatus == "charged" {
			o.cancelPayment(ctx, order.ID)
			state.PaymentStatus = "refunded"
		}
		return state, errors.New("order failed: shipping error")
	}
	state.ShippingStatus = "created"

	fmt.Println("Order berhasil dengan state:", state)
	return state, nil
}
