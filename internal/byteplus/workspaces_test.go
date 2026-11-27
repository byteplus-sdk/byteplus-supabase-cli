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
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestListWorkspacesFiltersServerSide(t *testing.T) {
	// The gateway filters by DBEngineVersion before it paginates, so a mixed set
	// is reduced to Supabase before Limit/Offset apply: Total is the Supabase
	// count only, and PostgreSQL rows never occupy a page slot.
	all := []Workspace{
		{WorkspaceID: "supabase-0", EngineType: EngineTypeSupabase, EngineVersion: engineVersionSupabase124, RegionID: "cn"},
		{WorkspaceID: "postgres-0", EngineType: EngineTypePostgreSQL, EngineVersion: "PostgreSQL_17", RegionID: "cn"},
		{WorkspaceID: "supabase-1", EngineType: EngineTypeSupabase, EngineVersion: engineVersionSupabase124, RegionID: "cn"},
		{WorkspaceID: "postgres-1", EngineType: EngineTypePostgreSQL, EngineVersion: "PostgreSQL_17", RegionID: "cn"},
		{WorkspaceID: "supabase-2", EngineType: EngineTypeSupabase, EngineVersion: engineVersionSupabase124, RegionID: "cn"},
	}
	srv, requests := newWorkspaceGateway(t, all)
	client := newTestClient(t, srv)

	first, err := client.ListWorkspaces(context.Background(), ListWorkspacesParams{Limit: 2})
	require.NoError(t, err)
	// Total counts the 3 Supabase rows only, never the 2 PostgreSQL ones.
	assert.Equal(t, 3, first.Total)
	assert.Equal(t, 2, first.Count)
	require.Len(t, first.Workspaces, 2)
	assert.Equal(t, "supabase-0", first.Workspaces[0].WorkspaceID)
	assert.Equal(t, "supabase-1", first.Workspaces[1].WorkspaceID)
	// One native call: Limit/Offset went straight to the gateway.
	require.Len(t, *requests, 1)
	assert.Equal(t, supabaseEngineFilterValue(), (*requests)[0].EngineFilter)

	next, err := client.ListWorkspaces(context.Background(), ListWorkspacesParams{Limit: 2, Offset: 2})
	require.NoError(t, err)
	assert.Equal(t, 3, next.Total)
	require.Len(t, next.Workspaces, 1)
	assert.Equal(t, "supabase-2", next.Workspaces[0].WorkspaceID)
}

// describeWorkspacesRequest is the part of the request body these tests assert
// on: what the CLI asked the gateway for, including the DBEngineVersion filter.
type describeWorkspacesRequest struct {
	Limit        int    `json:"Limit"`
	Offset       int    `json:"Offset"`
	EngineFilter string `json:"-"`
}

// newWorkspaceGateway serves DescribeWorkspaces out of workspaces, applying the
// DBEngineVersion filter server-side (like the real gateway) before honouring
// Limit/Offset, and records every request it saw.
func newWorkspaceGateway(t *testing.T, workspaces []Workspace) (*httptest.Server, *[]describeWorkspacesRequest) {
	t.Helper()
	var requests []describeWorkspacesRequest
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Limit   int `json:"Limit"`
			Offset  int `json:"Offset"`
			Filters []struct {
				Name  string `json:"Name"`
				Value string `json:"Value"`
			} `json:"Filters"`
		}
		require.NoError(t, json.NewDecoder(r.Body).Decode(&body))

		engineFilter := ""
		for _, f := range body.Filters {
			if f.Name == "DBEngineVersion" {
				engineFilter = f.Value
			}
		}
		requests = append(requests, describeWorkspacesRequest{Limit: body.Limit, Offset: body.Offset, EngineFilter: engineFilter})

		// Filter by DBEngineVersion (comma-separated, exact match) before paging.
		wanted := map[string]bool{}
		if engineFilter != "" {
			for _, v := range splitCSV(engineFilter) {
				wanted[v] = true
			}
		}
		matched := make([]Workspace, 0, len(workspaces))
		for _, ws := range workspaces {
			if len(wanted) == 0 || wanted[ws.EngineVersion] {
				matched = append(matched, ws)
			}
		}

		page := []Workspace{}
		for i := body.Offset; i < len(matched) && len(page) < body.Limit; i++ {
			page = append(page, matched[i])
		}
		w.Header().Set("Content-Type", "application/json")
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{
			"ResponseMetadata": map[string]any{},
			"Result":           map[string]any{"Total": len(matched), "Workspaces": page},
		}))
	}))
	t.Cleanup(srv.Close)
	return srv, &requests
}

