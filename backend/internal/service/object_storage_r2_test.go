package service

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/domain"
)

const (
	ticketTestR2Endpoint = "https://0123456789abcdef0123456789abcdef.r2.cloudflarestorage.com"
	ticketTestR2Bucket   = "ticket-assets"
)

func ticketTestR2Config() domain.TicketStorageConfig {
	return domain.TicketStorageConfig{
		Enabled:         true,
		Endpoint:        ticketTestR2Endpoint,
		Bucket:          ticketTestR2Bucket,
		Region:          "auto",
		AccessKeyID:     "AKIDTICKETTEST",
		SecretAccessKey: "SECRET-TICKET-TEST",
		RetentionDays:   30,
	}
}

type ticketR2RoundTripper struct {
	mu       sync.Mutex
	requests []recordedR2Request
	handle   func(*http.Request) *http.Response
}

type recordedR2Request struct {
	method string
	url    string
	header http.Header
	body   []byte
}

func (t *ticketR2RoundTripper) RoundTrip(request *http.Request) (*http.Response, error) {
	body, err := io.ReadAll(request.Body)
	if err != nil {
		return nil, err
	}
	request.Body = io.NopCloser(bytes.NewReader(body))
	t.mu.Lock()
	t.requests = append(t.requests, recordedR2Request{
		method: request.Method,
		url:    request.URL.String(),
		header: request.Header.Clone(),
		body:   append([]byte(nil), body...),
	})
	handle := t.handle
	t.mu.Unlock()
	if handle != nil {
		if response := handle(request); response != nil {
			return response, nil
		}
	}
	return &http.Response{
		StatusCode: http.StatusOK,
		Header:     make(http.Header),
		Body:       io.NopCloser(strings.NewReader("")),
		Request:    request,
	}, nil
}

func (t *ticketR2RoundTripper) snapshot() []recordedR2Request {
	t.mu.Lock()
	defer t.mu.Unlock()
	return append([]recordedR2Request(nil), t.requests...)
}

func TestTicketObjectStorageSignsRequestsWithSigV4(t *testing.T) {
	t.Parallel()

	settings := newTicketTestSettings(map[string]string{
		TicketSettingKeyStorageConfig: `{"enabled":true,"endpoint":"` + ticketTestR2Endpoint +
			`","bucket":"` + ticketTestR2Bucket + `","region":"auto","access_key_id":"AKIDTICKETTEST",` +
			`"secret_access_key":"SECRET-TICKET-TEST","retention_days":30}`,
	})
	fixedTime := time.Date(2026, 12, 16, 8, 30, 0, 0, time.UTC)
	transport := &ticketR2RoundTripper{
		handle: func(request *http.Request) *http.Response {
			if request.Method == http.MethodGet {
				header := make(http.Header)
				header.Set("Content-Type", "image/png")
				return &http.Response{
					StatusCode: http.StatusOK,
					Header:     header,
					Body:       io.NopCloser(strings.NewReader("png-bytes")),
					Request:    request,
				}
			}
			if request.Method == http.MethodDelete {
				return &http.Response{
					StatusCode: http.StatusNoContent,
					Header:     make(http.Header),
					Body:       io.NopCloser(strings.NewReader("")),
					Request:    request,
				}
			}
			return nil
		},
	}
	storage := NewTicketObjectStorageWithClient(settings, &http.Client{Transport: transport})
	storage.now = func() time.Time { return fixedTime }

	ctx := context.Background()
	objectKey := "tickets/2026/12/16/test-image.png"
	payload := []byte("ticket screenshot bytes")
	if err := storage.Put(ctx, objectKey, payload, "image/png"); err != nil {
		t.Fatalf("put failed: %v", err)
	}
	data, contentType, err := storage.Get(ctx, objectKey)
	if err != nil {
		t.Fatalf("get failed: %v", err)
	}
	if string(data) != "png-bytes" || contentType != "image/png" {
		t.Fatalf("unexpected get result: %q, %q", data, contentType)
	}
	if err := storage.Delete(ctx, objectKey); err != nil {
		t.Fatalf("delete failed: %v", err)
	}

	requests := transport.snapshot()
	if len(requests) != 3 {
		t.Fatalf("request count = %d", len(requests))
	}
	put := requests[0]
	if put.method != http.MethodPut {
		t.Fatalf("put method = %q", put.method)
	}
	wantURL := ticketTestR2Endpoint + "/" + ticketTestR2Bucket + "/" + objectKey
	if put.url != wantURL {
		t.Fatalf("put url = %q, want %q", put.url, wantURL)
	}
	auth := put.header.Get("Authorization")
	wantPrefix := "AWS4-HMAC-SHA256 Credential=AKIDTICKETTEST/20261216/auto/s3/aws4_request,"
	if !strings.HasPrefix(auth, wantPrefix) {
		t.Fatalf("unexpected authorization header: %q", auth)
	}
	if !regexp.MustCompile(`Signature=[0-9a-f]{64}$`).MatchString(auth) {
		t.Fatalf("authorization signature missing: %q", auth)
	}
	signedHeaders := put.header.Get("Authorization")
	if !strings.Contains(signedHeaders, "SignedHeaders=") ||
		!strings.Contains(signedHeaders, "x-amz-content-sha256") ||
		!strings.Contains(signedHeaders, "x-amz-date") {
		t.Fatalf("authorization signed headers incomplete: %q", signedHeaders)
	}
	if got := put.header.Get("X-Amz-Date"); got != "20261216T083000Z" {
		t.Fatalf("x-amz-date = %q", got)
	}
	sum := sha256.Sum256(payload)
	if got := put.header.Get("X-Amz-Content-Sha256"); got != hex.EncodeToString(sum[:]) {
		t.Fatalf("payload hash = %q", got)
	}
	if got := put.header.Get("Content-Type"); got != "image/png" {
		t.Fatalf("content type = %q", got)
	}
	if got := put.header.Get("Cache-Control"); got != "private, no-store" {
		t.Fatalf("cache control = %q", got)
	}
	if !bytes.Equal(put.body, payload) {
		t.Fatalf("put body mismatch")
	}
	for _, request := range requests[1:] {
		if !strings.HasPrefix(request.header.Get("Authorization"), "AWS4-HMAC-SHA256 ") {
			t.Fatalf("%s request is not SigV4 signed", request.method)
		}
	}
}

