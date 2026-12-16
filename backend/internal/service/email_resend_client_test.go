package service

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/mail"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestHTTPResendClientSendsExpectedPayload(t *testing.T) {
	var captured http.Header
	var payload map[string]any
	var method string
	var path string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		method = r.Method
		path = r.URL.Path
		captured = r.Header.Clone()
		body, err := io.ReadAll(r.Body)
		require.NoError(t, err)
		require.NoError(t, json.Unmarshal(body, &payload))
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"email_123"}`))
	}))
	defer server.Close()

	client := newHTTPResendClientWithEndpoint(nil, server.URL+"/emails")
	err := client.Send(context.Background(), ResendConfig{
		APIKey:  "re_secret_key",
		From:    "Sub2API <noreply@mail.example.com>",
		ReplyTo: "support@mail.example.com",
	}, "User <user@example.com>", "Subject", "<p>Body</p>")
	require.NoError(t, err)
	require.Equal(t, http.MethodPost, method)
	require.Equal(t, "/emails", path)
	require.Equal(t, "Bearer re_secret_key", captured.Get("Authorization"))
	require.Equal(t, "application/json", captured.Get("Content-Type"))

	sender, err := mail.ParseAddress(payload["from"].(string))
	require.NoError(t, err)
	require.Equal(t, "Sub2API", sender.Name)
	require.Equal(t, "noreply@mail.example.com", sender.Address)
	require.Equal(t, []any{"user@example.com"}, payload["to"])
	require.Equal(t, "Subject", payload["subject"])
	require.Equal(t, "<p>Body</p>", payload["html"])
	require.Equal(t, "support@mail.example.com", payload["reply_to"])
}

func TestHTTPResendClientOmitsEmptyReplyTo(t *testing.T) {
	var payload map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() { _ = r.Body.Close() }()
		body, err := io.ReadAll(r.Body)
		require.NoError(t, err)
		require.NoError(t, json.Unmarshal(body, &payload))
		_, _ = w.Write([]byte(`{"id":"email_124"}`))
	}))
	defer server.Close()

	client := newHTTPResendClientWithEndpoint(nil, server.URL)
	err := client.Send(context.Background(), ResendConfig{
		APIKey: "re_secret_key",
		From:   "noreply@mail.example.com",
	}, "user@example.com", "Subject", "<p>Body</p>")
	require.NoError(t, err)
	_, hasReplyTo := payload["reply_to"]
	require.False(t, hasReplyTo)
}

func TestHTTPResendClientReportsFailureWithoutSecrets(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnprocessableEntity)
		_, _ = w.Write([]byte(`{"name":"validation_error","message":"The domain is not verified"}`))
	}))
	defer server.Close()

	client := newHTTPResendClientWithEndpoint(nil, server.URL)
	err := client.Send(context.Background(), ResendConfig{
		APIKey: "re_secret_key",
		From:   "noreply@mail.example.com",
	}, "user@example.com", "Subject", "<p>Body</p>")
	require.Error(t, err)
	require.Contains(t, err.Error(), "HTTP 422")
	require.Contains(t, err.Error(), "validation_error")
	require.Contains(t, err.Error(), "The domain is not verified")
	require.NotContains(t, err.Error(), "re_secret_key")
}

func TestHTTPResendClientHandlesNonJSONFailure(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte("upstream error"))
	}))
	defer server.Close()

	client := newHTTPResendClientWithEndpoint(nil, server.URL)
	err := client.Send(context.Background(), ResendConfig{
		APIKey: "re_secret_key",
		From:   "noreply@mail.example.com",
	}, "user@example.com", "Subject", "<p>Body</p>")
	require.Error(t, err)
	require.Contains(t, err.Error(), "HTTP 500")
	require.NotContains(t, err.Error(), "upstream error")
}

func TestHTTPResendClientRequiresConfiguration(t *testing.T) {
	client := NewHTTPResendClient(nil)
	err := client.Send(context.Background(), ResendConfig{}, "user@example.com", "Subject", "<p>Body</p>")
	require.Error(t, err)
	require.True(t, errors.Is(err, ErrEmailResendNotConfigured), "unexpected error: %v", err)

	err = client.Send(context.Background(), ResendConfig{
		APIKey: "re_key",
		From:   "noreply@mail.example.com",
	}, "not-an-email", "Subject", "<p>Body</p>")
	require.Error(t, err)
	require.True(t, errors.Is(err, ErrInvalidEmailRecipient), "unexpected error: %v", err)
}

func TestHTTPResendClientDisablesRedirects(t *testing.T) {
	redirectTargetHit := false
	redirectTarget := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		redirectTargetHit = true
		_, _ = w.Write([]byte(`{"id":"unexpected"}`))
	}))
	defer redirectTarget.Close()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, redirectTarget.URL, http.StatusTemporaryRedirect)
	}))
	defer server.Close()

	client := newHTTPResendClientWithEndpoint(nil, server.URL)
	err := client.Send(context.Background(), ResendConfig{
		APIKey: "re_secret_key",
		From:   "noreply@mail.example.com",
	}, "user@example.com", "Subject", "<p>Body</p>")
	require.Error(t, err)
	require.Contains(t, err.Error(), "HTTP 307")
	require.False(t, redirectTargetHit)
	require.False(t, strings.Contains(err.Error(), "re_secret_key"))
}
