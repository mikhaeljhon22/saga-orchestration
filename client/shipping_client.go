// client/shipping_client.go
package client

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"
)

type ShippingClient struct {
	baseURL string
}

func NewShippingClient(url string) *ShippingClient {
	return &ShippingClient{baseURL: url}
}

func (c *ShippingClient) Create(ctx context.Context, orderID string) error {
	fmt.Println("Creating shipping for order:", orderID)
	return fmt.Errorf("error")
}

func (c *ShippingClient) Cancel(ctx context.Context, orderID string) error {
	fmt.Println("Cancelling shipping for order:", orderID)

	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/cancel?orderID="+orderID, nil)
	client := &http.Client{Timeout: 3 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return errors.New("shipping cancel failed")
	}
	return nil
}
