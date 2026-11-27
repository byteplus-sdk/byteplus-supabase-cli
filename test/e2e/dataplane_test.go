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
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Data-plane commands go through the branch gateway. The BytePlus CLI resolves
// branch access from the workspace itself, so there is no public-endpoint toggle
// to flip first — this suite is opt-in via BYTED_SUPABASE_E2E_DATA_PLANE=1 only
// because it exercises the live data plane.
func TestDataPlane(t *testing.T) {
	if os.Getenv(envDataPlane) == "" {
		t.Skipf("data-plane suite disabled; set %s=1 to run", envDataPlane)
	}
	ctx := context.Background()

	// The gateway address takes a moment to become resolvable on a fresh
	// workspace; wait through the cheapest data-plane reader.
	require.NoError(t, waitForDataPlane(ctx, 3*time.Minute))

	t.Run("SecretsList", func(t *testing.T) {
		res := runCLI(ctx, queryTimeout, "secrets", "list", "--workspace-id", h.workspaceID, "--output", "json")
		require.Zero(t, res.ExitCode, res.failureDetail("secrets list"))
		assert.True(t, json.Valid([]byte(res.Stdout)), "stdout is not valid JSON:\n%s", res.Stdout)
	})

	t.Run("FunctionsList", func(t *testing.T) {
		res := runCLI(ctx, queryTimeout, "functions", "list", "--workspace-id", h.workspaceID, "--output", "json")
		require.Zero(t, res.ExitCode, res.failureDetail("functions list"))
		assert.True(t, json.Valid([]byte(res.Stdout)), "stdout is not valid JSON:\n%s", res.Stdout)
	})

	t.Run("StorageList", func(t *testing.T) {
		res := runCLI(ctx, queryTimeout, "storage", "ls", "--workspace-id", h.workspaceID)
		require.Zero(t, res.ExitCode, res.failureDetail("storage ls"))
	})

	t.Run("DBQuery", func(t *testing.T) {
		res := runCLI(ctx, queryTimeout, "db", "query", "select 1 as one", "--workspace-id", h.workspaceID, "--agent=no", "--output", "json")
		require.Zero(t, res.ExitCode, res.failureDetail("db query"))
		assert.Contains(t, res.Stdout, "one")
	})

	t.Run("GenTypes", func(t *testing.T) {
		res := runCLI(ctx, queryTimeout, "gen", "types", "--workspace-id", h.workspaceID, "--lang", "typescript")
		require.Zero(t, res.ExitCode, res.failureDetail("gen types"))
		assert.NotEmpty(t, strings.TrimSpace(res.Stdout))
	})
}

// waitForDataPlane polls `secrets list` until the branch gateway answers, or
// the deadline passes. Any success means endpoint resolution works for every
// data-plane command, since they share the same access-resolution chain.
func waitForDataPlane(ctx context.Context, wait time.Duration) error {
	deadline := time.Now().Add(wait)
	var last cliResult
	for time.Now().Before(deadline) {
		last = runCLI(ctx, queryTimeout, "secrets", "list", "--workspace-id", h.workspaceID, "--output", "json")
		if last.ExitCode == 0 {
			return nil
		}
		time.Sleep(readyPollInterval)
	}
	return fmt.Errorf("%s", last.failureDetail("secrets list (data-plane readiness)"))
}
