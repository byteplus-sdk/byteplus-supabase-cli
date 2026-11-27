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

	"github.com/go-errors/errors"
)

// FindWorkspace resolves a workspace by ID through the authenticated site's
// gateway, whatever engine it runs.
//
// It is one DescribeWorkspaceDetail call. Every command used to carry its own
// copy of this lookup that tried the ID once per region in ConfigSet.Regions
// and kept the first hit, which was never a search: all regions of a site share
// one gateway, so the second attempt re-sent the first request verbatim. The
// only thing the retry changed was the error reporting — a genuine failure was
// retried until the region list ran out and then surfaced as the *last* region's
// error.
//
// The returned Config and Client are the site's, so callers that go on to make
// further calls about this workspace reuse the connection they resolved it
// through.
func FindWorkspace(ctx context.Context, cfgSet ConfigSet, workspaceID string) (Workspace, Config, *Client, error) {
	cfg := cfgSet.SiteConfig()
	client := NewClient(cfg)
	workspace, err := client.findWorkspace(ctx, workspaceID)
	if err != nil {
		return Workspace{}, Config{}, nil, err
	}
	return workspace, cfg, client, nil
}

func (c *Client) findWorkspace(ctx context.Context, workspaceID string) (Workspace, error) {
	result, err := c.DescribeWorkspaceDetail(ctx, workspaceID)
	if err != nil {
		return Workspace{}, errors.Errorf("failed to describe project %s: %w", workspaceID, err)
	}
	workspace := result.Workspace
	if workspace.WorkspaceID == "" {
		return Workspace{}, errors.Errorf("project %s not found", workspaceID)
	}
	// Callers print the name; falling back to the ID keeps an unnamed workspace
	// from rendering as an empty cell.
	if workspace.WorkspaceName == "" {
		workspace.WorkspaceName = workspace.WorkspaceID
	}
	return workspace, nil
}

// FindManageableWorkspace is FindWorkspace restricted to the engines this CLI
// manages, which is the form nearly every command wants: it refuses a
// PostgreSQL or untagged workspace before the command acts on it.
func FindManageableWorkspace(ctx context.Context, cfgSet ConfigSet, workspaceID string) (Workspace, Config, *Client, error) {
	workspace, cfg, client, err := FindWorkspace(ctx, cfgSet, workspaceID)
	if err != nil {
		return Workspace{}, Config{}, nil, err
	}
	if err := RequireManageableEngine(workspace); err != nil {
		return Workspace{}, Config{}, nil, err
	}
	return workspace, cfg, client, nil
}

// RequireManageableEngine reports why a workspace cannot be managed here, if it
// cannot. The message names Supabase alone: this CLI dropped
// PostgreSQL support, so the "expected Supabase or PostgreSQL" wording the
// per-command copies of this check still carried told the user to expect an
// engine IsManageableEngine has always rejected.
func RequireManageableEngine(workspace Workspace) error {
	if IsManageableEngine(workspace.EngineType) {
		return nil
	}
	if workspace.EngineType == "" {
		return errors.Errorf("workspace %s reports no engine type, expected Supabase", workspace.WorkspaceID)
	}
	return errors.Errorf("workspace %s is %s, expected Supabase", workspace.WorkspaceID, workspace.EngineType)
}
