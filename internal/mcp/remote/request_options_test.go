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
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/mcp/tools"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// bearerClient adds the session's access token to every request so the MCP SDK
// client can talk to the OAuth-protected /mcp endpoint.
type bearerClient struct {
	token string
	base  http.RoundTripper
}

func (c bearerClient) RoundTrip(r *http.Request) (*http.Response, error) {
	r.Header.Set("Authorization", "Bearer "+c.token)
	return c.base.RoundTrip(r)
}

// connectRemoteSession opens one MCP session against the hosted handler at the
// given URL path, which is how a client selects its per-session policy.
func connectRemoteSession(t *testing.T, serverURL, path, token string) *mcp.ClientSession {
	t.Helper()
	client := mcp.NewClient(&mcp.Implementation{Name: "remote-test", Version: "0"}, nil)
	session, err := client.Connect(context.Background(), &mcp.StreamableClientTransport{
		Endpoint:   serverURL + path,
		HTTPClient: &http.Client{Transport: bearerClient{token: token, base: http.DefaultTransport}},
	}, nil)
	require.NoError(t, err)
	t.Cleanup(func() { _ = session.Close() })
	return session
}

func newRemoteTestServer(t *testing.T, defaults tools.Options) (string, string) {
	t.Helper()
	store := NewMemoryStore()
	saveTestToken(t, store, "mcp-access", "signin-access")
	handler, err := NewHandler(HTTPOptions{
		PublicURL:      "https://mcp.example/mcp",
		Issuer:         "https://mcp.example",
		OAuthStore:     store,
		Signin:         &countingSignin{},
		SessionOptions: defaults,
	}, nil)
	require.NoError(t, err)
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	return server.URL, "mcp-access"
}

func listRemoteToolNames(t *testing.T, session *mcp.ClientSession) map[string]bool {
	t.Helper()
	result, err := session.ListTools(context.Background(), nil)
	require.NoError(t, err)
	names := make(map[string]bool, len(result.Tools))
	for _, tool := range result.Tools {
		names[tool.Name] = true
	}
	return names
}

// decodeToolText unmarshals a tool result's text content into out.
func decodeToolText(t *testing.T, result *mcp.CallToolResult, out any) error {
	t.Helper()
	var text string
	for _, content := range result.Content {
		if typed, ok := content.(*mcp.TextContent); ok {
			text += typed.Text
		}
	}
	return json.Unmarshal([]byte(text), out)
}

// The URL query string must actually change the session's tool catalog: this is
// the contract callers rely on when they paste features/read_only into the URL.
func TestRemoteURLParametersScopeEachSession(t *testing.T) {
	serverURL, token := newRemoteTestServer(t, tools.Options{})

	databaseSession := connectRemoteSession(t, serverURL, "/mcp?features=database", token)
	databaseTools := listRemoteToolNames(t, databaseSession)
	assert.True(t, databaseTools["execute_sql"])
	assert.False(t, databaseTools["list_storage_buckets"])

	readOnlySession := connectRemoteSession(t, serverURL, "/mcp?features=database&read_only=true", token)
	readOnlyTools := listRemoteToolNames(t, readOnlySession)
	assert.False(t, readOnlyTools["execute_sql"], "read_only must hide write tools")
	assert.True(t, readOnlyTools["list_tables"])

	storageSession := connectRemoteSession(t, serverURL, "/mcp?features=storage", token)
	storageTools := listRemoteToolNames(t, storageSession)
	assert.True(t, storageTools["list_storage_buckets"])
	assert.False(t, storageTools["execute_sql"])
}

// workspace_id in the URL hard-binds the session, so the account group disappears.
func TestRemoteURLWorkspaceScope(t *testing.T) {
	serverURL, token := newRemoteTestServer(t, tools.Options{})

	session := connectRemoteSession(t, serverURL, "/mcp?workspace_id=ws-url", token)
	names := listRemoteToolNames(t, session)
	assert.False(t, names["list_workspaces"])
	assert.True(t, names["execute_sql"])
}

// Deployment defaults apply when the URL carries no parameters, and the URL
// overrides them when it does.
func TestRemoteURLOverridesDeploymentDefaults(t *testing.T) {
	serverURL, token := newRemoteTestServer(t, tools.Options{
		Features: []string{"database"},
		ReadOnly: true,
	})

	inherited := listRemoteToolNames(t, connectRemoteSession(t, serverURL, "/mcp", token))
	assert.False(t, inherited["execute_sql"], "deployment read-only default must apply")
	assert.True(t, inherited["list_tables"])

	overridden := listRemoteToolNames(t,
		connectRemoteSession(t, serverURL, "/mcp?features=database&read_only=false", token))
	assert.True(t, overridden["execute_sql"], "URL read_only=false must override the default")
}

// health_check reports the session scope so callers can verify what took effect.
func TestRemoteHealthCheckReportsSessionScope(t *testing.T) {
	serverURL, token := newRemoteTestServer(t, tools.Options{})
	session := connectRemoteSession(t, serverURL,
		"/mcp?features=database&region=cn-beijing&workspace_id=ws-url", token)

	result, err := session.CallTool(context.Background(), &mcp.CallToolParams{
		Name: "health_check", Arguments: map[string]any{},
	})
	require.NoError(t, err)
	require.False(t, result.IsError)

	var out struct {
		Features    []string `json:"features"`
		ReadOnly    bool     `json:"read_only"`
		Region      string   `json:"region"`
		WorkspaceID string   `json:"workspace_id"`
	}
	require.NoError(t, decodeToolText(t, result, &out))
	assert.Equal(t, []string{"database"}, out.Features)
	assert.Equal(t, "cn-beijing", out.Region)
	assert.Equal(t, "ws-url", out.WorkspaceID)
}

// A malformed parameter fails the session with 400 instead of surfacing later as
// a confusing per-tool error.
func TestRemoteURLInvalidParameterReturnsBadRequest(t *testing.T) {
	serverURL, token := newRemoteTestServer(t, tools.Options{})

	for _, path := range []string{
		"/mcp?read_only=maybe",
		"/mcp?features=unknown",
		"/mcp?region=",
		"/mcp?workspace_id=",
	} {
		request, err := http.NewRequest(http.MethodPost, serverURL+path, nil)
		require.NoError(t, err)
		request.Header.Set("Authorization", "Bearer "+token)
		response, err := http.DefaultClient.Do(request)
		require.NoError(t, err)
		require.Equal(t, http.StatusBadRequest, response.StatusCode, path)
		_ = response.Body.Close()
	}
}
