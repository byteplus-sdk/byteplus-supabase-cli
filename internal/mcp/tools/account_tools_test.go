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
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAccountGroupListed(t *testing.T) {
	cs := connect(t, Options{Features: []string{featureAccount}})
	names := listToolNames(t, cs)
	for _, n := range []string{"list_projects", "list_workspaces", "get_workspace", "create_workspace", "stop_workspace", "start_workspace", "set_workspace_deletion_protection", "delete_workspace"} {
		assert.True(t, names[n], "expected %s to be listed", n)
	}
	// The old names are kept callable as aliases but must NOT be advertised in tools/list.
	assert.False(t, names["pause_workspace"], "pause_workspace alias must be hidden from the catalog")
	assert.False(t, names["restore_workspace"], "restore_workspace alias must be hidden from the catalog")
}

func TestAccountReadOnlyHidesMutating(t *testing.T) {
	cs := connect(t, Options{ReadOnly: true, Features: []string{featureAccount}})
	names := listToolNames(t, cs)
	// Read tools are kept.
	assert.True(t, names["list_projects"])
	assert.True(t, names["list_workspaces"])
	assert.True(t, names["get_workspace"])
	// Write tools are hidden.
	assert.False(t, names["create_workspace"])
	assert.False(t, names["stop_workspace"])
	assert.False(t, names["start_workspace"])
	assert.False(t, names["set_workspace_deletion_protection"])
	assert.False(t, names["delete_workspace"])
}

// TestDeleteWorkspaceRequiresWorkspaceID verifies that, when not bound to a workspace,
// an empty workspace_id is rejected before any network call (preventing accidental
// deletion of a default or unspecified workspace).
func TestDeleteWorkspaceRequiresWorkspaceID(t *testing.T) {
	p := newPolicy(Options{Features: []string{featureAccount}})
	_, err := deleteWorkspace(context.Background(), &p, workspaceTarget{WorkspaceID: "  "})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "workspace_id is required")
}

// TestDeleteWorkspaceHiddenWhenWorkspaceScoped verifies that when the server is hard-scoped
// to a single workspace, the entire account group (including delete_workspace) is hidden,
// preventing deletion of other workspaces.
func TestDeleteWorkspaceHiddenWhenWorkspaceScoped(t *testing.T) {
	cs := connect(t, Options{WorkspaceRef: "ws-fixed", Features: []string{featureAccount, featureDatabase}})
	names := listToolNames(t, cs)
	assert.False(t, names["delete_workspace"], "delete_workspace must be hidden under workspace scope")
}

// TestSetDeletionProtectionRequiresEnabled 校验:漏传 enabled 时在任何网络调用前被拒绝,
// 不会因字段缺省被当成关闭保护。
func TestSetDeletionProtectionRequiresEnabled(t *testing.T) {
	p := newPolicy(Options{Features: []string{featureAccount}})
	_, err := setWorkspaceDeletionProtection(context.Background(), &p, setDeletionProtectionInput{WorkspaceID: "ws-1"})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "enabled is required")
}

// TestSetDeletionProtectionRequiresWorkspaceID 校验:enabled 已传但 workspace_id 为空时,
// 在任何网络调用前被拒绝。
func TestSetDeletionProtectionRequiresWorkspaceID(t *testing.T) {
	p := newPolicy(Options{Features: []string{featureAccount}})
	enabled := false
	_, err := setWorkspaceDeletionProtection(context.Background(), &p, setDeletionProtectionInput{WorkspaceID: "  ", Enabled: &enabled})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "workspace_id is required")
}

func TestAccountGroupHiddenWhenWorkspaceScoped(t *testing.T) {
	// When the server is hard-scoped to a single workspace, account-level management is not exposed at all.
	cs := connect(t, Options{WorkspaceRef: "ws-fixed", Features: []string{featureAccount, featureDatabase}})
	names := listToolNames(t, cs)
	for _, n := range []string{"list_projects", "list_workspaces", "get_workspace", "create_workspace", "stop_workspace", "start_workspace", "set_workspace_deletion_protection", "delete_workspace"} {
		assert.False(t, names[n], "expected %s to be hidden under workspace scope", n)
	}
	// Other groups are still available.
	assert.True(t, names["execute_sql"])
}

func TestCreateWorkspaceRequiresName(t *testing.T) {
	cs := connect(t, Options{Features: []string{featureAccount}})
	res, err := cs.CallTool(context.Background(), &mcp.CallToolParams{
		Name:      "create_workspace",
		Arguments: map[string]any{"workspace_name": "  "},
	})
	require.NoError(t, err)
	assert.True(t, res.IsError)
	assert.Contains(t, resultText(t, res), "workspace_name is required")
}

// TestCreateWorkspaceRejectsInvalidSuspend verifies that an invalid suspend timeout (in the
// 1..299 range) passed at creation is rejected before any API call.
func TestCreateWorkspaceRejectsInvalidSuspend(t *testing.T) {
	p := newPolicy(Options{Features: []string{featureAccount}})
	bad := 150
	_, err := createWorkspace(context.Background(), &p, createWorkspaceInput{
		WorkspaceName:         "ws-test",
		SuspendTimeoutSeconds: &bad,
	})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "invalid suspend_timeout_seconds")
}
