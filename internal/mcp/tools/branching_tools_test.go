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

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBranchingToolsMeta(t *testing.T) {
	specs := branchingTools()

	byName := make(map[string]meta, len(specs))
	for _, s := range specs {
		byName[s.meta.name] = s.meta
	}
	require.Len(t, specs, 11)

	want := map[string]bool{ // name -> mutating
		"list_branches":             false,
		"get_branch":                false,
		"get_default_branch":        false,
		"create_branch":             true,
		"delete_branch":             true,
		"restore_branch":            true,
		"update_branch":             true,
		"set_default_branch":        true,
		"get_branch_restore_window": false,
		"list_restorable_branches":  false,
		"update_studio_login":       true,
	}
	for name, mutating := range want {
		m, ok := byName[name]
		require.True(t, ok, "expected tool %s to be defined", name)
		assert.Equal(t, featureBranching, m.feature, "tool %s should belong to the branching feature", name)
		assert.Equal(t, mutating, m.mutating, "tool %s mutating flag mismatch", name)
	}
}

func TestGetBranchRequiresBranchID(t *testing.T) {
	p := newPolicy(Options{Features: []string{featureBranching}})
	_, err := getBranch(context.Background(), &p, getBranchInput{BranchID: "  "})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "branch_id is required")
}

func TestDeleteBranchRequiresBranchID(t *testing.T) {
	p := newPolicy(Options{Features: []string{featureBranching}})
	_, err := deleteBranch(context.Background(), &p, deleteBranchInput{BranchID: "  "})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "branch_id is required")
}

func TestRestoreBranchRequiresBranchID(t *testing.T) {
	p := newPolicy(Options{Features: []string{featureBranching}})
	_, err := restoreBranch(context.Background(), &p, restoreBranchInput{BranchID: ""})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "branch_id is required")
}

func TestRestoreBranchRequiresTime(t *testing.T) {
	p := newPolicy(Options{Features: []string{featureBranching}})
	// Providing source but not time causes the backend to return InvalidParameter; intercept early for a clear error.
	_, err := restoreBranch(context.Background(), &p, restoreBranchInput{
		BranchID:       "br-1",
		SourceBranchID: "br-src",
	})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "time is required")
}

func TestRestoreBranchRejectsInvalidTime(t *testing.T) {
	p := newPolicy(Options{Features: []string{featureBranching}})
	_, err := restoreBranch(context.Background(), &p, restoreBranchInput{
		BranchID: "br-1",
		Time:     "2026-05-20 10:00:00",
	})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "invalid time")
}