func splitCSV(s string) []string {
	var out []string
	for _, part := range strings.Split(s, ",") {
		if part != "" {
			out = append(out, part)
		}
	}
	return out
}

func supabaseWorkspaces(region string, count int) []Workspace {
	workspaces := make([]Workspace, count)
	for i := range workspaces {
		workspaces[i] = Workspace{
			WorkspaceID:   fmt.Sprintf("%s-%d", region, i),
			EngineType:    EngineTypeSupabase,
			EngineVersion: engineVersionSupabase124,
			RegionID:      region,
			WorkspaceName: fmt.Sprintf("ws-%s-%d", region, i),
		}
	}
	return workspaces
}

func TestListWorkspacesIsSiteWide(t *testing.T) {
	// Both regions belong to site "cn" and are served by this one gateway, so a
	// page is the first --limit workspaces of the whole site, in order.
	all := append(supabaseWorkspaces("cn", 3), supabaseWorkspaces("china-north", 3)...)
	srv, _ := newWorkspaceGateway(t, all)

	result, err := newTestClient(t, srv).ListWorkspaces(context.Background(), ListWorkspacesParams{Limit: 4})
	require.NoError(t, err)

	assert.Equal(t, 6, result.Total)
	assert.Equal(t, 4, result.Count)
	require.Len(t, result.Workspaces, 4)
	assert.Equal(t, "cn-0", result.Workspaces[0].WorkspaceID)
	assert.Equal(t, "china-north-0", result.Workspaces[3].WorkspaceID)
}

func TestListWorkspacesOffsetIsStable(t *testing.T) {
	// Consecutive pages have to partition the list: every workspace exactly
	// once, in order, with no repeats across the page boundary.
	all := append(supabaseWorkspaces("cn", 4), supabaseWorkspaces("china-north", 4)...)
	srv, _ := newWorkspaceGateway(t, all)
	client := newTestClient(t, srv)

	var seen []string
	for offset := 0; offset < len(all); offset += 3 {
		page, err := client.ListWorkspaces(context.Background(), ListWorkspacesParams{Limit: 3, Offset: offset})
		require.NoError(t, err)
		for _, workspace := range page.Workspaces {
			seen = append(seen, workspace.WorkspaceID)
		}
	}

	expected := make([]string, 0, len(all))
	for _, workspace := range all {
		expected = append(expected, workspace.WorkspaceID)
	}
	assert.Equal(t, expected, seen)
}

func TestListWorkspacesIsOneNativeCall(t *testing.T) {
	// The gateway filters and paginates server-side, so one --limit page is one
	// request: Limit/Offset and the DBEngineVersion filter go straight through.
	srv, requests := newWorkspaceGateway(t, supabaseWorkspaces("cn", 250))

	result, err := newTestClient(t, srv).ListWorkspaces(context.Background(), ListWorkspacesParams{Limit: 10, Offset: 20})
	require.NoError(t, err)

	assert.Equal(t, 250, result.Total)
	require.Len(t, result.Workspaces, 10)
	assert.Equal(t, "cn-20", result.Workspaces[0].WorkspaceID)
	require.Len(t, *requests, 1)
	assert.Equal(t, describeWorkspacesRequest{Limit: 10, Offset: 20, EngineFilter: supabaseEngineFilterValue()}, (*requests)[0])
}
