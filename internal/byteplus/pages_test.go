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

func TestPagesControlPlaneActionsUseDocumentedContracts(t *testing.T) {
	type call struct {
		action string
		body   map[string]interface{}
	}
	var calls []call
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		action := r.URL.Query().Get("Action")
		var body map[string]interface{}
		_ = json.NewDecoder(r.Body).Decode(&body)
		calls = append(calls, call{action: action, body: body})
		w.Header().Set("Content-Type", "application/json")
		result := map[string]interface{}{}
		switch action {
		case "ListPagesProject":
			result["Total"] = 1
			result["PageNumber"] = 1
			result["PageSize"] = 20
			result["Projects"] = []map[string]interface{}{{
				"PagesProjectId": "bpck4e94gd", "PagesProjectName": "nextjs-supabase",
				"Status": "DeploySuccess", "LatestDeploy": "eq1d3a26mp",
				"PreviewDomain": "site.example.com",
			}}
		case "DescribePagesBinding":
			result["Binding"] = map[string]interface{}{
				"WorkspaceId": "ws-1", "BranchId": "br-1", "PagesProjectId": "bpck4e94gd",
				"EnvVarNames": []string{"SUPABASE_URL", "SUPABASE_ANON_KEY"}, "FrameworkPrefix": "NEXT_PUBLIC_",
			}
			result["PagesProject"] = map[string]interface{}{
				"PagesProjectId": "bpck4e94gd", "PagesProjectName": "nextjs-supabase", "Status": "DeploySuccess",
			}
		}
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"ResponseMetadata": map[string]interface{}{"RequestId": "request-1"},
			"Result":           result,
		})
	}))
	defer srv.Close()

	client := newTestClient(t, srv)
	ctx := context.Background()

	list, err := client.ListPagesProjects(ctx, "nextjs", 20, 0)
	require.NoError(t, err)
	assert.Equal(t, 1, list.Total)
	require.Len(t, list.Projects, 1)
	assert.Equal(t, "bpck4e94gd", list.Projects[0].PagesProjectID)
	assert.Equal(t, "eq1d3a26mp", list.Projects[0].LatestDeploy)

	binding, err := client.DescribePagesBinding(ctx, "ws-1", "br-1")
	require.NoError(t, err)
	assert.Equal(t, "bpck4e94gd", binding.Binding.PagesProjectID)
	assert.Equal(t, []string{"SUPABASE_URL", "SUPABASE_ANON_KEY"}, binding.Binding.EnvVarNames)
	assert.Equal(t, "NEXT_PUBLIC_", binding.Binding.FrameworkPrefix)

	require.NoError(t, client.BindPagesProject(ctx, BindPagesProjectParams{
		WorkspaceID: "ws-1", BranchID: "br-1", PagesProjectID: "bpck4e94gd",
		CustomPrefix: "BRANCH2_", FrameworkPrefix: "VITE_",
	}))
	require.NoError(t, client.UnbindPagesProject(ctx, "ws-1", "br-1"))
	require.NoError(t, client.SyncPagesDeployEnvVars(ctx, "ws-1", "br-1", "bpck4e94gd"))

	require.Len(t, calls, 5)
	assert.Equal(t, "ListPagesProject", calls[0].action)
	assert.Equal(t, "nextjs", calls[0].body["Name"])
	assert.Equal(t, float64(1), calls[0].body["PageNumber"])
	assert.Equal(t, float64(20), calls[0].body["PageSize"])
	// ListPagesProject is account-scoped: it must not carry a workspace filter.
	assert.NotContains(t, calls[0].body, "WorkspaceId")

	assert.Equal(t, "DescribePagesBinding", calls[1].action)
	assert.Equal(t, "ws-1", calls[1].body["WorkspaceId"])
	assert.Equal(t, "br-1", calls[1].body["BranchId"])

	assert.Equal(t, "BindPagesProject", calls[2].action)
	assert.Equal(t, "bpck4e94gd", calls[2].body["PagesProjectId"])
	assert.Equal(t, "BRANCH2_", calls[2].body["CustomPrefix"])
	assert.Equal(t, "VITE_", calls[2].body["FrameworkPrefix"])

	assert.Equal(t, "UnbindPagesProject", calls[3].action)
	assert.Equal(t, "ws-1", calls[3].body["WorkspaceId"])

	assert.Equal(t, "SyncPagesDeployEnvVars", calls[4].action)
	assert.Equal(t, "bpck4e94gd", calls[4].body["PagesProjectId"])
}

func TestBindPagesProjectOmitsEmptyPrefixes(t *testing.T) {
	var body map[string]interface{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewDecoder(r.Body).Decode(&body)
		_, _ = w.Write([]byte(`{"ResponseMetadata":{"RequestId":"r"},"Result":{}}`))
	}))
	defer srv.Close()

	client := newTestClient(t, srv)
	require.NoError(t, client.BindPagesProject(context.Background(), BindPagesProjectParams{
		WorkspaceID: "ws-1", BranchID: "br-1", PagesProjectID: "proj-1",
	}))
	assert.NotContains(t, body, "CustomPrefix")
	assert.NotContains(t, body, "FrameworkPrefix")
}
