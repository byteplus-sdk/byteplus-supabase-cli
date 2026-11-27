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
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/attribution"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The backend attributes traffic by these two headers, so both the management
// plane (AIDAP/IAM through the SDK) and the branch data plane (pg-meta) must
// carry them; a version missing from one path hides the client's build for
// every command that only uses that path.
func TestManagementRequestsCarryAttributionHeaders(t *testing.T) {
	var header http.Header
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		header = r.Header.Clone()
		_, _ = w.Write([]byte(`{"ResponseMetadata":{},"Result":{}}`))
	}))
	t.Cleanup(srv.Close)

	client := newTestClient(t, srv)
	_, err := client.DescribeComputes(context.Background(), "ws-1", "branch-1", "")
	require.NoError(t, err)

	assert.Equal(t, RequestSourceCLI, header.Get(HeaderFrom))
	assert.Equal(t, RequestVersion(), header.Get(HeaderVersion))
	assert.Equal(t, ClientInfo(), header.Get(HeaderUserAgent))
	assert.Equal(t, SinlarSourceCLI, header.Get(HeaderSinlarSource))
}

func TestDataPlaneRequestsCarryAttributionHeaders(t *testing.T) {
	var header http.Header
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		header = r.Header.Clone()
		_, _ = w.Write([]byte(`[]`))
	}))
	t.Cleanup(srv.Close)

	access := PgMetaAccess{BaseURL: srv.URL, ServiceRoleKey: "service-role-key"}
	_, err := access.DoRequest(context.Background(), http.MethodPost, "postgres/query", nil)
	require.NoError(t, err)

	assert.Equal(t, RequestSourceCLI, header.Get(HeaderFrom))
	assert.Equal(t, RequestVersion(), header.Get(HeaderVersion))
	assert.Equal(t, ClientInfo(), header.Get(HeaderUserAgent))
	assert.Equal(t, SinlarSourceCLI, header.Get(HeaderSinlarSource))
}

// MCP traffic keeps its own source value but reports the same CLI version, so
// the backend can still tell which build served a tool call.
func TestMCPRequestsKeepSourceAndReportVersion(t *testing.T) {
	var header http.Header
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		header = r.Header.Clone()
		_, _ = w.Write([]byte(`{"ResponseMetadata":{},"Result":{}}`))
	}))
	t.Cleanup(srv.Close)
	t.Cleanup(func() { SetRequestSource(RequestSourceCLI) })

	SetRequestSource(RequestSourceMCP)
	client := newTestClient(t, srv)
	_, err := client.DescribeComputes(context.Background(), "ws-1", "branch-1", "")
	require.NoError(t, err)

	assert.Equal(t, RequestSourceMCP, header.Get(HeaderFrom))
	assert.Equal(t, RequestVersion(), header.Get(HeaderVersion))
	assert.Equal(t, ClientInfo(), header.Get(HeaderUserAgent))
	assert.Equal(t, RequestSourceMCP, header.Get(HeaderSinlarSource))
}

// A hosted MCP tool call carries the agent's identity on its context, and the
// management plane must report it rather than the generic MCP server token.
func TestManagementRequestsReportAgentFromContext(t *testing.T) {
	var header http.Header
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		header = r.Header.Clone()
		_, _ = w.Write([]byte(`{"ResponseMetadata":{},"Result":{}}`))
	}))
	t.Cleanup(srv.Close)
	t.Cleanup(func() { SetRequestSource(RequestSourceCLI) })

	SetRequestSource(RequestSourceMCP)
	ctx := attribution.WithAgent(context.Background(), "Trae/1.0.0")
	client := newTestClient(t, srv)
	_, err := client.DescribeComputes(ctx, "ws-1", "branch-1", "")
	require.NoError(t, err)

	assert.Equal(t, RequestSourceMCP, header.Get(HeaderFrom))
	assert.Equal(t, "Trae/1.0.0", header.Get(HeaderUserAgent))
	assert.Equal(t, RequestSourceMCP+"#Trae/1.0.0", header.Get(HeaderSinlarSource))
}

func TestRequestVersionFallsBackToDev(t *testing.T) {
	original := utils.Version
	t.Cleanup(func() { utils.Version = original })

	utils.Version = "1.2.3"
	assert.Equal(t, "1.2.3", RequestVersion())

	utils.Version = "  "
	assert.Equal(t, VersionDev, RequestVersion())
}

// The SDK's own User-Agent token only names the Go SDK, so a request has to
// lead with the CLI identity for the backend to recognise it as CLI traffic.
// The SDK appends its token afterwards, so both must survive.
func TestManagementUserAgentLeadsWithCLI(t *testing.T) {
	var agent string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		agent = r.Header.Get("User-Agent")
		_, _ = w.Write([]byte(`{"ResponseMetadata":{},"Result":{}}`))
	}))
	t.Cleanup(srv.Close)

	client := newTestClient(t, srv)
	_, err := client.DescribeComputes(context.Background(), "ws-1", "branch-1", "")
	require.NoError(t, err)

	assert.True(t, strings.HasPrefix(agent, UserAgent()+" "), "want CLI token first, got %q", agent)
	assert.Contains(t, agent, "byteplus-go-sdk-v2/", "SDK token must not be dropped")
}

// The data plane builds its own requests, so without the helper it falls back
// to Go's default agent and looks like an unknown client.
func TestDataPlaneUserAgentIdentifiesCLI(t *testing.T) {
	var agent string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		agent = r.Header.Get("User-Agent")
		_, _ = w.Write([]byte(`[]`))
	}))
	t.Cleanup(srv.Close)

	access := PgMetaAccess{BaseURL: srv.URL, ServiceRoleKey: "service-role-key"}
	_, err := access.DoRequest(context.Background(), http.MethodPost, "postgres/query", nil)
	require.NoError(t, err)

	assert.Equal(t, UserAgent(), agent)
}

func TestApplyAttributionHeadersKeepsExistingUserAgent(t *testing.T) {
	req, err := http.NewRequest(http.MethodGet, "https://example.com", nil)
	require.NoError(t, err)
	req.Header.Set("User-Agent", "SupabaseCLI/1.2.3")

	ApplyAttributionHeaders(req)

	assert.Equal(t, "SupabaseCLI/1.2.3", req.Header.Get("User-Agent"))
	assert.Equal(t, RequestSource(), req.Header.Get(HeaderFrom))
	assert.Equal(t, RequestVersion(), req.Header.Get(HeaderVersion))
	// X-User-Agent is the copy the backend reads when a proxy has rewritten
	// User-Agent, so it must identify the CLI even when User-Agent does not.
	assert.Equal(t, ClientInfo(), req.Header.Get(HeaderUserAgent))
}
