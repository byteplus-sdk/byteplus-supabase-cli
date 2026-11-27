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
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// newDetailGateway serves DescribeWorkspaceDetail and counts the requests, so a
// test can assert the lookup does not retry the same call once per region.
func newDetailGateway(t *testing.T, workspace Workspace) (*httptest.Server, *int) {
	t.Helper()
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		w.Header().Set("Content-Type", "application/json")
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{
			"ResponseMetadata": map[string]any{},
			"Result":           map[string]any{"Workspace": workspace},
		}))
	}))
	t.Cleanup(srv.Close)
	return srv, &calls
}

// findWorkspaceThrough runs the resolver's lookup against srv. FindWorkspace
// itself is this plus ConfigSet.SiteConfig, which TestConfigSetSiteConfig
// covers.
func findWorkspaceThrough(t *testing.T, srv *httptest.Server, workspaceID string, manageable bool) (Workspace, error) {
	t.Helper()
	workspace, err := newTestClient(t, srv).findWorkspace(context.Background(), workspaceID)
	if err != nil || !manageable {
		return workspace, err
	}
	return workspace, RequireManageableEngine(workspace)
}

func TestFindWorkspaceIsOneCall(t *testing.T) {
	// The site's regions share a gateway, so trying the ID once per region — as
	// every command used to — only re-sent the same request.
	srv, calls := newDetailGateway(t, Workspace{
		WorkspaceID: "ws-1",
		EngineType:  EngineTypeSupabase,
		RegionID:    "china-north",
	})

	workspace, err := findWorkspaceThrough(t, srv, "ws-1", true)
	require.NoError(t, err)
	assert.Equal(t, "ws-1", workspace.WorkspaceID)
	assert.Equal(t, 1, *calls)
}

func TestFindWorkspaceNamesUnnamedWorkspaceAfterItsID(t *testing.T) {
	srv, _ := newDetailGateway(t, Workspace{WorkspaceID: "ws-1", EngineType: EngineTypeSupabase})

	workspace, err := findWorkspaceThrough(t, srv, "ws-1", true)
	require.NoError(t, err)
	assert.Equal(t, "ws-1", workspace.WorkspaceName)
}

func TestFindWorkspaceReportsMissingWorkspace(t *testing.T) {
	srv, _ := newDetailGateway(t, Workspace{})

	_, err := findWorkspaceThrough(t, srv, "ws-missing", false)
	assert.ErrorContains(t, err, "project ws-missing not found")
}

func TestFindManageableWorkspaceGatesOnEngine(t *testing.T) {
	t.Run("rejects another engine", func(t *testing.T) {
		srv, _ := newDetailGateway(t, Workspace{WorkspaceID: "ws-pg", EngineType: EngineTypePostgreSQL})

		_, err := findWorkspaceThrough(t, srv, "ws-pg", true)
		// PostgreSQL is not manageable here, so the message must not offer it —
		// the per-command copies of this check said "expected Supabase or
		// PostgreSQL" long after the fork dropped PostgreSQL.
		assert.ErrorContains(t, err, "workspace ws-pg is PostgreSQL, expected Supabase")
		assert.NotContains(t, err.Error(), "or PostgreSQL")
	})

	t.Run("rejects an untagged workspace in its own words", func(t *testing.T) {
		srv, _ := newDetailGateway(t, Workspace{WorkspaceID: "ws-untagged"})

		_, err := findWorkspaceThrough(t, srv, "ws-untagged", true)
		assert.ErrorContains(t, err, "workspace ws-untagged reports no engine type, expected Supabase")
	})

	t.Run("lets the ungated lookup through", func(t *testing.T) {
		srv, _ := newDetailGateway(t, Workspace{WorkspaceID: "ws-pg", EngineType: EngineTypePostgreSQL})

		workspace, err := findWorkspaceThrough(t, srv, "ws-pg", false)
		require.NoError(t, err)
		assert.Equal(t, EngineTypePostgreSQL, workspace.EngineType)
	})
}
