package services

import (
	"context"
	"testing"

	"github.com/sportwhiz/spcli/internal/app"
	"github.com/sportwhiz/spcli/internal/config"
	"github.com/sportwhiz/spcli/internal/rate"
	"github.com/sportwhiz/spcli/internal/spaceship"
)

type noopClient struct {
	called bool
}

func (n *noopClient) Do(context.Context, string, string, map[string]string, any, any) (spaceship.AsyncResult, error) {
	n.called = true
	return spaceship.AsyncResult{}, nil
}

func (n *noopClient) GetAsyncOperation(context.Context, string) (spaceship.AsyncOperation, error) {
	return spaceship.AsyncOperation{}, nil
}

func TestDomainRegisterRequiresApply(t *testing.T) {
	// Intentionally use the compile-time minimum runtime for behavior testing.
	rt := &app.Runtime{
		Ctx:     context.Background(),
		Cfg:     &config.Config{SafetyRequireApply: true},
		Limiter: rate.NewLimiter(4),
	}
	client := &noopClient{}
	svc := New(rt, client)

	out, async, err := svc.DomainRegister(context.Background(), "example.com", map[string]any{"years": 1}, false, false)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	result, ok := out.(map[string]any)
	if !ok {
		t.Fatalf("expected map result, got %T", out)
	}
	if got, ok := result["requires_apply"].(bool); !ok || !got {
		t.Fatalf("expected requires_apply=true, got %#v", result["requires_apply"])
	}
	if reason, _ := result["reason"].(string); reason == "" {
		t.Fatalf("expected reason in requires_apply response")
	}
	if async.AsyncID != "" || async.AsyncStatus != "" || async.AsyncType != "" {
		t.Fatalf("expected no async metadata on blocked execution")
	}
	if client.called {
		t.Fatalf("client should not be called when execution is blocked by safety policy")
	}
}
