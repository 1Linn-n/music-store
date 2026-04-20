// YooKassa mock — имитация REST API платёжного шлюза YooKassa.
// Используется в разработке/учебных задачах вместо боевой ЮKassa.
//
// Поддерживает минимальный набор: создание платежа, получение состояния,
// ручное подтверждение через HTML-страницу, отправка webhook в payment-service.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog/log"
)

type amount struct {
	Value    string `json:"value"`
	Currency string `json:"currency"`
}

type confirmation struct {
	Type            string `json:"type"`
	ReturnURL       string `json:"return_url,omitempty"`
	ConfirmationURL string `json:"confirmation_url,omitempty"`
}

type payment struct {
	ID           string            `json:"id"`
	Status       string            `json:"status"` // pending | succeeded | canceled
	Amount       amount            `json:"amount"`
	Description  string            `json:"description"`
	Confirmation confirmation      `json:"confirmation"`
	Paid         bool              `json:"paid"`
	CreatedAt    time.Time         `json:"created_at"`
	Metadata     map[string]string `json:"metadata"`
	Test         bool              `json:"test"`
}

type createReq struct {
	Amount       amount            `json:"amount"`
	Confirmation confirmation      `json:"confirmation"`
	Capture      bool              `json:"capture"`
	Description  string            `json:"description"`
	Metadata     map[string]string `json:"metadata"`
}

type webhookEvent struct {
	Type   string  `json:"type"`
	Event  string  `json:"event"`
	Object payment `json:"object"`
}

type store struct {
	mu       sync.RWMutex
	payments map[string]*payment
	// Webhook URL, куда уходит событие payment.succeeded / payment.canceled.
	webhookURL string
	publicURL  string
}

func newStore(publicURL, webhookURL string) *store {
	return &store{
		payments:   make(map[string]*payment),
		publicURL:  publicURL,
		webhookURL: webhookURL,
	}
}

func (s *store) create(req createReq) *payment {
	id := uuid.NewString()
	p := &payment{
		ID:          id,
		Status:      "pending",
		Amount:      req.Amount,
		Description: req.Description,
		Metadata:    req.Metadata,
		Test:        true,
		CreatedAt:   time.Now().UTC(),
		Confirmation: confirmation{
			Type:            "redirect",
			ReturnURL:       req.Confirmation.ReturnURL,
			ConfirmationURL: strings.TrimRight(s.publicURL, "/") + "/confirm/" + id,
		},
	}
	s.mu.Lock()
	s.payments[id] = p
	s.mu.Unlock()
	return p
}

func (s *store) get(id string) (*payment, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	p, ok := s.payments[id]
	return p, ok
}

func (s *store) setStatus(id, status string) (*payment, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, ok := s.payments[id]
	if !ok {
		return nil, false
	}
	p.Status = status
	p.Paid = status == "succeeded"
	return p, true
}

