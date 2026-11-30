package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLLMConfigEnvWins(t *testing.T) {
	configFileOverride = filepath.Join(t.TempDir(), "config.yaml")
	defer func() { configFileOverride = "" }()
	os.WriteFile(configFileOverride, []byte("llm: ollama\nmodel: file-model\n"), 0o644)
	t.Setenv("K67_LLM", "openai")
	t.Setenv("K67_MODEL", "")
	t.Setenv("OPENAI_API_KEY", "test-key-not-real")
	cfg := LoadLLMConfig()
	if cfg.Provider != "openai" {
		t.Fatalf("env must win over file, got provider %q", cfg.Provider)
	}
	if cfg.Model != "file-model" {
		t.Fatalf("empty env var must not override the file's model, got %q", cfg.Model)
	}
	p, note := NewLLM(cfg)
	if p == nil {
		t.Fatalf("expected a usable provider, note: %s", note)
	}
}

func TestLLMNoKeyNoProvider(t *testing.T) {
	configFileOverride = filepath.Join(t.TempDir(), "absent.yaml")
	defer func() { configFileOverride = "" }()
	t.Setenv("K67_LLM", "anthropic")
	t.Setenv("ANTHROPIC_API_KEY", "")
	t.Setenv("K67_LLM_API_KEY", "")
	p, note := NewLLM(LoadLLMConfig())
	if p != nil {
		t.Fatal("no key must mean no provider")
	}
	if !strings.Contains(note, "no API key") {
		t.Fatalf("note should explain the missing key, got %q", note)
	}
	if strings.Contains(note, "test") && strings.Contains(note, "sk-") {
		t.Fatal("note must never contain a key")
	}
}

func TestAskContextIsRedacted(t *testing.T) {
	r := Row{Name: "api-1", Status: "CrashLoopBackOff", Restarts: 2}
	logs := []string{"connecting with password=hunter2", "Authorization: Bearer abc.def.ghi", "normal line"}
	ctx := BuildAskContext(r, logs, Diagnose(r, logs))
	for _, leak := range []string{"hunter2", "abc.def.ghi"} {
		if strings.Contains(ctx, leak) {
			t.Fatalf("ask context leaked %q:\n%s", leak, ctx)
		}
	}
	if !strings.Contains(ctx, "REDACTED") || !strings.Contains(ctx, "normal line") {
		t.Fatal("context should keep safe content and mark redactions")
	}
}

func TestOpenAICompatibleRoundTrip(t *testing.T) {
	var gotAuth, gotModel string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		var body struct {
			Model string `json:"model"`
		}
		json.NewDecoder(r.Body).Decode(&body)
		gotModel = body.Model
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"choices":[{"message":{"content":"The cat says: check the config."}}]}`))
	}))
	defer srv.Close()
	p := &openAIProvider{LLMConfig{Provider: "compatible", Model: "m1", BaseURL: srv.URL, APIKey: "k"}}
	out, err := p.Complete(context.Background(), "sys", "user")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "check the config") {
		t.Fatalf("unexpected reply %q", out)
	}
	if gotAuth != "Bearer k" || gotModel != "m1" {
		t.Fatalf("request shape wrong: auth=%q model=%q", gotAuth, gotModel)
	}
}

func TestAnthropicRoundTrip(t *testing.T) {
	var gotKey string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotKey = r.Header.Get("x-api-key")
		if r.Header.Get("anthropic-version") == "" {
			t.Error("anthropic-version header missing")
		}
		w.Write([]byte(`{"content":[{"text":"anthropic answer"}]}`))
	}))
	defer srv.Close()
	p := &anthropicProvider{LLMConfig{Model: "m", BaseURL: srv.URL, APIKey: "ak"}}
	out, err := p.Complete(context.Background(), "sys", "user")
	if err != nil || out != "anthropic answer" || gotKey != "ak" {
		t.Fatalf("out=%q err=%v key=%q", out, err, gotKey)
	}
}

func TestOllamaRoundTrip(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "" {
			t.Error("ollama must not send an auth header")
		}
		w.Write([]byte(`{"message":{"content":"local answer"}}`))
	}))
	defer srv.Close()
	p := &ollamaProvider{LLMConfig{Model: "llama3.1", BaseURL: srv.URL}}
	out, err := p.Complete(context.Background(), "sys", "user")
	if err != nil || out != "local answer" {
		t.Fatalf("out=%q err=%v", out, err)
	}
}

func TestProviderErrorIsPlain(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(429)
		w.Write([]byte("rate limited"))
	}))
	defer srv.Close()
	p := &openAIProvider{LLMConfig{Provider: "openai", Model: "m", BaseURL: srv.URL, APIKey: "k"}}
	_, err := p.Complete(context.Background(), "s", "u")
	if err == nil || !strings.Contains(err.Error(), "429") {
		t.Fatalf("expected a plain 429 error, got %v", err)
	}
}
