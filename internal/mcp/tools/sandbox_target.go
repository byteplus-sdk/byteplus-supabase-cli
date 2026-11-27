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
	"strings"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/byteplus"
	sandboxclient "github.com/byteplus-sdk/byteplus-supabase-cli/internal/sandbox"
	"github.com/go-errors/errors"
)

// sandboxTarget is the workspace/branch selector shared by every Sandbox tool.
type sandboxTarget struct {
	WorkspaceID string `json:"workspace_id,omitempty" jsonschema:"Supabase workspace (project) id; omit when the server is scoped to a single workspace"`
	BranchID    string `json:"branch_id,omitempty" jsonschema:"branch id; defaults to the workspace's default branch"`
	Region      string `json:"region,omitempty"`
}

// resolveSandboxTarget resolves the workspace/branch pair every Sandbox call
// needs, reusing the same scoping rules as the other branch-scoped tools.
func (p policy) resolveSandboxTarget(ctx context.Context, in sandboxTarget) (byteplus.Client, string, string, error) {
	client, workspaceID, err := p.client(ctx, in.WorkspaceID)
	if err != nil {
		return byteplus.Client{}, "", "", err
	}
	branchID, err := client.ResolveDefaultBranchID(ctx, workspaceID, strings.TrimSpace(in.BranchID))
	if err != nil {
		return byteplus.Client{}, "", "", err
	}
	return *client, workspaceID, branchID, nil
}

// sandboxDataPlaneClient builds the data-plane proxy client for one branch. It
// resolves the branch base URL and the service-role key the proxy authenticates
// with, matching the CLI's sandboxDataPlaneClient.
func (p policy) sandboxDataPlaneClient(ctx context.Context, in sandboxTarget) (sandboxclient.Client, byteplus.Client, string, string, error) {
	client, workspaceID, branchID, err := p.resolveSandboxTarget(ctx, in)
	if err != nil {
		return sandboxclient.Client{}, byteplus.Client{}, "", "", err
	}
	access, err := client.ResolvePgMetaAccess(ctx, workspaceID, branchID)
	if err != nil {
		return sandboxclient.Client{}, byteplus.Client{}, "", "", err
	}
	return sandboxclient.Client{
		BaseURL:     access.BaseURL,
		Token:       access.ServiceRoleKey,
		Attribution: byteplus.AttributionConfig(),
	}, client, workspaceID, access.BranchID, nil
}

// requireSandboxID validates the per-call sandbox id the runtime tools need.
func requireSandboxID(sandboxID string) (string, error) {
	sandboxID = strings.TrimSpace(sandboxID)
	if sandboxID == "" {
		return "", errors.New("sandbox_id is required")
	}
	return sandboxID, nil
}
