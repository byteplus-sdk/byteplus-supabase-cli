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

// Package mcp implements the `byteplus-supabase-cli mcp serve` command: a Model Context
// Protocol server that exposes the CLI's BytePlus Supabase (aidap) capabilities as
// MCP tools.
//
// Tools are thin adapters over the CLI's existing Run() functions and the shared
// byteplus.Client, keeping MCP and CLI commands in sync from a single source of
// truth rather than reimplementing AIDAP access as the legacy Python server did.
//
// Only stdio transport is implemented: an MCP client spawns this binary and exchanges
// newline-delimited JSON-RPC over stdin/stdout. stdout carries the protocol stream
// only; all logs go to stderr.
package tools

import "context"

// Options configures the MCP server.
//
// The access-policy fields mirror the configuration surface of the legacy Python
// server (FEATURES / READ_ONLY / DISABLED_TOOLS / WORKSPACE_REF) so the full tool
// set can be filled in under the same gating without changing the struct.
type Options struct {
	// ReadOnly hides all mutating tools, exposing only read-only tools.
	ReadOnly bool
	// Features is the set of feature groups to enable; empty means the default set.
	Features []string
	// DisabledTools is the denylist of tool names, applied after all other policy checks.
	DisabledTools []string
	// WorkspaceRef hard-scopes the server to a single workspace: the account group is
	// hidden and workspace-constrained tools are fixed to that target.
	WorkspaceRef string
	// Region hard-scopes the server to a single BytePlus region. Every tool call is
	// pinned to it, and a call that names a different region is rejected instead of
	// silently running somewhere else. Empty means no regional boundary: the region
	// comes from the tool input, then the credentials, then the default.
	Region string
	// ServiceCode is the ServiceCode declared when the Signin OAuth client was
	// registered. Calls made with Signin-issued STS must send it as callerService
	// so the gateway can match the token's openapi scope to the calling service.
	ServiceCode string
	// Debug raises the server log level to debug (output goes to stderr).
	Debug bool
	// OnToolError observes a failed tool call. It exists so a hosted transport can
	// log the upstream request id without this package depending on that
	// transport's logging envelope.
	OnToolError func(ctx context.Context, tool string, err error)
}
