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

package byteplus

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/attribution"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils"
	"github.com/go-errors/errors"
)

const (
	DefaultTimeout   = 15 * time.Second
	DBRequestTimeout = time.Minute
	// HeaderFrom is the request-source header the backend reads to attribute traffic.
	HeaderFrom = attribution.HeaderFrom
	// HeaderVersion carries the CLI build version next to HeaderFrom. Clients do
	// not upgrade promptly, so the backend needs the version to tell a stale
	// client apart from a current one when diagnosing a report.
	HeaderVersion = attribution.HeaderVersion
	// HeaderUserAgent mirrors the client's own User-Agent. It exists because the
	// standard User-Agent header is routinely rewritten or dropped by proxies,
	// so the backend needs a copy it can trust when identifying the client.
	HeaderUserAgent = attribution.HeaderUserAgent
	// HeaderSinlarSource is the creation-source header the backend reads to
	// record which client created a resource.
	HeaderSinlarSource = attribution.HeaderSinlarSource
	// SinlarSourceCLI is the creation source recorded for resources this CLI
	// creates.
	SinlarSourceCLI = attribution.SinlarSourceCLI
	// RequestSourceCLI marks interactive CLI traffic (the default). The in-CLI
	// stdio MCP server reports this too, since it runs on the user's machine on
	// behalf of the CLI.
	RequestSourceCLI = attribution.SourceCLI
	// RequestSourceMCP marks traffic from the hosted Remote MCP server.
	RequestSourceMCP = attribution.SourceMCP
	// VersionDev is reported when no version was stamped (source builds, which
	// is also what the unstamped Remote MCP binary reports).
	VersionDev = attribution.VersionDev
)

// requestSource is the process-wide X-Request-From value. It defaults to the CLI
// source and is switched once, at MCP server startup (SetRequestSource), so the
// backend can tell MCP traffic apart from interactive CLI traffic. A single
// process only ever plays one role (a CLI command or the MCP server), so a
// package-level value needs no synchronisation.
var requestSource = RequestSourceCLI

// SetRequestSource overrides the X-Request-From value sent on every backend
// request. A blank value is ignored so the header can never be emptied.
func SetRequestSource(source string) {
	if s := strings.TrimSpace(source); s != "" {
		requestSource = s
	}
}

// RequestSource returns the current X-Request-From value.
func RequestSource() string {
	return requestSource
}

// AttributionConfig returns the attribution identity every client talking to the
// branch gateway must report. Data-plane clients outside this package (sandbox
// and AI Gateway) take it from here so they cannot drift from the value the
// management plane sends.
func AttributionConfig() attribution.Config {
	return attribution.Config{Source: requestSource, Version: RequestVersion()}
}

// RequestVersion returns the CLI build version reported alongside
// X-Request-From. It is the same ldflags-stamped value as `--version`, so the
// backend can compare a reporting client against the current release; source
// builds report VersionDev instead of an empty header.
func RequestVersion() string {
	if version := strings.TrimSpace(utils.Version); version != "" {
		return version
	}
	return VersionDev
}

// UserAgent returns the CLI's User-Agent token. The BytePlus SDK appends its
// own token to whatever is already on the request, so a stamped request
// identifies the CLI first and still carries the SDK/runtime detail the SDK
// adds afterwards.
func UserAgent() string {
	return AttributionConfig().UserAgent()
}

// ClientInfo returns the client identification string reported in X-User-Agent.
// It is deliberately one token built from the same facts as the User-Agent so
// the backend can read either header without parsing differences between them.
func ClientInfo() string {
	return UserAgent()
}

