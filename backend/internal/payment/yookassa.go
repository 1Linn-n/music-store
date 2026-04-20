package payment

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// YooKassaClient — клиент к боевому YooKassa или к учебному mock-серверу.
// Mock принимает тот же формат запросов, аутентификация не требуется.
type YooKassaClient struct {
	baseURL   string
	shopID    string
	secretKey string
	http      *http.Client
}

func NewYooKassaClient(baseURL, shopID, secretKey string) *YooKassaClient {
	return &YooKassaClient{
		baseURL:   strings.TrimRight(baseURL, "/"),
		shopID:    shopID,
		secretKey: secretKey,
		http:      &http.Client{Timeout: 10 * time.Second},
	}
}

type YKAmount struct {
	Value    string `json:"value"`
	Currency string `json:"currency"`
}

type YKConfirmation struct {
	Type            string `json:"type"`
	ReturnURL       string `json:"return_url,omitempty"`
	ConfirmationURL string `json:"confirmation_url,omitempty"`
}

type YKCreateReq struct {
	Amount       YKAmount          `json:"amount"`
	Confirmation YKConfirmation    `json:"confirmation"`
	Capture      bool              `json:"capture"`
	Description  string            `json:"description"`
	Metadata     map[string]string `json:"metadata,omitempty"`
}

type YKPayment struct {
	ID           string         `json:"id"`
	Status       string         `json:"status"` // pending / succeeded / canceled
	Amount       YKAmount       `json:"amount"`
	Description  string         `json:"description"`
	Confirmation YKConfirmation `json:"confirmation"`
	Paid         bool           `json:"paid"`
	CreatedAt    time.Time      `json:"created_at"`
	Test         bool           `json:"test"`
}

// CreatePayment вызывает POST /v3/payments.
func (c *YooKassaClient) CreatePayment(ctx context.Context, req YKCreateReq, idempotenceKey string) (*YKPayment, []byte, error) {
	body, _ := json.Marshal(req)
	httpReq, err := http.NewRequestWithContext(ctx, "POST", c.baseURL+"/v3/payments", bytes.NewReader(body))
	if err != nil {
		return nil, nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Idempotence-Key", idempotenceKey)
	if c.shopID != "" {
		httpReq.SetBasicAuth(c.shopID, c.secretKey)
	}
	resp, err := c.http.Do(httpReq)
	if err != nil {
		return nil, nil, err
	}
	defer resp.Body.Close()
	raw := new(bytes.Buffer)
	_, _ = raw.ReadFrom(resp.Body)
	if resp.StatusCode >= 400 {
		return nil, raw.Bytes(), fmt.Errorf("yookassa create payment: %s: %s", resp.Status, raw.String())
	}
	var p YKPayment
	if err := json.Unmarshal(raw.Bytes(), &p); err != nil {
		return nil, raw.Bytes(), err
	}
	return &p, raw.Bytes(), nil
}

// GetPayment вызывает GET /v3/payments/:id.
func (c *YooKassaClient) GetPayment(ctx context.Context, id string) (*YKPayment, error) {
	httpReq, err := http.NewRequestWithContext(ctx, "GET", c.baseURL+"/v3/payments/"+id, nil)
	if err != nil {
		return nil, err
	}
	if c.shopID != "" {
		httpReq.SetBasicAuth(c.shopID, c.secretKey)
	}
	resp, err := c.http.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("yookassa get payment: %s", resp.Status)
	}
	var p YKPayment
	if err := json.NewDecoder(resp.Body).Decode(&p); err != nil {
		return nil, err
	}
	return &p, nil
}
