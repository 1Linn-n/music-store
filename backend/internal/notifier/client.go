// Package notifier — HTTP-клиент к fcm-mock для отправки push-уведомлений.
// Все вызовы fire-and-forget (в goroutine с коротким timeout).
package notifier

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog/log"
)

// FCM payload максимально похож на формат Firebase Cloud Messaging.
// Различие: token — это либо "user:<uuid>", либо "role:<role>".
type Payload struct {
	Token        string            `json:"token"`
	Notification Notification      `json:"notification"`
	Data         map[string]string `json:"data,omitempty"`
}

type Notification struct {
	Title string `json:"title"`
	Body  string `json:"body"`
}

type Client struct {
	baseURL string
	hc      *http.Client
}

func New(baseURL string) *Client {
	return &Client{
		baseURL: strings.TrimRight(baseURL, "/"),
		hc:      &http.Client{Timeout: 2 * time.Second},
	}
}

// SendAsync отправляет сообщение в fcm-mock в goroutine. Ошибки только логируются.
func (c *Client) SendAsync(parent context.Context, p Payload) {
	if c == nil || c.baseURL == "" {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.WithoutCancel(parent), 3*time.Second)
		defer cancel()
		if err := c.send(ctx, p); err != nil {
			log.Warn().Err(err).Str("token", p.Token).Msg("fcm-mock send failed")
		}
	}()
}

func (c *Client) send(ctx context.Context, p Payload) error {
	body, err := json.Marshal(p)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		c.baseURL+"/v1/messages/send", bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.hc.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return errUnexpectedStatus(resp.StatusCode)
	}
	return nil
}

// Удобные хелперы для построения payload.

func ToUser(userID uuid.UUID, title, body string, data map[string]string) Payload {
	return Payload{
		Token:        "user:" + userID.String(),
		Notification: Notification{Title: title, Body: body},
		Data:         data,
	}
}

func ToRole(role, title, body string, data map[string]string) Payload {
	return Payload{
		Token:        "role:" + role,
		Notification: Notification{Title: title, Body: body},
		Data:         data,
	}
}

type errHTTP int

func (e errHTTP) Error() string       { return "fcm-mock: unexpected status" }
func errUnexpectedStatus(c int) error { return errHTTP(c) }
