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

package engine

import (
	"context"
	"strings"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/byteplus"
	"github.com/go-errors/errors"
)

// WorkspaceRef names the workspace, and optionally the branch, a capability
// acts on. An empty BranchID means the workspace's default branch.
type WorkspaceRef struct {
	WorkspaceID string
	BranchID    string
}

// EndpointSet is a workspace's resolved data-plane endpoints, in the shape the
// endpoints command renders. BranchID is the branch the endpoints were resolved
// for, which each engine fills in after defaulting an empty ref.
type EndpointSet struct {
	WorkspaceID string
	BranchID    string
	Endpoints   []byteplus.Endpoint
}

// EndpointResolver resolves the addresses clients connect to. This is the seam
// the two engines diverge on: a Supabase workspace answers from its workspace
// endpoint (kong, via DescribeWorkspaceEndpoints), a PostgreSQL workspace from
// its managed DB account connection (BytePG, via DescribeDBAccountConnection).
// The command asking for endpoints does not need to know which.
type EndpointResolver interface {
	ResolveEndpoints(ctx context.Context, client *byteplus.Client, ref WorkspaceRef) (EndpointSet, error)
}

// resolveBranchID returns the ref's branch, or the workspace's default branch
// when the ref names none. Both engine resolvers default the branch the same
// way, so an endpoint listing without --branch-id targets the default branch on
// either engine.
func resolveBranchID(ctx context.Context, client *byteplus.Client, ref WorkspaceRef) (string, error) {
	if branchID := strings.TrimSpace(ref.BranchID); branchID != "" {
		return branchID, nil
	}
	defaultBranch, err := client.DescribeDefaultBranch(ctx, ref.WorkspaceID)
	if err != nil {
		return "", err
	}
	if defaultBranch.Branch.BranchID == "" {
		return "", errors.Errorf("failed to resolve default branch for workspace %s", ref.WorkspaceID)
	}
	return defaultBranch.Branch.BranchID, nil
}
