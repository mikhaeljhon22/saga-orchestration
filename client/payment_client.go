// client/payment_client.go
package client

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"
)

type PaymentClient struct {
	baseURL string
}

func NewPaymentClient(url string) *PaymentClient {
	return &PaymentClient{baseURL: url}
}

func (c *PaymentClient) Charge(ctx context.Context, orderID string, amount any) error {
	// Simulasi charge
	fmt.Println("Charging payment for order:", orderID, "amount:", amount)
	return nil
}

// Compensating transaction: Refund
func (c *PaymentClient) Refund(ctx context.Context, orderID string) error {
	fmt.Println("Refunding payment for order:", orderID)

	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/refund?orderID="+orderID, nil)
	client := &http.Client{Timeout: 3 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return errors.New("refund failed")
	}
	return nil
}