func TestTicketObjectStorageNeverFollowsRedirects(t *testing.T) {
	t.Parallel()

	settings := newTicketTestSettings(map[string]string{
		TicketSettingKeyStorageConfig: `{"enabled":true,"endpoint":"` + ticketTestR2Endpoint +
			`","bucket":"` + ticketTestR2Bucket + `","region":"auto","access_key_id":"AKIDTICKETTEST",` +
			`"secret_access_key":"SECRET-TICKET-TEST","retention_days":30}`,
	})
	transport := &ticketR2RoundTripper{
		handle: func(request *http.Request) *http.Response {
			header := make(http.Header)
			header.Set("Location", ticketTestR2Endpoint+"/other-bucket/redirected")
			return &http.Response{
				StatusCode: http.StatusTemporaryRedirect,
				Header:     header,
				Body:       io.NopCloser(strings.NewReader("")),
				Request:    request,
			}
		},
	}
	client := &http.Client{
		Transport: transport,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return nil
		},
	}
	storage := NewTicketObjectStorageWithClient(settings, client)

	err := storage.Put(context.Background(), "tickets/key.png", []byte("data"), "image/png")
	if err == nil || !strings.Contains(err.Error(), "307") {
		t.Fatalf("expected redirect status error, got %v", err)
	}
	requests := transport.snapshot()
	if len(requests) != 1 {
		t.Fatalf("redirect was followed, requests = %d", len(requests))
	}
}

func TestTicketObjectStorageCacheAndErrors(t *testing.T) {
	t.Parallel()

	firstConfig := ticketTestR2Config()
	secondConfig := firstConfig
	secondConfig.Endpoint = "https://fedcba9876543210fedcba9876543210.eu.r2.cloudflarestorage.com"
	settings := newTicketTestSettings(map[string]string{
		TicketSettingKeyStorageConfig: `{"enabled":true,"endpoint":"` + ticketTestR2Endpoint +
			`","bucket":"` + ticketTestR2Bucket + `","region":"auto","access_key_id":"AKIDTICKETTEST",` +
			`"secret_access_key":"SECRET-TICKET-TEST","retention_days":30}`,
	})
	transport := &ticketR2RoundTripper{
		handle: func(request *http.Request) *http.Response {
			if strings.HasSuffix(request.URL.Path, "/missing") {
				return &http.Response{
					StatusCode: http.StatusNotFound,
					Header:     make(http.Header),
					Body:       io.NopCloser(strings.NewReader("")),
					Request:    request,
				}
			}
			return nil
		},
	}
	storage := NewTicketObjectStorageWithClient(settings, &http.Client{Transport: transport})
	fixedTime := time.Date(2026, 12, 16, 8, 30, 0, 0, time.UTC)
	storage.now = func() time.Time { return fixedTime }

	loaded, err := storage.LoadConfig(context.Background())
	if err != nil {
		t.Fatalf("load config failed: %v", err)
	}
	if loaded.Endpoint != firstConfig.Endpoint {
		t.Fatalf("loaded endpoint = %q", loaded.Endpoint)
	}
	encodedSecond := `{"enabled":true,"endpoint":"` + secondConfig.Endpoint +
		`","bucket":"ticket-assets","region":"auto","access_key_id":"AKIDTICKETTEST",` +
		`"secret_access_key":"SECRET-TICKET-TEST","retention_days":30}`
	settings.set(TicketSettingKeyStorageConfig, encodedSecond)
	cached, err := storage.LoadConfig(context.Background())
	if err != nil || cached.Endpoint != firstConfig.Endpoint {
		t.Fatalf("config cache not used: %+v, %v", cached, err)
	}
	storage.Invalidate()
	refreshed, err := storage.LoadConfig(context.Background())
	if err != nil || refreshed.Endpoint != secondConfig.Endpoint {
		t.Fatalf("config cache not invalidated: %+v, %v", refreshed, err)
	}

	if _, _, err := storage.Get(context.Background(), "missing"); !errors.Is(err, domain.ErrTicketObjectNotFound) {
		t.Fatalf("expected object not found, got %v", err)
	}

	settings.set(TicketSettingKeyStorageConfig, `{"enabled":false,"endpoint":"`+ticketTestR2Endpoint+
		`","bucket":"`+ticketTestR2Bucket+`","region":"auto","access_key_id":"AKIDTICKETTEST",`+
		`"secret_access_key":"SECRET-TICKET-TEST","retention_days":30}`)
	storage.Invalidate()
	if err := storage.Put(context.Background(), "tickets/disabled.png", []byte("x"), "image/png"); !errors.Is(err, domain.ErrTicketImagesDisabled) {
		t.Fatalf("expected disabled upload error, got %v", err)
	}
}
