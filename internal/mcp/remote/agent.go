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
	"strings"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/attribution"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// agentAttributionMiddleware binds the calling agent's identity to each request
// context, so backend calls made while handling that request report which agent
// originated them. The identity comes from the MCP client's clientInfo, which the
// client sends once during initialize; the SDK stores it on the session, so later
// requests can read it without re-parsing the handshake.
//
// Without this every hosted caller is indistinguishable: all sessions report the
// same X-Request-From value and the backend cannot tell Trae from Codex.
func agentAttributionMiddleware() mcp.Middleware {
	return func(next mcp.MethodHandler) mcp.MethodHandler {
		return func(ctx context.Context, method string, req mcp.Request) (mcp.Result, error) {
			if agent := agentFromSession(req.GetSession()); agent != "" {
				ctx = attribution.WithAgent(ctx, agent)
			}
			return next(ctx, method, req)
		}
	}
}

// agentFromSession reads the client identity the session's initialize handshake
// reported. It is empty before the handshake completes and for clients that
// send no clientInfo.
func agentFromSession(session mcp.Session) string {
	serverSession, ok := session.(*mcp.ServerSession)
	if !ok {
		return ""
	}
	params := serverSession.InitializeParams()
	if params == nil {
		return ""
	}
	return agentToken(params.ClientInfo)
}

// agentToken formats an MCP Implementation as "name/version", the same shape as
// the client's own identity token. A missing version keeps the bare name rather
// than emitting a trailing slash.
func agentToken(info *mcp.Implementation) string {
	if info == nil {
		return ""
	}
	name := strings.TrimSpace(info.Name)
	if name == "" {
		return ""
	}
	if version := strings.TrimSpace(info.Version); version != "" {
		return name + "/" + version
	}
	return name
}
