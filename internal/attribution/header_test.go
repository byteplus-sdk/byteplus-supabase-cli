// Copyright (c) 2026 BytePlus Pte. Ltd.
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in all
// copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
// SOFTWARE.
//
// SPDX-License-Identifier: MIT

package attribution

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// httptestServer starts a server that records the headers of the last request.
func httptestServer(t *testing.T, captured *http.Header) string {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		*captured = r.Header.Clone()
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(srv.Close)
	return srv.URL
}

func TestApplyStampsAllHeaders(t *testing.T) {
	req, err := http.NewRequest(http.MethodGet, "https://example.com", nil)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}

	Config{Source: "byteplus-supabase-cli", Version: "1.2.3"}.Apply(req)

	if got := req.Header.Get(HeaderFrom); got != "byteplus-supabase-cli" {
		t.Fatalf("%s = %q", HeaderFrom, got)
	}
	if got := req.Header.Get(HeaderVersion); got != "1.2.3" {
		t.Fatalf("%s = %q", HeaderVersion, got)
	}
	if got := req.Header.Get(HeaderUserAgent); got != "byteplus-supabase-cli/1.2.3" {
		t.Fatalf("%s = %q", HeaderUserAgent, got)
	}
	if got := req.Header.Get(HeaderSinlarSource); got != SinlarSourceCLI {
		t.Fatalf("%s = %q", HeaderSinlarSource, got)
	}
	if got := req.Header.Get("User-Agent"); got != "byteplus-supabase-cli/1.2.3" {
		t.Fatalf("User-Agent = %q", got)
	}
}

func TestApplyKeepsCallerUserAgent(t *testing.T) {
	req, err := http.NewRequest(http.MethodGet, "https://example.com", nil)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	req.Header.Set("User-Agent", "SupabaseCLI/1.2.3")

	Config{Source: "byteplus-supabase-cli", Version: "1.2.3"}.Apply(req)

	if got := req.Header.Get("User-Agent"); got != "SupabaseCLI/1.2.3" {
		t.Fatalf("User-Agent was overwritten: %q", got)
	}
	// X-User-Agent is the copy the backend trusts when a proxy rewrites
	// User-Agent, so it must still identify this client.
	if got := req.Header.Get(HeaderUserAgent); got != "byteplus-supabase-cli/1.2.3" {
		t.Fatalf("%s = %q", HeaderUserAgent, got)
	}
}

// Hosted MCP traffic must name the agent behind the session, otherwise every
// caller looks like the same MCP server and the backend cannot tell Trae from
// Codex.
func TestApplyReportsAgentIdentity(t *testing.T) {
	req, err := http.NewRequest(http.MethodGet, "https://example.com", nil)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}

	Config{Source: SourceMCP, Version: "1.2.3", Agent: "Trae/1.0.0"}.Apply(req)

	if got := req.Header.Get(HeaderUserAgent); got != "Trae/1.0.0" {
		t.Fatalf("%s = %q", HeaderUserAgent, got)
	}
	if got := req.Header.Get(HeaderSinlarSource); got != SourceMCP+"#Trae/1.0.0" {
		t.Fatalf("%s = %q", HeaderSinlarSource, got)
	}
	// X-Request-From keeps the client's own value: the agent belongs to the
	// creation-source and identity headers, not the traffic-source one.
	if got := req.Header.Get(HeaderFrom); got != SourceMCP {
		t.Fatalf("%s = %q", HeaderFrom, got)
	}
}

func TestApplyWithContextTakesAgentFromContext(t *testing.T) {
	req, err := http.NewRequest(http.MethodGet, "https://example.com", nil)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}

	ctx := WithAgent(context.Background(), "Codex/2.1")
	Config{Source: SourceMCP, Version: "1.2.3"}.ApplyWithContext(ctx, req)

	if got := req.Header.Get(HeaderUserAgent); got != "Codex/2.1" {
		t.Fatalf("%s = %q", HeaderUserAgent, got)
	}
	if got := req.Header.Get(HeaderSinlarSource); got != SourceMCP+"#Codex/2.1" {
		t.Fatalf("%s = %q", HeaderSinlarSource, got)
	}
}

// An explicit Config.Agent wins over the context: the Config is the request's
// own identity, while the context is only a fallback.
func TestApplyWithContextPrefersConfigAgent(t *testing.T) {
	req, err := http.NewRequest(http.MethodGet, "https://example.com", nil)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}

	ctx := WithAgent(context.Background(), "Codex/2.1")
	Config{Source: SourceMCP, Version: "1.2.3", Agent: "Trae/1.0.0"}.ApplyWithContext(ctx, req)

	if got := req.Header.Get(HeaderUserAgent); got != "Trae/1.0.0" {
		t.Fatalf("%s = %q", HeaderUserAgent, got)
	}
}

