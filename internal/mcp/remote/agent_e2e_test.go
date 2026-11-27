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
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/attribution"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/byteplus"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The whole point of the agent middleware is that a backend call made while
// serving a tool call names the agent that drove it. This drives a real MCP
// handshake and asserts the headers on the outbound request.
func TestAgentFromClientInfoReachesBackendHeaders(t *testing.T) {
	var captured http.Header
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		captured = r.Header.Clone()
		_, _ = w.Write([]byte(`{"ResponseMetadata":{},"Result":{}}`))
	}))
	t.Cleanup(backend.Close)

	t.Cleanup(func() { byteplus.SetRequestSource(byteplus.RequestSourceCLI) })
	byteplus.SetRequestSource(byteplus.RequestSourceMCP)

	server := mcp.NewServer(&mcp.Implementation{Name: "test-remote", Version: "dev"}, nil)
	server.AddReceivingMiddleware(agentAttributionMiddleware())
	mcp.AddTool(server, &mcp.Tool{Name: "probe", Description: "test probe"},
		func(ctx context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, any, error) {
			// Stand in for any backend client: the SDK hook and the data-plane
			// transports both stamp from the request context.
			req, err := http.NewRequestWithContext(ctx, http.MethodGet, backend.URL, nil)
			if err != nil {
				return nil, nil, err
			}
			byteplus.ApplyAttributionHeadersWithContext(ctx, req)
			if _, err := http.DefaultClient.Do(req); err != nil {
				return nil, nil, err
			}
			return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: "ok"}}}, nil, nil
		})

	clientTransport, serverTransport := mcp.NewInMemoryTransports()
	serverSession, err := server.Connect(context.Background(), serverTransport, nil)
	require.NoError(t, err)
	t.Cleanup(func() { _ = serverSession.Close() })

	client := mcp.NewClient(&mcp.Implementation{Name: "Trae", Version: "1.0.0"}, nil)
	clientSession, err := client.Connect(context.Background(), clientTransport, nil)
	require.NoError(t, err)
	t.Cleanup(func() { _ = clientSession.Close() })

	_, err = clientSession.CallTool(context.Background(), &mcp.CallToolParams{
		Name: "probe", Arguments: map[string]any{},
	})
	require.NoError(t, err)

	assert.Equal(t, byteplus.RequestSourceMCP, captured.Get(attribution.HeaderFrom))
	assert.Equal(t, "Trae/1.0.0", captured.Get(attribution.HeaderUserAgent))
	assert.Equal(t, byteplus.RequestSourceMCP+"#Trae/1.0.0", captured.Get(attribution.HeaderSinlarSource))
}