func (s *store) sendWebhook(p *payment) {
	if s.webhookURL == "" {
		return
	}
	event := "payment.succeeded"
	if p.Status == "canceled" {
		event = "payment.canceled"
	}
	body, _ := json.Marshal(webhookEvent{
		Type:   "notification",
		Event:  event,
		Object: *p,
	})
	go func(url string, body []byte) {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		req, _ := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			log.Warn().Err(err).Str("url", url).Msg("webhook failed")
			return
		}
		_ = resp.Body.Close()
		log.Info().Int("status", resp.StatusCode).Str("url", url).Msg("webhook sent")
	}(s.webhookURL, body)
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8090"
	}
	publicURL := os.Getenv("PUBLIC_URL")
	if publicURL == "" {
		publicURL = "http://localhost:" + port
	}
	webhookURL := os.Getenv("WEBHOOK_URL") // payment-service /api/v1/payments/webhook
	s := newStore(publicURL, webhookURL)

	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, map[string]string{"status": "ok", "service": "yookassa-mock"})
	})
	mux.HandleFunc("/v3/payments", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		var req createReq
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		p := s.create(req)
		writeJSON(w, http.StatusOK, p)
	})
	mux.HandleFunc("/v3/payments/", func(w http.ResponseWriter, r *http.Request) {
		rest := strings.TrimPrefix(r.URL.Path, "/v3/payments/")
		parts := strings.Split(rest, "/")
		id := parts[0]
		if id == "" {
			http.NotFound(w, r)
			return
		}
		switch {
		case r.Method == http.MethodGet && len(parts) == 1:
			p, ok := s.get(id)
			if !ok {
				http.NotFound(w, r)
				return
			}
			writeJSON(w, 200, p)
		case r.Method == http.MethodPost && len(parts) == 2 && parts[1] == "capture":
			p, ok := s.setStatus(id, "succeeded")
			if !ok {
				http.NotFound(w, r)
				return
			}
			s.sendWebhook(p)
			writeJSON(w, 200, p)
		default:
			http.NotFound(w, r)
		}
	})
	mux.HandleFunc("/confirm/", func(w http.ResponseWriter, r *http.Request) {
		id := strings.TrimPrefix(r.URL.Path, "/confirm/")
		p, ok := s.get(id)
		if !ok {
			http.NotFound(w, r)
			return
		}
		if r.Method == http.MethodPost {
			_ = r.ParseForm()
			action := r.FormValue("action")
			status := "succeeded"
			if action == "cancel" {
				status = "canceled"
			}
			if p.Status == "pending" {
				p, _ = s.setStatus(id, status)
				s.sendWebhook(p)
			}
			returnURL := p.Confirmation.ReturnURL
			if returnURL == "" {
				returnURL = "/confirm/" + id
			}
			http.Redirect(w, r, returnURL, http.StatusSeeOther)
			return
		}
		renderConfirmPage(w, p)
	})

	log.Info().Str("port", port).Str("webhook", webhookURL).Msg("yookassa-mock listening")
	srv := &http.Server{Addr: ":" + port, Handler: mux, ReadHeaderTimeout: 10 * time.Second}

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal().Err(err).Msg("server error")
		}
	}()
	<-ctx.Done()
	shutdownCtx, cancelShutdown := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancelShutdown()
	_ = srv.Shutdown(shutdownCtx)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func renderConfirmPage(w http.ResponseWriter, p *payment) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprintf(w, `<!doctype html>
<html lang="ru"><head><meta charset="utf-8">
<title>YooKassa mock — подтверждение платежа</title>
<style>
body{font-family:system-ui,sans-serif;background:#f4f4f6;color:#1c1c1e;margin:0;padding:40px;display:flex;justify-content:center}
.card{background:#fff;max-width:420px;padding:32px;border-radius:12px;box-shadow:0 8px 24px rgba(0,0,0,.06)}
h1{margin-top:0;font-size:20px}
.row{display:flex;justify-content:space-between;margin:10px 0;border-bottom:1px solid #eee;padding-bottom:6px}
.muted{color:#8a8a8e;font-size:13px}
button{padding:12px 20px;border-radius:8px;border:none;font-size:15px;cursor:pointer;margin-right:8px}
.pay{background:#10b981;color:#fff}
.cancel{background:#ef4444;color:#fff}
.status{padding:4px 10px;border-radius:6px;background:#eef;color:#336}
</style></head><body><div class="card">
<h1>YooKassa mock</h1>
<div class="muted">Учебный мок платёжного шлюза.</div>
<div class="row"><span>ID</span><span><code>%s</code></span></div>
<div class="row"><span>Сумма</span><span>%s %s</span></div>
<div class="row"><span>Описание</span><span>%s</span></div>
<div class="row"><span>Статус</span><span class="status">%s</span></div>
`, p.ID, p.Amount.Value, p.Amount.Currency, p.Description, p.Status)

	if p.Status == "pending" {
		fmt.Fprintf(w, `<form method="POST" style="margin-top:24px">
<button type="submit" name="action" value="pay"    class="pay">Оплатить</button>
<button type="submit" name="action" value="cancel" class="cancel">Отменить</button>
</form>`)
	} else {
		fmt.Fprintf(w, `<p>Платёж уже завершён в состоянии <b>%s</b>. Можно закрыть окно.</p>`, p.Status)
	}
	fmt.Fprintf(w, `</div></body></html>`)
}
