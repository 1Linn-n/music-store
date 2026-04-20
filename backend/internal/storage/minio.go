// Package storage — тонкий клиент к MinIO (S3) для загрузки файлов.
// Используется review-service для фото отзывов.
package storage

import (
	"context"
	"fmt"
	"io"
	"net/url"
	"strings"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

// Client оборачивает minio.Client с преднастроенным bucket-ом
// и публичным URL для выдачи ссылок клиенту.
type Client struct {
	mc        *minio.Client
	bucket    string
	publicURL string // например http://localhost:9000 (в dev) или https://cdn.example.com
}

// Config — параметры подключения.
type Config struct {
	Endpoint  string // host:port (без схемы)
	AccessKey string
	SecretKey string
	UseSSL    bool
	Bucket    string
	PublicURL string
}

// New создаёт клиента и при необходимости создаёт bucket.
// Bucket настраивается как public-read через init-контейнер (см. docker-compose),
// но если его ещё нет — создаём в private-режиме, админ руками сделает публичным.
func New(ctx context.Context, cfg Config) (*Client, error) {
	if cfg.Endpoint == "" {
		return nil, fmt.Errorf("storage: endpoint is empty")
	}
	if cfg.Bucket == "" {
		return nil, fmt.Errorf("storage: bucket is empty")
	}
	mc, err := minio.New(cfg.Endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(cfg.AccessKey, cfg.SecretKey, ""),
		Secure: cfg.UseSSL,
	})
	if err != nil {
		return nil, fmt.Errorf("storage: create minio client: %w", err)
	}

	exists, err := mc.BucketExists(ctx, cfg.Bucket)
	if err != nil {
		return nil, fmt.Errorf("storage: bucket exists: %w", err)
	}
	if !exists {
		if err := mc.MakeBucket(ctx, cfg.Bucket, minio.MakeBucketOptions{}); err != nil {
			return nil, fmt.Errorf("storage: make bucket: %w", err)
		}
	}

	publicURL := strings.TrimRight(cfg.PublicURL, "/")
	if publicURL == "" {
		scheme := "http"
		if cfg.UseSSL {
			scheme = "https"
		}
		publicURL = fmt.Sprintf("%s://%s", scheme, cfg.Endpoint)
	}

	return &Client{mc: mc, bucket: cfg.Bucket, publicURL: publicURL}, nil
}

// Upload кладёт объект в bucket и возвращает публичный URL.
// key — относительный путь внутри bucket, contentType — MIME (image/jpeg и т.п.).
func (c *Client) Upload(ctx context.Context, key string, r io.Reader, size int64, contentType string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	_, err := c.mc.PutObject(ctx, c.bucket, key, r, size, minio.PutObjectOptions{
		ContentType: contentType,
	})
	if err != nil {
		return "", fmt.Errorf("storage: put object: %w", err)
	}
	u, _ := url.JoinPath(c.publicURL, c.bucket, key)
	return u, nil
}
