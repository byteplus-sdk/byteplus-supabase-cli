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
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Reversible mutations on the ephemeral test workspace. Each test restores the
// state it found, so ordering with the read-only tests does not matter.

func TestRenameCycle(t *testing.T) {
	ctx := context.Background()
	before, err := fetchDetail(ctx)
	require.NoError(t, err)
	require.NotEmpty(t, before.Name)

	renamed := before.Name + "-renamed"
	res := runCLI(ctx, queryTimeout, "workspaces", "rename",
		"--workspace-id", h.workspaceID, "--name", renamed, "--yes")
	require.Zero(t, res.ExitCode, res.failureDetail("workspaces rename"))
	// Restore the original name even if the verification below fails.
	defer func() {
		res := runCLI(ctx, queryTimeout, "workspaces", "rename",
			"--workspace-id", h.workspaceID, "--name", before.Name, "--yes")
		assert.Zero(t, res.ExitCode, res.failureDetail("workspaces rename (restore)"))
	}()

	after, err := fetchDetail(ctx)
	require.NoError(t, err)
	assert.Equal(t, renamed, after.Name)
}