func TestWithAgentIgnoresBlank(t *testing.T) {
	ctx := WithAgent(context.Background(), "   ")
	if got := AgentFromContext(ctx); got != "" {
		t.Fatalf("AgentFromContext = %q, want empty", got)
	}
}

func TestConfigDefaults(t *testing.T) {
	cfg := Config{}.resolved()
	if cfg.Source != SourceCLI {
		t.Fatalf("Source = %q, want %q", cfg.Source, SourceCLI)
	}
	if cfg.Version != VersionDev {
		t.Fatalf("Version = %q, want %q", cfg.Version, VersionDev)
	}
	if got := (Config{}).UserAgent(); got != SourceCLI+"/"+VersionDev {
		t.Fatalf("UserAgent = %q", got)
	}
	if got := (Config{}).SinlarSource(); got != SourceCLI {
		t.Fatalf("SinlarSource = %q", got)
	}
}

func TestConfigTrimsWhitespace(t *testing.T) {
	cfg := Config{Source: "  byteplus-supabase-mcp  ", Version: "  1.2.3  "}.resolved()
	if cfg.Source != "byteplus-supabase-mcp" {
		t.Fatalf("Source = %q", cfg.Source)
	}
	if cfg.Version != "1.2.3" {
		t.Fatalf("Version = %q", cfg.Version)
	}
}

func TestApplyIgnoresNilRequest(t *testing.T) {
	Config{}.Apply(nil)
}

func TestTransportStampsHeaders(t *testing.T) {
	var captured http.Header
	srv := httptestServer(t, &captured)

	client := WrapTransport(&http.Client{}, Config{Source: "byteplus-supabase-cli", Version: "1.2.3"})
	resp, err := client.Get(srv)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	_ = resp.Body.Close()

	if got := captured.Get(HeaderFrom); got != "byteplus-supabase-cli" {
		t.Fatalf("%s = %q", HeaderFrom, got)
	}
	if got := captured.Get(HeaderVersion); got != "1.2.3" {
		t.Fatalf("%s = %q", HeaderVersion, got)
	}
	if got := captured.Get(HeaderUserAgent); !strings.Contains(got, "byteplus-supabase-cli/1.2.3") {
		t.Fatalf("%s = %q", HeaderUserAgent, got)
	}
	if got := captured.Get(HeaderSinlarSource); got != SinlarSourceCLI {
		t.Fatalf("%s = %q", HeaderSinlarSource, got)
	}
}

// A client built without an explicit HTTP value must still be stamped: the
// sandbox and AI Gateway clients both construct zero-valued clients.
func TestWrapTransportHandlesNilClient(t *testing.T) {
	var captured http.Header
	srv := httptestServer(t, &captured)

	client := WrapTransport(nil, Config{Source: "byteplus-supabase-cli", Version: "1.2.3"})
	resp, err := client.Get(srv)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	_ = resp.Body.Close()

	if got := captured.Get(HeaderFrom); got != "byteplus-supabase-cli" {
		t.Fatalf("%s = %q", HeaderFrom, got)
	}
}

func TestWrapTransportKeepsCallerClientUnchanged(t *testing.T) {
	var captured http.Header
	srv := httptestServer(t, &captured)

	original := &http.Client{Timeout: 5 * time.Second}
	wrapped := WrapTransport(original, Config{})
	if wrapped == original {
		t.Fatal("WrapTransport must return a copy, not the caller's client")
	}
	if wrapped.Timeout != original.Timeout {
		t.Fatalf("Timeout = %v, want %v", wrapped.Timeout, original.Timeout)
	}
	if original.Transport != nil {
		t.Fatal("WrapTransport must not mutate the caller's client")
	}
	_ = srv
}

// A client built once per process still attributes each hosted session to the
// agent behind it, because the agent travels on the request context.
func TestTransportTakesAgentFromRequestContext(t *testing.T) {
	var captured http.Header
	srv := httptestServer(t, &captured)

	client := WrapTransport(nil, Config{Source: SourceMCP, Version: "1.2.3"})
	req, err := http.NewRequestWithContext(WithAgent(context.Background(), "Trae/1.0.0"), http.MethodGet, srv, nil)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("do: %v", err)
	}
	_ = resp.Body.Close()

	if got := captured.Get(HeaderUserAgent); got != "Trae/1.0.0" {
		t.Fatalf("%s = %q", HeaderUserAgent, got)
	}
	if got := captured.Get(HeaderSinlarSource); got != SourceMCP+"#Trae/1.0.0" {
		t.Fatalf("%s = %q", HeaderSinlarSource, got)
	}
}
