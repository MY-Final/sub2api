package service

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/domain"

	"github.com/aws/aws-sdk-go-v2/aws"
	v4 "github.com/aws/aws-sdk-go-v2/aws/signer/v4"
)

const (
	ticketObjectStorageCacheTTL = 30 * time.Second
	ticketObjectStorageTimeout  = time.Minute
	ticketObjectMaxReadBytes    = 32 * 1024 * 1024
)

type TicketObjectStorage struct {
	settings SettingRepository
	client   *http.Client
	now      func() time.Time

	cacheMu  sync.RWMutex
	cached   *domain.TicketStorageConfig
	cachedAt time.Time
}

var _ ObjectStorage = (*TicketObjectStorage)(nil)
var _ TicketStorageBackend = (*TicketObjectStorage)(nil)

type TicketStorageBackend interface {
	ObjectStorage
	LoadConfig(ctx context.Context) (domain.TicketStorageConfig, error)
	PutWithConfig(
		ctx context.Context,
		config domain.TicketStorageConfig,
		key string,
		data []byte,
		contentType string,
	) error
	GetWithConfig(
		ctx context.Context,
		config domain.TicketStorageConfig,
		key string,
	) ([]byte, string, error)
	DeleteWithConfig(
		ctx context.Context,
		config domain.TicketStorageConfig,
		key string,
	) error
	Invalidate()
}

func NewTicketObjectStorage(settings SettingRepository) *TicketObjectStorage {
	return NewTicketObjectStorageWithClient(settings, &http.Client{
		Timeout:       ticketObjectStorageTimeout,
		CheckRedirect: rejectObjectStorageRedirect,
	})
}

func NewTicketObjectStorageWithClient(
	settings SettingRepository,
	client *http.Client,
) *TicketObjectStorage {
	httpClient := &http.Client{
		Timeout:       ticketObjectStorageTimeout,
		CheckRedirect: rejectObjectStorageRedirect,
	}
	if client != nil {
		copied := *client
		if copied.Timeout <= 0 {
			copied.Timeout = ticketObjectStorageTimeout
		}
		copied.CheckRedirect = rejectObjectStorageRedirect
		httpClient = &copied
	}
	return &TicketObjectStorage{
		settings: settings,
		client:   httpClient,
		now:      time.Now,
	}
}

func rejectObjectStorageRedirect(*http.Request, []*http.Request) error {
	return http.ErrUseLastResponse
}

func (s *TicketObjectStorage) Invalidate() {
	s.cacheMu.Lock()
	s.cached = nil
	s.cachedAt = time.Time{}
	s.cacheMu.Unlock()
}

func (s *TicketObjectStorage) LoadConfig(
	ctx context.Context,
) (domain.TicketStorageConfig, error) {
	now := s.now()
	s.cacheMu.RLock()
	if s.cached != nil && now.Sub(s.cachedAt) < ticketObjectStorageCacheTTL {
		config := *s.cached
		s.cacheMu.RUnlock()
		return config, nil
	}
	s.cacheMu.RUnlock()

	if s.settings == nil {
		return domain.TicketStorageConfig{}, domain.ErrTicketStorageUnavailable
	}
	raw, err := s.settings.GetValue(ctx, TicketSettingKeyStorageConfig)
	if err != nil {
		if errors.Is(err, ErrSettingNotFound) {
			return domain.TicketStorageConfig{}, domain.ErrTicketStorageUnavailable
		}
		return domain.TicketStorageConfig{}, err
	}
	config, err := domain.ParseTicketStorageConfig(raw)
	if err != nil || !config.Ready() {
		return domain.TicketStorageConfig{}, domain.ErrTicketStorageUnavailable
	}

	s.cacheMu.Lock()
	copyConfig := config
	s.cached = &copyConfig
	s.cachedAt = now
	s.cacheMu.Unlock()
	return config, nil
}

func (s *TicketObjectStorage) Put(
	ctx context.Context,
	key string,
	data []byte,
	contentType string,
) error {
	config, err := s.LoadConfig(ctx)
	if err != nil {
		return err
	}
	if !config.UploadReady() {
		return domain.ErrTicketImagesDisabled
	}
	return s.PutWithConfig(ctx, config, key, data, contentType)
}

func (s *TicketObjectStorage) Get(
	ctx context.Context,
	key string,
) ([]byte, string, error) {
	config, err := s.LoadConfig(ctx)
	if err != nil {
		return nil, "", err
	}
	return s.GetWithConfig(ctx, config, key)
}

