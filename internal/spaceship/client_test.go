package spaceship

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	apperr "github.com/sportwhiz/spcli/internal/errors"
)

func TestClientAuthHeadersAndAsync(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-API-Key") != "key" {
			t.Fatalf("api key header missing")
		}
		if r.Header.Get("X-API-Secret") != "secret" {
			t.Fatalf("api secret header missing")
		}
		switch r.URL.Path {
		case "/api/v1/domains/example.com/available":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"domain":"example.com","status":"taken"}`))
		case "/api/v1/domains/new.com":
			w.Header().Set("spaceship-async-operationid", "op-1")
			w.WriteHeader(http.StatusAccepted)
			_, _ = w.Write([]byte(`{}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()

	cli, err := NewHTTPClient(ClientConfig{
		BaseURL:   server.URL,
		APIKey:    "key",
		APISecret: "secret",
	})
	if err != nil {
		t.Fatalf("client init: %v", err)
	}

	var resp struct {
		Domain string `json:"domain"`
	}
	ctx := context.Background()
	if _, err := cli.Do(ctx, http.MethodGet, "/api/v1/domains/example.com/available", nil, nil, &resp); err != nil {
		t.Fatalf("request failed: %v", err)
	}
	if resp.Domain != "example.com" {
		t.Fatalf("unexpected response: %+v", resp)
	}

	meta, err := cli.Do(ctx, http.MethodPost, "/api/v1/domains/new.com", nil, map[string]any{"years": 1}, &struct{}{})
	if err != nil {
		t.Fatalf("register request failed: %v", err)
	}
	if meta.AsyncID != "op-1" {
		t.Fatalf("expected async id, got %s", meta.AsyncID)
	}
}

func TestBaseURLComposition(t *testing.T) {
	cli, err := NewHTTPClient(ClientConfig{
		BaseURL:   "https://spaceship.dev/",
		APIKey:    "k",
		APISecret: "s",
	})
	if err != nil {
		t.Fatalf("client init: %v", err)
	}
	_ = cli
}

func TestClientAuthConfigValidation(t *testing.T) {
	_, err := NewHTTPClient(ClientConfig{
		BaseURL:   "https://spaceship.dev",
		APIKey:    "",
		APISecret: "",
	})
	if err == nil {
		t.Fatalf("expected error for missing credentials")
	}
	appErr, ok := err.(*apperr.AppError)
	if !ok {
		t.Fatalf("expected *apperr.AppError, got %T", err)
	}
	if appErr.Code != apperr.CodeAuth {
		t.Fatalf("expected auth error code, got %q", appErr.Code)
	}
}

func TestClientNotImplementedMapped(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotImplemented)
		_, _ = w.Write([]byte(`{"message":"not implemented"}`))
	}))
	defer server.Close()

	cli, err := NewHTTPClient(ClientConfig{
		BaseURL:   server.URL,
		APIKey:    "k",
		APISecret: "s",
	})
	if err != nil {
		t.Fatalf("client init: %v", err)
	}

	var out any
	_, err = cli.Do(context.Background(), http.MethodGet, "/api/v1/domains/example.com/delete", nil, nil, &out)
	if err == nil {
		t.Fatalf("expected error")
	}
	appErr, ok := err.(*apperr.AppError)
	if !ok {
		t.Fatalf("expected *apperr.AppError, got %T", err)
	}
	if appErr.Code != apperr.CodeNotImplemented {
		t.Fatalf("expected not implemented code, got %q", appErr.Code)
	}
}
