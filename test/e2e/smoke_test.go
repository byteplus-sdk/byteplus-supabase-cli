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
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The workspace is provisioned once by TestMain and shared read-only by every
// test here, mirroring the upstream live-setup provide/inject pattern.

func TestWorkspaceDetail(t *testing.T) {
	detail, err := fetchDetail(context.Background())
	require.NoError(t, err)

	assert.Equal(t, h.workspaceID, detail.ReferenceID)
	assert.Equal(t, statusRunning, detail.Status)
	assert.NotEmpty(t, detail.Region)
}

func TestAPIKeys(t *testing.T) {
	// --reveal is required: keys are masked to "****" by default, so the
	// distinctness check below can only run on unmasked values.
	res := runCLI(context.Background(), queryTimeout,
		"workspaces", "api-keys", "--workspace-id", h.workspaceID, "--reveal", "--output", "json")
	require.Zero(t, res.ExitCode, res.failureDetail("workspaces api-keys"))

	var keys []apiKey
	require.NoError(t, json.Unmarshal([]byte(res.Stdout), &keys), "stdout:\n%s", res.Stdout)

	// Match by type, not name: the control plane names them AnonKey /
	// ServiceRoleKey, but Public/Service is the stable classification.
	byType := make(map[string]apiKey, len(keys))
	for _, k := range keys {
		byType[k.Type] = k
	}
	anon, ok := byType["Public"]
	require.True(t, ok, "no Public (anon) key in %v", keys)
	serviceRole, ok := byType["Service"]
	require.True(t, ok, "no Service (service_role) key in %v", keys)

	assert.NotEmpty(t, anon.Key)
	assert.NotEmpty(t, serviceRole.Key)
	assert.NotEqual(t, anon.Key, serviceRole.Key)
}

func TestOperationsListable(t *testing.T) {
	// The create operation from setup must be visible in the audit log; assert
	// the command succeeds and returns parseable JSON without pinning its shape.
	res := runCLI(context.Background(), queryTimeout,
		"workspaces", "operations", "--workspace-id", h.workspaceID, "--output", "json")
	require.Zero(t, res.ExitCode, res.failureDetail("workspaces operations"))
	assert.True(t, json.Valid([]byte(res.Stdout)), "stdout is not valid JSON:\n%s", res.Stdout)
}
