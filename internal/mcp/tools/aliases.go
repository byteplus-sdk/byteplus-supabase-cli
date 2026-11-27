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

package tools

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// methodCallTool is the JSON-RPC method for invoking a tool. The SDK keeps its own
// copy of this constant unexported, so we mirror the literal here (matching the wire
// protocol) for the receiving middleware to key on.
const methodCallTool = "tools/call"

// aliasRewriteMiddleware returns a server receiving-middleware that rewrites the tool
// name on an incoming tools/call request from a backward-compatible alias to its
// canonical name. This keeps a renamed tool callable under its old name without
// listing it twice in tools/list (aliases are hidden — only canonical names are
// advertised). The middleware mutates CallToolParamsRaw.Name in place, which is the
// same value the server's dispatcher reads to look the tool up, so the call is routed
// to the canonical handler. Non-tools/call methods and unmapped names pass through
// unchanged.
func aliasRewriteMiddleware(aliases map[string]string) mcp.Middleware {
	return func(next mcp.MethodHandler) mcp.MethodHandler {
		return func(ctx context.Context, method string, req mcp.Request) (mcp.Result, error) {
			if method == methodCallTool {
				if params, ok := req.GetParams().(*mcp.CallToolParamsRaw); ok {
					if canonical, ok := aliases[params.Name]; ok {
						params.Name = canonical
					}
				}
			}
			return next(ctx, method, req)
		}
	}
}