func (s *TicketObjectStorage) Delete(ctx context.Context, key string) error {
	config, err := s.LoadConfig(ctx)
	if err != nil {
		return err
	}
	return s.DeleteWithConfig(ctx, config, key)
}

func (s *TicketObjectStorage) PutWithConfig(
	ctx context.Context,
	config domain.TicketStorageConfig,
	key string,
	data []byte,
	contentType string,
) error {
	response, err := s.signedRequest(ctx, config, http.MethodPut, key, contentType, data)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return fmt.Errorf("ticket object storage PUT failed with status %d", response.StatusCode)
	}
	return nil
}

func (s *TicketObjectStorage) GetWithConfig(
	ctx context.Context,
	config domain.TicketStorageConfig,
	key string,
) ([]byte, string, error) {
	response, err := s.signedRequest(ctx, config, http.MethodGet, key, "", nil)
	if err != nil {
		return nil, "", err
	}
	defer response.Body.Close()
	if response.StatusCode == http.StatusNotFound {
		return nil, "", domain.ErrTicketObjectNotFound
	}
	if response.StatusCode != http.StatusOK {
		return nil, "", fmt.Errorf("ticket object storage GET failed with status %d", response.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(response.Body, ticketObjectMaxReadBytes+1))
	if err != nil {
		return nil, "", fmt.Errorf("read ticket object: %w", err)
	}
	if len(data) > ticketObjectMaxReadBytes {
		return nil, "", fmt.Errorf("ticket object exceeds read limit")
	}
	contentType := strings.TrimSpace(response.Header.Get("Content-Type"))
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	return data, contentType, nil
}

func (s *TicketObjectStorage) DeleteWithConfig(
	ctx context.Context,
	config domain.TicketStorageConfig,
	key string,
) error {
	response, err := s.signedRequest(ctx, config, http.MethodDelete, key, "", nil)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode == http.StatusNotFound {
		return nil
	}
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return fmt.Errorf("ticket object storage DELETE failed with status %d", response.StatusCode)
	}
	return nil
}

func (s *TicketObjectStorage) signedRequest(
	ctx context.Context,
	config domain.TicketStorageConfig,
	method string,
	key string,
	contentType string,
	data []byte,
) (*http.Response, error) {
	if !config.Ready() {
		return nil, domain.ErrTicketStorageUnavailable
	}
	escapedKey, err := escapeTicketObjectKey(key)
	if err != nil {
		return nil, err
	}
	requestURL := strings.TrimRight(config.Endpoint, "/") + "/" +
		url.PathEscape(config.Bucket) + "/" + escapedKey
	request, err := http.NewRequestWithContext(
		ctx,
		method,
		requestURL,
		bytes.NewReader(data),
	)
	if err != nil {
		return nil, fmt.Errorf("build ticket object storage request: %w", err)
	}
	if contentType != "" {
		request.Header.Set("Content-Type", contentType)
	}
	request.Header.Set("Cache-Control", "private, no-store")

	sum := sha256.Sum256(data)
	payloadHash := hex.EncodeToString(sum[:])
	request.Header.Set("X-Amz-Content-Sha256", payloadHash)

	region := config.Region
	if region == "" {
		region = "auto"
	}
	credentials := aws.Credentials{
		AccessKeyID:     config.AccessKeyID,
		SecretAccessKey: config.SecretAccessKey,
	}
	if err := v4.NewSigner().SignHTTP(
		ctx,
		credentials,
		request,
		payloadHash,
		"s3",
		region,
		s.now(),
	); err != nil {
		return nil, fmt.Errorf("sign ticket object storage request: %w", err)
	}

	response, err := s.client.Do(request)
	if err != nil {
		return nil, fmt.Errorf("ticket object storage request: %w", err)
	}
	return response, nil
}

func escapeTicketObjectKey(key string) (string, error) {
	if key == "" ||
		strings.HasPrefix(key, "/") ||
		strings.HasSuffix(key, "/") ||
		strings.ContainsAny(key, "\r\n\x00") {
		return "", domain.ErrTicketStorageInvalid
	}
	parts := strings.Split(key, "/")
	escaped := make([]string, 0, len(parts))
	for _, part := range parts {
		if part == "" || part == "." || part == ".." {
			return "", domain.ErrTicketStorageInvalid
		}
		escaped = append(escaped, url.PathEscape(part))
	}
	return strings.Join(escaped, "/"), nil
}