// ApplyAttributionHeaders stamps the traffic-source, client-version, and
// client-identity headers on a request bound for the BytePlus gateway. Every
// client that talks to the gateway (management or data plane) goes through it
// so the backend sees the same attribution regardless of the path a command
// took.
//
// User-Agent is only stamped when the caller left it empty: the SDK appends its
// own token after this value, and the Storage client already sets its own
// SupabaseCLI/... agent that must not be overwritten. X-User-Agent always
// carries the CLI identity even when the caller set its own User-Agent, because
// it is the copy the backend reads when a proxy has rewritten the standard
// header.
func ApplyAttributionHeaders(req *http.Request) {
	AttributionConfig().Apply(req)
}

// ApplyAttributionHeadersWithContext is ApplyAttributionHeaders plus the calling
// agent carried in ctx, for request builders that run inside a tool call. It is
// what makes hosted MCP traffic name the agent behind the session instead of
// reporting every caller as the same MCP server.
func ApplyAttributionHeadersWithContext(ctx context.Context, req *http.Request) {
	AttributionConfig().ApplyWithContext(ctx, req)
}

// StatusError is returned when the HTTP response has a non-2xx status code.
// Callers can use errors.As to extract the status code for special handling.
// RequestID carries the branch-gateway request id (if the response exposed one)
// for tracing; it is left out of Error() so CLI output is unchanged, and is
// read via RequestIDFromErr (used by the MCP layer).
type StatusError struct {
	StatusCode int
	Body       string
	RequestID  string
}

func (e *StatusError) Error() string {
	return fmt.Sprintf("unexpected status %d: %s", e.StatusCode, e.Body)
}

// RequestOption configures a single HTTP request issued by PgMetaAccess.
type RequestOption func(*requestConfig)

type requestConfig struct {
	timeout     time.Duration
	contentType string
}

// WithTimeout overrides the default HTTP client timeout for one request.
func WithTimeout(d time.Duration) RequestOption {
	return func(c *requestConfig) {
		c.timeout = d
	}
}

// DoRequest sends an HTTP request through the branch gateway with standard auth
// headers and the CLI tracking header. It returns the response body bytes on
// success (2xx) or a *StatusError for non-2xx responses.
func (a PgMetaAccess) DoRequest(ctx context.Context, method, path string, body io.Reader, opts ...RequestOption) ([]byte, error) {
	cfg := requestConfig{timeout: DefaultTimeout}
	for _, o := range opts {
		o(&cfg)
	}
	reqURL, err := BuildPgMetaURL(a.BaseURL, path)
	if err != nil {
		return nil, err
	}
	return a.doHTTP(ctx, method, reqURL, body, &cfg)
}

// DoRequestRaw is like DoRequest but accepts a fully-formed URL instead of a
// relative path. Use this when the URL has already been constructed (e.g. with
// query parameters appended).
func (a PgMetaAccess) DoRequestRaw(ctx context.Context, method, rawURL string, body io.Reader, opts ...RequestOption) ([]byte, error) {
	cfg := requestConfig{timeout: DefaultTimeout}
	for _, o := range opts {
		o(&cfg)
	}
	return a.doHTTP(ctx, method, rawURL, body, &cfg)
}

func (a PgMetaAccess) doHTTP(ctx context.Context, method, url string, body io.Reader, cfg *requestConfig) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, method, url, body)
	if err != nil {
		return nil, errors.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("apikey", a.ServiceRoleKey)
	req.Header.Set("Authorization", "Bearer "+a.ServiceRoleKey)
	ApplyAttributionHeadersWithContext(ctx, req)
	if body != nil && cfg.contentType == "" {
		cfg.contentType = "application/json"
	}
	if cfg.contentType != "" {
		req.Header.Set("Content-Type", cfg.contentType)
	}
	resp, err := (&http.Client{Timeout: cfg.timeout}).Do(req)
	if err != nil {
		return nil, errors.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, errors.Errorf("failed to read response: %w", err)
	}
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return nil, &StatusError{
			StatusCode: resp.StatusCode,
			Body:       string(respBody),
			RequestID:  requestIDFromHeader(resp.Header),
		}
	}
	return respBody, nil
}
