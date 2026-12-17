package auth

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/router-for-me/CLIProxyAPI/v8/internal/registry"
	cliproxyexecutor "github.com/router-for-me/CLIProxyAPI/v8/sdk/cliproxy/executor"
)

type credentialScopedRetryAfterError struct {
	retryAfter time.Duration
}

func (e *credentialScopedRetryAfterError) Error() string {
	return `{"error":{"type":"usage_limit_reached","message":"The usage limit has been reached"}}`
}
func (e *credentialScopedRetryAfterError) StatusCode() int            { return http.StatusTooManyRequests }
func (e *credentialScopedRetryAfterError) RetryAfter() *time.Duration { return &e.retryAfter }
func (e *credentialScopedRetryAfterError) IsCredentialScoped() bool   { return true }

// A single-login hub with cooling disabled must keep forwarding requests after a
// long Codex usage_limit_reached reset, so an early quota reset is noticed on the
// next request instead of after the reported reset time.
func TestManager_Execute_GlobalDisableCooling_ForwardsAfterCodexUsageLimit(t *testing.T) {
	prev := quotaCooldownDisabled.Load()
	quotaCooldownDisabled.Store(true)
	t.Cleanup(func() { quotaCooldownDisabled.Store(prev) })

	m := NewManager(nil, nil, nil)
	executor := &authFallbackExecutor{
		id: "codex",
		executeErrors: map[string]error{
			"codex-single-login": &credentialScopedRetryAfterError{retryAfter: 117 * time.Hour},
		},
	}
	m.RegisterExecutor(executor)

	auth := &Auth{ID: "codex-single-login", Provider: "codex"}
	if _, errRegister := m.Register(context.Background(), auth); errRegister != nil {
		t.Fatalf("register auth: %v", errRegister)
	}
	model := "test-model-codex-usage-limit"
	reg := registry.GetGlobalRegistry()
	reg.RegisterClient(auth.ID, "codex", []*registry.ModelInfo{{ID: model}})
	t.Cleanup(func() { reg.UnregisterClient(auth.ID) })

	req := cliproxyexecutor.Request{Model: model}
	for i := 0; i < 2; i++ {
		_, errExecute := m.Execute(context.Background(), []string{"codex"}, req, cliproxyexecutor.Options{})
		if errExecute == nil {
			t.Fatalf("execute %d: expected error", i+1)
		}
		if _, isCooldown := errExecute.(*modelCooldownError); isCooldown {
			t.Fatalf("execute %d: got local cooldown %v, want upstream error", i+1, errExecute)
		}
	}
	if calls := len(executor.ExecuteCalls()); calls < 2 {
		t.Fatalf("upstream calls = %d, want at least 2", calls)
	}

	updated, _ := m.GetByID(auth.ID)
	if blocked, reason, next := isAuthBlockedForModel(updated, model, time.Now()); blocked {
		t.Fatalf("auth blocked (reason %v until %v), want available", reason, next)
	}
}
