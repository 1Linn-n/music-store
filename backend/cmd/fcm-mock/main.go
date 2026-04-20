// FCM mock — имитация Firebase Cloud Messaging.
// Принимает FCM-like запросы, резолвит токены "user:<uuid>" / "role:<name>"
// в список user_id через таблицу users и форвардит в notification-service
// POST /internal/notifications — одно уведомление на каждого получателя.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rs/zerolog/log"
)

type notificationPart struct {
	Title string `json:"title"`
	Body  string `json:"body"`
}

type sendReq struct {
	Token        string            `json:"token"`
	Notification notificationPart  `json:"notification"`
	Data         map[string]string `json:"data"`
}

type sendResp struct {
	MessageID  string      `json:"message_id"`
	Recipients []uuid.UUID `json:"recipients"`
}

type logEntry struct {
	ID         string      `json:"id"`
	At         time.Time   `json:"at"`
	Token      string      `json:"token"`
	Title      string      `json:"title"`
	Body       string      `json:"body"`
	Recipients []uuid.UUID `json:"recipients"`
	Forwarded  int         `json:"forwarded"`
}

type store struct {
	mu      sync.Mutex
	entries []logEntry
}

func (s *store) push(e logEntry) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.entries = append(s.entries, e)
	if len(s.entries) > 100 {
		s.entries = s.entries[len(s.entries)-100:]
	}
}

func (s *store) list() []logEntry {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]logEntry, len(s.entries))
	copy(out, s.entries)
	return out
}

func resolveToken(ctx context.Context, pool *pgxpool.Pool, token string) ([]uuid.UUID, error) {
	switch {
	case strings.HasPrefix(token, "user:"):
		id, err := uuid.Parse(strings.TrimPrefix(token, "user:"))
		if err != nil {
			return nil, err
		}
		return []uuid.UUID{id}, nil
	case strings.HasPrefix(token, "role:"):
		role := strings.TrimPrefix(token, "role:")
		rows, err := pool.Query(ctx, `SELECT id FROM users WHERE role = $1 AND is_active = true`, role)
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		var ids []uuid.UUID
		for rows.Next() {
			var id uuid.UUID
			if err := rows.Scan(&id); err != nil {
				return nil, err
			}
			ids = append(ids, id)
		}
		return ids, rows.Err()
	}
	return nil, nil
}

func forward(ctx context.Context, url string, userID uuid.UUID, title, body string, data map[string]string) error {
	// notification-service ожидает {user_id, type, title, body, data}.
	dataJSON := json.RawMessage(`{}`)
	if len(data) > 0 {
		if b, err := json.Marshal(data); err == nil {
			dataJSON = b
		}
	}
	typ := ""
	if data != nil {
		typ = data["type"]
	}
	payload, _ := json.Marshal(map[string]any{
		"user_id": userID,
		"type":    typ,
		"title":   title,
		"body":    body,
		"data":    dataJSON,
	})
	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(payload))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return errStatus(resp.StatusCode)
	}
	return nil
}

type errStatus int

func (e errStatus) Error() string { return "notification-service returned status " + itoa(int(e)) }

func itoa(i int) string {
	const digits = "0123456789"
	if i == 0 {
		return "0"
	}
	var b [20]byte
	p := len(b)
	for i > 0 {
		p--
		b[p] = digits[i%10]
		i /= 10
	}
	return string(b[p:])
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8091"
	}
	dbURL := os.Getenv("DATABASE_URL")
	notifyURL := os.Getenv("NOTIFICATION_INTERNAL_URL")
	if notifyURL == "" {
		notifyURL = "http://notification-service:8007/internal/notifications"
	}

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		log.Fatal().Err(err).Msg("connect db")
	}
	defer pool.Close()

	s := &store{}
	mux := http.NewServeMux()

	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, map[string]string{"status": "ok", "service": "fcm-mock"})
	})

	mux.HandleFunc("/v1/messages/send", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		var req sendReq
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if req.Token == "" || req.Notification.Title == "" {
			http.Error(w, "token and notification.title required", http.StatusBadRequest)
			return
		}
		ids, err := resolveToken(r.Context(), pool, req.Token)
		if err != nil {
			log.Warn().Err(err).Str("token", req.Token).Msg("resolve token")
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		forwarded := 0
		for _, uid := range ids {
			fctx, fcancel := context.WithTimeout(context.Background(), 3*time.Second)
			if err := forward(fctx, notifyURL, uid, req.Notification.Title, req.Notification.Body, req.Data); err != nil {
				log.Warn().Err(err).Str("user_id", uid.String()).Msg("forward failed")
			} else {
				forwarded++
			}
			fcancel()
		}

		entry := logEntry{
			ID:         uuid.NewString(),
			At:         time.Now().UTC(),
			Token:      req.Token,
			Title:      req.Notification.Title,
			Body:       req.Notification.Body,
			Recipients: ids,
			Forwarded:  forwarded,
		}
		s.push(entry)

		log.Info().
			Str("token", req.Token).
			Int("recipients", len(ids)).
			Int("forwarded", forwarded).
			Msg("message sent")

		writeJSON(w, http.StatusOK, sendResp{MessageID: entry.ID, Recipients: ids})
	})

	mux.HandleFunc("/admin/messages", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, s.list())
	})

	log.Info().Str("port", port).Str("notify_url", notifyURL).Msg("fcm-mock listening")
	srv := &http.Server{Addr: ":" + port, Handler: mux, ReadHeaderTimeout: 10 * time.Second}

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
