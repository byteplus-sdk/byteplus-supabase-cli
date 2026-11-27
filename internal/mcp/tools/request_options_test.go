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
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRequestOptionsFromURLOverridesDefaults(t *testing.T) {
	defaults := Options{
		Features:     []string{featureAccount, featureDatabase},
		ReadOnly:     false,
		WorkspaceRef: "default-workspace",
		Region:       "ap-southeast-1",
	}
	req := httptest.NewRequest(http.MethodPost,
		"/mcp?features=database%2Cstorage&read_only=true&region=cn-beijing&workspace_id=ws-url", nil)

	got, err := requestOptionsFromURL(req, defaults)

	require.NoError(t, err)
	assert.Equal(t, []string{"database", "storage"}, got.Features)
	assert.True(t, got.ReadOnly)
	assert.Equal(t, "ws-url", got.WorkspaceRef)
	assert.Equal(t, "cn-beijing", got.Region)
}

func TestRequestOptionsFromURLKeepsDefaultsWhenAbsent(t *testing.T) {
	defaults := Options{
		Features:     []string{featureDatabase},
		ReadOnly:     true,
		WorkspaceRef: "default-workspace",
		Region:       "ap-southeast-1",
	}

	got, err := requestOptionsFromURL(httptest.NewRequest(http.MethodPost, "/mcp", nil), defaults)

	require.NoError(t, err)
	assert.Equal(t, defaults.Features, got.Features)
	assert.True(t, got.ReadOnly)
	assert.Equal(t, defaults.WorkspaceRef, got.WorkspaceRef)
	assert.Equal(t, defaults.Region, got.Region)
}

// An empty features value means "no narrowing", not "enable nothing".
func TestRequestOptionsFromURLEmptyFeaturesFallsBackToAll(t *testing.T) {
	got, err := requestOptionsFromURL(httptest.NewRequest(http.MethodPost, "/mcp?features=", nil), Options{})

	require.NoError(t, err)
	assert.Nil(t, got.Features)
	assert.True(t, newPolicy(got).features[featureDatabase])
}

func TestRequestOptionsFromURLReadOnlySpellings(t *testing.T) {
	for value, want := range map[string]bool{
		"true": true, "1": true, "yes": true, "on": true, "TRUE": true,
		"false": false, "0": false, "no": false, "off": false,
	} {
		got, err := requestOptionsFromURL(
			httptest.NewRequest(http.MethodPost, "/mcp?read_only="+value, nil), Options{})
		require.NoError(t, err, value)
		assert.Equal(t, want, got.ReadOnly, value)
	}
}

func TestRequestOptionsFromURLRejectsInvalidValues(t *testing.T) {
	tests := []struct {
		name string
		path string
		want string
	}{
		{name: "unknown feature", path: "/mcp?features=database%2Cunknown", want: "unsupported features: unknown"},
		{name: "invalid read only", path: "/mcp?read_only=maybe", want: "read_only must be a boolean"},
		{name: "empty workspace", path: "/mcp?workspace_id=", want: "workspace_id must not be empty"},
		{name: "empty region", path: "/mcp?region=", want: "region must not be empty"},
		{name: "unknown region", path: "/mcp?region=not-a-region", want: `unsupported region "not-a-region"`},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := requestOptionsFromURL(httptest.NewRequest(http.MethodPost, test.path, nil), Options{})
			require.Error(t, err)
			assert.Contains(t, err.Error(), test.want)
		})
	}
}

func TestRequestOptionsMiddlewareReturnsBadRequest(t *testing.T) {
	nextCalled := false
	next := http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		nextCalled = true
	})
	handler := RequestOptionsMiddleware(next, Options{})

	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/mcp?read_only=invalid", nil))

	assert.Equal(t, http.StatusBadRequest, recorder.Code)
	assert.Contains(t, recorder.Body.String(), "read_only must be a boolean")
	assert.False(t, nextCalled)
}

func TestRequestOptionsMiddlewarePutsOptionsInContext(t *testing.T) {
	var received Options
	next := http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		received = RequestOptionsFromContext(r.Context(), Options{})
	})
	handler := RequestOptionsMiddleware(next, Options{Features: []string{featureDatabase}})

	handler.ServeHTTP(httptest.NewRecorder(),
		httptest.NewRequest(http.MethodPost, "/mcp?features=storage&read_only=true&region=cn-beijing", nil))

	assert.Equal(t, []string{featureStorage}, received.Features)
	assert.True(t, received.ReadOnly)
	assert.Equal(t, "cn-beijing", received.Region)
}

func TestRequestOptionsFromContextFallsBackToDefaults(t *testing.T) {
	defaults := Options{Features: []string{featureDatabase}}
	assert.Equal(t, defaults, RequestOptionsFromContext(context.Background(), defaults))
}

// Each URL yields an independent server: two sessions in one process must not
// share a policy.
func TestRequestOptionsCreateIndependentSessionServers(t *testing.T) {
	makeSession := func(path string) *mcp.ClientSession {
		options, err := requestOptionsFromURL(httptest.NewRequest(http.MethodPost, path, nil), Options{})
		require.NoError(t, err)
		server := mcp.NewServer(&mcp.Implementation{Name: "session-test", Version: "0"}, nil)
		RegisterTools(server, options)
		serverTransport, clientTransport := mcp.NewInMemoryTransports()
		ss, err := server.Connect(context.Background(), serverTransport, nil)
		require.NoError(t, err)
		t.Cleanup(func() { _ = ss.Close() })
		client := mcp.NewClient(&mcp.Implementation{Name: "session-client", Version: "0"}, nil)
		cs, err := client.Connect(context.Background(), clientTransport, nil)
		require.NoError(t, err)
		t.Cleanup(func() { _ = cs.Close() })
		return cs
	}

	databaseSession := makeSession("/mcp?features=database")
	storageSession := makeSession("/mcp?features=storage")

	require.True(t, listToolNames(t, databaseSession)["execute_sql"])
	require.False(t, listToolNames(t, databaseSession)["list_storage_buckets"])
	require.True(t, listToolNames(t, storageSession)["list_storage_buckets"])
	require.False(t, listToolNames(t, storageSession)["execute_sql"])

	readOnlySession := makeSession("/mcp?features=database&read_only=true")
	require.False(t, listToolNames(t, readOnlySession)["execute_sql"])
	require.True(t, listToolNames(t, readOnlySession)["list_tables"])
}

// A URL-scoped workspace hides the account group, matching the CLI's
// --workspace-ref behaviour.
func TestRequestOptionsWorkspaceScopeHidesAccountTools(t *testing.T) {
	options, err := requestOptionsFromURL(
		httptest.NewRequest(http.MethodPost, "/mcp?workspace_id=ws-url", nil), Options{})
	require.NoError(t, err)
	require.Equal(t, "ws-url", options.WorkspaceRef)

	server := mcp.NewServer(&mcp.Implementation{Name: "session-test", Version: "0"}, nil)
	RegisterTools(server, options)
	serverTransport, clientTransport := mcp.NewInMemoryTransports()
	ss, err := server.Connect(context.Background(), serverTransport, nil)
	require.NoError(t, err)
	t.Cleanup(func() { _ = ss.Close() })
	client := mcp.NewClient(&mcp.Implementation{Name: "session-client", Version: "0"}, nil)
	cs, err := client.Connect(context.Background(), clientTransport, nil)
	require.NoError(t, err)
	t.Cleanup(func() { _ = cs.Close() })

	names := listToolNames(t, cs)
	assert.False(t, names["list_workspaces"], "account tools must be hidden for a workspace-scoped session")
	assert.True(t, names["execute_sql"])
}
