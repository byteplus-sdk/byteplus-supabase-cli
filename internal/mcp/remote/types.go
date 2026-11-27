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

package remote

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/byteplus"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/mcp/tools"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// This file defines the package's data types and the interfaces that connect
// the AS, the RS, the state store, and the MCP tool layer.

type STSCredentials struct {
	AccessKeyID     string    `json:"access_key_id"`
	SecretAccessKey string    `json:"secret_access_key"`
	SessionToken    string    `json:"session_token"`
	ExpiredTime     time.Time `json:"expired_time"`
}

type ToolProvider interface {
	// Register exposes the tool catalog to one MCP session. The options are that
	// session's resolved policy, which differs per session on a hosted server
	// because it is derived from the MCP URL query string.
	Register(*mcp.Server, tools.Options)
}

type CredentialResolver interface {
	Resolve(context.Context, string, string) (*STSCredentials, error)
}

type ResourceResolver interface {
	Validate(context.Context, map[string]any) error
}

type SigninProvider interface {
	AuthorizeURL(redirectURI, state, challenge string) string
	ExchangeCode(context.Context, string, string, string) (SigninTokens, error)
	Refresh(context.Context, string) (SigninTokens, error)
	ExchangeSTS(context.Context, string, string) (*STSCredentials, error)
	Ready(context.Context) error
}

type ActorTokenProvider interface {
	ActorToken(string) (string, error)
}

// ActorAudienceProvider names the audience an actor JWT must target: the Signin
// token endpoint that will verify it.
type ActorAudienceProvider interface {
	ActorAudience() string
}

type ActorJWKSProvider interface {
	ActorJWKS() map[string]any
}

type SigninTokens struct {
	AccessToken  string
	RefreshToken string
	Subject      string
	ExpiresAt    time.Time
}

type HTTPOptions struct {
	Port        int
	PublicURL   string
	Issuer      string
	TokenTTL    time.Duration
	SessionTTL  time.Duration
	OAuthStore  Store
	Signin      SigninProvider
	Credentials CredentialResolver
	Resources   ResourceResolver
	Tools       ToolProvider
	// SessionOptions are the deployment-level defaults for each MCP session's
	// access policy; the MCP URL query string overrides them per session.
	SessionOptions tools.Options
	HandlerTimeout time.Duration
	Logger         *slog.Logger
}

type Store interface {
	SaveClient(context.Context, *Client) error
	GetClient(context.Context, string) (*Client, bool, error)
	SaveSession(context.Context, *Session) error
	GetSessionByState(context.Context, string) (*Session, bool, error)
	ConsumeSession(context.Context, string) (*Session, bool, error)
	DeleteSession(context.Context, string) error
	SaveToken(context.Context, *Token, string, time.Time) error
	GetToken(context.Context, string) (*Token, bool, error)
	// UpdateSigninSession persists a renewed upstream Signin session on an
	// existing token and, when the MCP refresh mapping is still live, on that
	// mapping too. It must never resurrect a consumed refresh token, and it
	// keeps each entry's existing expiry.
	UpdateSigninSession(context.Context, *Token) error
	ConsumeRefresh(context.Context, string, string) (*Token, bool, error)
	GetSTSCredentials(context.Context, string) (*STSCredentials, bool, error)
	SaveSTSCredentials(context.Context, string, *STSCredentials, time.Duration) error
	TryLock(context.Context, string, time.Duration) (bool, func() error, error)
	Ping(context.Context) error
}

type Client struct {
	ID           string    `json:"client_id"`
	Name         string    `json:"client_name,omitempty"`
	RedirectURIs []string  `json:"redirect_uris"`
	CreatedAt    time.Time `json:"created_at"`
}

type Session struct {
	ID             string
	FlowID         string
	ClientID       string
	State          string
	RedirectURI    string
	Scope          string
	CodeChallenge  string
	SigninState    string
	SigninVerifier string
	SigninToken    SigninTokens
	CreatedAt      time.Time
	ExpiresAt      time.Time
}

type Token struct {
	AccessToken  string
	ClientID     string
	Subject      string
	SigninToken  string
	RefreshToken string
	CreatedAt    time.Time
	ExpiresAt    time.Time
	// SigninRefreshToken and SigninExpiresAt track the upstream Signin session
	// so an expired Signin access token can be renewed instead of forcing the
	// user through authorization again.
	SigninRefreshToken string
	SigninExpiresAt    time.Time
}

// signinTokens rebuilds the Signin session carried by this MCP token.
func (t *Token) signinTokens() SigninTokens {
	return SigninTokens{
		AccessToken:  t.SigninToken,
		RefreshToken: t.SigninRefreshToken,
		ExpiresAt:    t.SigninExpiresAt,
	}
}

type HandlerProvider interface {
	Handler() http.Handler
}

type BytePlusResourceResolver struct {
	WorkspaceRef string
}

func (r BytePlusResourceResolver) Validate(_ context.Context, values map[string]any) error {
	if r.WorkspaceRef == "" {
		return nil
	}
	value, ok := values["workspace_id"].(string)
	if ok && strings.TrimSpace(value) != "" && strings.TrimSpace(value) != r.WorkspaceRef {
		return fmt.Errorf("workspace_id is outside the configured Remote MCP scope")
	}
	return nil
}

// BytePlusToolProvider is the default ToolProvider: it exposes the shared CLI
// tool catalog and adds the hosted transport's error logging.
type BytePlusToolProvider struct{}

func (BytePlusToolProvider) Register(server *mcp.Server, session tools.Options) {
	session.OnToolError = logToolFailure
	tools.RegisterTools(server, session)
}

// logToolFailure records a failed tool call. Tool calls run after the OAuth/STS
// hop, so their failures never reach the signin_token logs; without this the
// AIDAP request id would be lost and the failure would have no correlation
// handle at all.
func logToolFailure(ctx context.Context, tool string, err error) {
	details := byteplus.BytePlusErrorDetailsFromErr(err)
	fields := map[string]any{
		"tool":           tool,
		"error_category": "tool_execution_failed",
	}
	if details.ErrorCode != "" {
		fields["error_code"] = details.ErrorCode
	}
	if details.StatusCode != "" {
		fields["status_code"] = details.StatusCode
	}
	if details.RequestID != "" {
		fields["upstream_request_id"] = details.RequestID
	}
	if details.Message != "" {
		fields["message"] = details.Message
	}
	logEvent(ctx, "tools", "call", "result", "error", fields)
}
