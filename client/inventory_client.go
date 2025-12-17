// client/inventory_client.go
package client

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"
)

type InventoryClient struct {
	baseURL string
}

func NewInventoryClient(url string) *InventoryClient {
	return &InventoryClient{baseURL: url}
}

func (c *InventoryClient) Reserve(ctx context.Context, orderID string, items []string) error {
	fmt.Println("Reserving inventory for order:", orderID)
	// Simulasi reservasi
	return nil
}

// Compensating transaction: Release
func (c *InventoryClient) Release(ctx context.Context, orderID string) error {
	fmt.Println("Releasing inventory for order:", orderID)

	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/release?orderID="+orderID, nil)
	client := &http.Client{Timeout: 3 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return errors.New("inventory release failed")
	}
	return nil
}
