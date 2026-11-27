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
	"encoding/json"
	"testing"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/byteplus"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/pagination"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// decodeJSON runs the value through the shared toJSON encoder and unmarshals it
// back into a generic map so tests inspect exactly the wire bytes an MCP client
// receives.
func decodeJSON(t *testing.T, v any) map[string]any {
	t.Helper()
	s, err := toJSON(v)
	require.NoError(t, err)
	var decoded map[string]any
	require.NoError(t, json.Unmarshal([]byte(s), &decoded))
	return decoded
}

// assertSharedListEnvelope asserts the top-level shape every MCP list tool now
// emits: the flat envelope items/count/total/limit/offset, matching the CLI's
// `pagination.ListOutput` and the sibling PG CLI, with no resource-specific key
// (projects/workspaces/branches) and no legacy has_more field.
func assertSharedListEnvelope(t *testing.T, decoded map[string]any, wantCount, wantTotal, wantLimit, wantOffset int) {
	t.Helper()
	assert.Contains(t, decoded, "items")
	assert.Equal(t, float64(wantCount), decoded["count"])
	assert.Equal(t, float64(wantTotal), decoded["total"])
	assert.Equal(t, float64(wantLimit), decoded["limit"])
	assert.Equal(t, float64(wantOffset), decoded["offset"])
	// Resource-specific keys and the legacy has_more flag are gone: a machine
	// consumer reads "items" the same way for every list.
	assert.NotContains(t, decoded, "projects")
	assert.NotContains(t, decoded, "workspaces")
	assert.NotContains(t, decoded, "branches")
	assert.NotContains(t, decoded, "has_more")
}

func TestListProjectsEnvelope(t *testing.T) {
	out := pagination.NewListOutput(
		projectViews([]byteplus.Project{{
			ProjectID:   "aidap_demo",
			ProjectName: "demo",
			Owner:       "alice",
		}}),
		0, 1, 3, 10,
	)
	decoded := decodeJSON(t, out)
	assertSharedListEnvelope(t, decoded, 1, 3, 10, 0)
	// next_offset is present because 0+1 < 3.
	assert.Equal(t, float64(1), decoded["next_offset"])

	row := decoded["items"].([]any)[0].(map[string]any)
	// Elements are snake_case, not the SDK's PascalCase (ProjectId, ...).
	assert.Equal(t, "aidap_demo", row["project_id"])
	assert.Equal(t, "demo", row["project_name"])
	assert.Equal(t, "alice", row["owner"])
	assert.NotContains(t, row, "ProjectId")
	assert.NotContains(t, row, "ProjectName")
}

func TestListWorkspacesEnvelope(t *testing.T) {
	base := pagination.NewListOutput(
		[]workspaceView{toWorkspaceView(byteplus.Workspace{
			WorkspaceID:   "ws-1",
			WorkspaceName: "demo",
		})},
		0, 1, 1, 10,
	)
	// The workspaces payload embeds the shared envelope and adds only the
	// skipped_projects diagnostic.
	decoded := decodeJSON(t, workspacesListPayload{ListOutput: base, SkippedProjects: 2})
	assertSharedListEnvelope(t, decoded, 1, 1, 10, 0)
	assert.Equal(t, float64(2), decoded["skipped_projects"])
	// Last page: no next cursor.
	assert.NotContains(t, decoded, "next_offset")

	row := decoded["items"].([]any)[0].(map[string]any)
	assert.Equal(t, "ws-1", row["workspace_id"])
	assert.Equal(t, "demo", row["workspace_name"])
	assert.NotContains(t, row, "WorkspaceId")
}

func TestListBranchesEnvelope(t *testing.T) {
	out := pagination.NewListOutput(
		[]branchView{toBranchView(byteplus.Branch{
			BranchID:   "br-1",
			BranchName: "develop",
		})},
		0, 1, 5, 10,
	)
	decoded := decodeJSON(t, out)
	assertSharedListEnvelope(t, decoded, 1, 5, 10, 0)
	assert.Equal(t, float64(1), decoded["next_offset"])

	row := decoded["items"].([]any)[0].(map[string]any)
	assert.Equal(t, "br-1", row["branch_id"])
	assert.Equal(t, "develop", row["branch_name"])
	assert.NotContains(t, row, "BranchId")
}
