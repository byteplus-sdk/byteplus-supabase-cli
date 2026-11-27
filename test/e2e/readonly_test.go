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

//go:build live_e2e

package e2e

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Read-only control-plane commands beyond the core smoke set. Shapes are not
// pinned unless the harness itself depends on them — these assert the command
// succeeds against a real workspace and emits parseable JSON.

func TestProjectsOverview(t *testing.T) {
	res := runCLI(context.Background(), queryTimeout, "workspaces", "overview",
		"--project-id", h.projectID, "--output", "json")
	require.Zero(t, res.ExitCode, res.failureDetail("workspaces overview"))
	assert.True(t, json.Valid([]byte(res.Stdout)), "stdout is not valid JSON:\n%s", res.Stdout)
}

func TestProjectsListContainsWorkspace(t *testing.T) {
	res := runCLI(context.Background(), queryTimeout,
		"workspaces", "list", "--project-id", h.projectID, "--output", "json")
	require.Zero(t, res.ExitCode, res.failureDetail("workspaces list"))

	var out struct {
		Items []struct {
			ReferenceID string `json:"reference_id"`
			Status      string `json:"status"`
		} `json:"items"`
	}
	require.NoError(t, json.Unmarshal([]byte(res.Stdout), &out), "stdout:\n%s", res.Stdout)
	for _, p := range out.Items {
		if p.ReferenceID == h.workspaceID {
			assert.Equal(t, statusRunning, p.Status)
			return
		}
	}
	t.Fatalf("workspace %s not found in workspaces list (%d entries)", h.workspaceID, len(out.Items))
}

func TestEndpointsList(t *testing.T) {
	res := runCLI(context.Background(), queryTimeout,
		"endpoints", "list", "--workspace-id", h.workspaceID, "--output", "json")
	require.Zero(t, res.ExitCode, res.failureDetail("endpoints list"))
	assert.True(t, json.Valid([]byte(res.Stdout)), "stdout is not valid JSON:\n%s", res.Stdout)
}

func TestBranchesList(t *testing.T) {
	// Every workspace is born with a default branch, so the list must parse
	// and be non-trivial.
	res := runCLI(context.Background(), queryTimeout,
		"branches", "list", "--workspace-id", h.workspaceID, "--output", "json")
	require.Zero(t, res.ExitCode, res.failureDetail("branches list"))
	assert.True(t, json.Valid([]byte(res.Stdout)), "stdout is not valid JSON:\n%s", res.Stdout)
	assert.NotEqual(t, "", strings.TrimSpace(res.Stdout))
}

func TestVersionFlag(t *testing.T) {
	res := runCLI(context.Background(), queryTimeout, "--version")
	require.Zero(t, res.ExitCode, res.failureDetail("--version"))
	assert.NotEmpty(t, strings.TrimSpace(res.Stdout))
}

func TestUpdateCheckJSON(t *testing.T) {
	// Exercises the self-update check path (npm registry, no BytePlus auth).
	res := runCLI(context.Background(), queryTimeout, "update", "--check", "--json")
	if res.ExitCode != 0 && strings.Contains(res.Stdout, "status 404") {
		// The registry has no published version of this package yet, so there
		// is nothing to compare against. That is a release-state condition,
		// not a CLI regression.
		t.Skipf("package %s is not published on %s yet", "byteplus-supabase/cli", "npm")
	}
	require.Zero(t, res.ExitCode, res.failureDetail("update --check --json"))

	var envelope struct {
		OK     bool   `json:"ok"`
		Action string `json:"action"`
	}
	require.NoError(t, json.Unmarshal([]byte(res.Stdout), &envelope), "stdout:\n%s", res.Stdout)
	assert.True(t, envelope.OK)
	assert.Contains(t, []string{"update_available", "already_up_to_date"}, envelope.Action)
}
