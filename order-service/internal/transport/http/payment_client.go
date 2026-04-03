package http

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"order-service/internal/usecase"
)

type PaymentHTTPClient struct {
	client  *http.Client
	baseURL string
}

func NewPaymentHTTPClient(client *http.Client, baseURL string) *PaymentHTTPClient {
	return &PaymentHTTPClient{client: client, baseURL: baseURL}
}

type paymentRequest struct {
	OrderID string `json:"order_id"`
	Amount  int64  `json:"amount"`
}

type paymentResponse struct {
	TransactionID string `json:"transaction_id"`
	Status        string `json:"status"`
	Message       string `json:"message,omitempty"`
}

func (c *PaymentHTTPClient) Authorize(ctx context.Context, orderID string, amount int64) (string, string, error) {
	body, _ := json.Marshal(paymentRequest{OrderID: orderID, Amount: amount})

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/payments", bytes.NewReader(body))
	if err != nil {
		return "", "", usecase.ErrPaymentUnavailable
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.client.Do(req)
	if err != nil {
		return "", "", usecase.ErrPaymentUnavailable
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		return "", "", fmt.Errorf("payment service returned status %d", resp.StatusCode)
	}

	var pr paymentResponse
	if err := json.NewDecoder(resp.Body).Decode(&pr); err != nil {
		return "", "", err
	}

	return pr.TransactionID, pr.Status, nil
}
