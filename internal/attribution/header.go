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

// Package attribution stamps the BytePlus gateway attribution headers on
// outbound requests.
//
// It deliberately has no dependencies on the rest of the CLI. The data-plane
// clients (sandbox, AI Gateway) talk to the same branch gateway as pg-meta, so
// they need the same headers, but importing internal/byteplus would drag the
// whole management-plane dependency tree into them.
package attribution

import (
	"context"
	"net/http"
	"strings"
)

const (
	// HeaderFrom is the request-source header the backend reads to attribute traffic.
	HeaderFrom = "X-Request-From"
	// HeaderVersion carries the CLI build version next to HeaderFrom. Clients do
	// not upgrade promptly, so the backend needs the version to tell a stale
	// client apart from a current one when diagnosing a report.
	HeaderVersion = "X-Request-From-Version"
	// HeaderUserAgent mirrors the client's own identity. It exists because the
	// standard User-Agent header is routinely rewritten or dropped by proxies,
	// so the backend needs a copy it can trust when identifying the client.
	HeaderUserAgent = "X-User-Agent"
	// HeaderSinlarSource is the creation-source header the backend reads to
	// record which client created a resource. Unlike HeaderFrom, which is a
	// traffic-attribution value, this one is persisted on the created resource.
	HeaderSinlarSource = "X-Sinlar-Request-Source"
	// SinlarSourceCLI is the creation source recorded for resources this CLI
	// creates. MCP traffic reports SourceMCP prefixed with the calling agent
	// instead (see Config.SinlarSource).
	SinlarSourceCLI = "byteplus-supabase-cli"

	// SourceCLI marks interactive CLI traffic (the default). The in-CLI stdio
	// MCP server reports this too: it runs on the user's machine on behalf of
	// the CLI, so the backend treats it as CLI traffic.
	SourceCLI = "byteplus-supabase-cli"
	// SourceMCP marks traffic from the hosted Remote MCP server.
	SourceMCP = "byteplus-supabase-mcp"

	// VersionDev is reported when no version was stamped (source builds).
	VersionDev = "dev"

	// agentSeparator separates the client source from the calling agent in
	// X-Sinlar-Request-Source, e.g. "byteplus-supabase-mcp#Trae/1.0.0".
	agentSeparator = "#"
)

// agentContextKey carries the identity of the agent that originated a request.
type agentContextKey struct{}

// WithAgent binds the calling agent's identity (the MCP client's clientInfo
// token, e.g. "Trae/1.0.0") to ctx. Requests built from that context report it
// in X-User-Agent and, prefixed with the source, in X-Sinlar-Request-Source.
// A blank agent leaves ctx untouched.
func WithAgent(ctx context.Context, agent string) context.Context {
	if trimmed := strings.TrimSpace(agent); trimmed != "" {
		return context.WithValue(ctx, agentContextKey{}, trimmed)
	}
	return ctx
}

// AgentFromContext returns the identity of the agent that originated the
// request. It is empty for CLI traffic, which has no calling agent.
func AgentFromContext(ctx context.Context) string {
	agent, _ := ctx.Value(agentContextKey{}).(string)
	return agent
}

// Config is the attribution identity stamped onto requests. It is passed in
// rather than read from a package-level variable so this package stays free of
// build-stamp plumbing: the version comes from internal/utils.Version, which
// the release ldflags already target.
type Config struct {
	// Source is the request-source value; empty falls back to SourceCLI.
	Source string
	// Version is the CLI build version; empty falls back to VersionDev.
	Version string
	// Agent is the calling agent's identity token, e.g. "Trae/1.0.0", taken from
	// the MCP client's clientInfo. Empty for traffic that no agent originated.
	Agent string
}

// resolved returns the config with empty fields replaced by their defaults.
func (c Config) resolved() Config {
	if trimmed := strings.TrimSpace(c.Source); trimmed != "" {
		c.Source = trimmed
	} else {
		c.Source = SourceCLI
	}
	if trimmed := strings.TrimSpace(c.Version); trimmed != "" {
		c.Version = trimmed
	} else {
		c.Version = VersionDev
	}
	c.Agent = strings.TrimSpace(c.Agent)
	return c
}

// ClientToken returns this client's own identity: source and build version.
func (c Config) ClientToken() string {
	c = c.resolved()
	return c.Source + "/" + c.Version
}

// UserAgent returns the client identification token for this config. Traffic an
// agent originated reports the agent instead, so the backend can tell Trae from
// Codex rather than seeing every hosted caller as the same MCP server.
func (c Config) UserAgent() string {
	c = c.resolved()
	if c.Agent != "" {
		return c.Agent
	}
	return c.ClientToken()
}

// SinlarSource returns the creation source recorded on resources this client
// creates. Agent-originated traffic appends the agent so a resource created
// through a hosted MCP session names both the server and the agent behind it.
func (c Config) SinlarSource() string {
	c = c.resolved()
	if c.Agent != "" {
		return c.Source + agentSeparator + c.Agent
	}
	return c.Source
}

// Apply stamps the attribution headers on a request bound for the BytePlus
// gateway. Every client that talks to the gateway (management or data plane)
// goes through it so the backend sees the same attribution regardless of the
// path a command took.
//
// User-Agent is only stamped when the caller left it empty: the SDK appends its
// own token after this value, and the Storage client already sets its own
// SupabaseCLI/... agent that must not be overwritten. X-User-Agent always
// carries this client's identity even when the caller set its own User-Agent,
// because it is the copy the backend reads when a proxy has rewritten the
// standard header.
func (c Config) Apply(req *http.Request) {
	if req == nil {
		return
	}
	c = c.resolved()
	req.Header.Set(HeaderFrom, c.Source)
	req.Header.Set(HeaderVersion, c.Version)
	req.Header.Set(HeaderSinlarSource, c.SinlarSource())
	if req.Header.Get("User-Agent") == "" {
		req.Header.Set("User-Agent", c.UserAgent())
	}
	req.Header.Set(HeaderUserAgent, c.UserAgent())
}

// ApplyWithContext stamps the attribution headers, taking the calling agent
// from ctx when the Config does not already name one. Request builders that
// carry the originating tool call's context use this so agent-originated
// traffic is attributed even though the Config was created before the agent
// was known.
func (c Config) ApplyWithContext(ctx context.Context, req *http.Request) {
	if c.Agent == "" {
		c.Agent = AgentFromContext(ctx)
	}
	c.Apply(req)
}
