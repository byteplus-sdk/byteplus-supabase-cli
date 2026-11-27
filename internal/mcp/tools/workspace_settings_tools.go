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
	"github.com/go-errors/errors"
)

// workspaceSettingsTools registers the workspace-settings group: rename, tags,
// history retention, private DNS, and the sleep/wake lifecycle that is distinct
// from stop/start.
func workspaceSettingsTools() []toolSpec {
	return []toolSpec{
		defineTool(meta{
			name:        "rename_workspace",
			title:       "Rename workspace",
			feature:     featureAccount,
			mutating:    true,
			description: "Rename a Supabase workspace.",
		}, renameWorkspace),
		defineTool(meta{
			name:        "create_workspace_tags",
			title:       "Create workspace tags",
			feature:     featureAccount,
			mutating:    true,
			description: "Create or overwrite tags on a Supabase workspace.",
		}, createWorkspaceTags),
		defineTool(meta{
			name:        "delete_workspace_tags",
			title:       "Delete workspace tags",
			feature:     featureAccount,
			mutating:    true,
			description: "Delete tags from a Supabase workspace by key.",
		}, deleteWorkspaceTags),
		defineTool(meta{
			name:        "update_workspace_retention",
			title:       "Update workspace retention",
			feature:     featureAccount,
			mutating:    true,
			description: "Configure the workspace history retention window in hours.",
		}, updateWorkspaceRetention),
		defineTool(meta{
			name:        "update_workspace_private_dns",
			title:       "Update workspace private DNS",
			feature:     featureAccount,
			mutating:    true,
			description: "Configure whether the workspace's private DNS names are also resolvable through public DNS.",
		}, updateWorkspacePrivateDNS),
		defineTool(meta{
			name:        "sleep_workspace",
			title:       "Sleep workspace",
			aliases:     []string{"suspend_workspace"},
			feature:     featureAccount,
			mutating:    true,
			description: "Put the entire workspace to sleep through SuspendWorkspace. This is workspace hibernation, not the explicit pause of stop_workspace, and it is unrelated to the compute auto-sleep timeout in modify_compute_settings.",
		}, sleepWorkspace),
		defineTool(meta{
			name:        "wake_workspace",
			title:       "Wake workspace",
			feature:     featureAccount,
			mutating:    true,
			description: "Wake a workspace that was suspended with sleep_workspace by resolving its endpoint and making one HTTP request to the instance. Do not use start_workspace for a suspended workspace; start_workspace only applies to an explicitly stopped one.",
		}, wakeWorkspace),
	}
}

type renameWorkspaceInput struct {
	WorkspaceID string `json:"workspace_id" jsonschema:"workspace (project) id"`
	Name        string `json:"name" jsonschema:"new workspace name"`
}

func renameWorkspace(ctx context.Context, p *policy, in renameWorkspaceInput) (string, error) {
	name := strings.TrimSpace(in.Name)
	if name == "" {
		return "", errors.New("name is required")
	}
	client, workspaceID, err := p.writeClientFor(ctx, in.WorkspaceID)
	if err != nil {
		return "", err
	}
	if err := client.ModifyWorkspaceName(ctx, workspaceID, name); err != nil {
		return "", err
	}
	return toJSON(map[string]any{
		"success":        true,
		"workspace_id":   workspaceID,
		"workspace_name": name,
	})
}

type workspaceTagInput struct {
	WorkspaceID string   `json:"workspace_id" jsonschema:"workspace (project) id"`
	Keys        []string `json:"keys,omitempty" jsonschema:"tag keys to delete"`
	Tags        []struct {
		Key   string `json:"key"`
		Value string `json:"value"`
	} `json:"tags,omitempty" jsonschema:"tags to add or overwrite"`
}

func createWorkspaceTags(ctx context.Context, p *policy, in workspaceTagInput) (string, error) {
	tags := make([]byteplus.WorkspaceTag, 0, len(in.Tags))
	for _, tag := range in.Tags {
		key := strings.TrimSpace(tag.Key)
		if key == "" {
			return "", errors.New("each tag requires a non-empty key")
		}
		tags = append(tags, byteplus.WorkspaceTag{Key: key, Value: tag.Value})
	}
	if len(tags) == 0 {
		return "", errors.New("tags is required and must contain at least one key/value pair")
	}
	client, workspaceID, err := p.writeClientFor(ctx, in.WorkspaceID)
	if err != nil {
		return "", err
	}
	if err := client.AddWorkspaceTags(ctx, workspaceID, tags); err != nil {
		return "", err
	}
	return toJSON(map[string]any{
		"success":      true,
		"workspace_id": workspaceID,
		"tags":         tags,
	})
}

func deleteWorkspaceTags(ctx context.Context, p *policy, in workspaceTagInput) (string, error) {
	keys := make([]string, 0, len(in.Keys))
	for _, key := range in.Keys {
		if trimmed := strings.TrimSpace(key); trimmed != "" {
			keys = append(keys, trimmed)
		}
	}
	if len(keys) == 0 {
		return "", errors.New("keys is required and must contain at least one tag key")
	}
	client, workspaceID, err := p.writeClientFor(ctx, in.WorkspaceID)
	if err != nil {
		return "", err
	}
	if err := client.RemoveWorkspaceTags(ctx, workspaceID, keys); err != nil {
		return "", err
	}
	return toJSON(map[string]any{
		"success":      true,
		"workspace_id": workspaceID,
		"keys":         keys,
	})
}

type updateWorkspaceRetentionInput struct {
	WorkspaceID           string `json:"workspace_id" jsonschema:"workspace (project) id"`
	HistoryRetentionHours int    `json:"history_retention_hours" jsonschema:"history retention window in hours"`
}

func updateWorkspaceRetention(ctx context.Context, p *policy, in updateWorkspaceRetentionInput) (string, error) {
	if in.HistoryRetentionHours <= 0 {
		return "", errors.New("history_retention_hours must be greater than 0")
	}
	client, workspaceID, err := p.writeClientFor(ctx, in.WorkspaceID)
	if err != nil {
		return "", err
	}
	workspace, err := client.ModifyWorkspaceSettings(ctx, workspaceID, byteplus.ModifyWorkspaceSettingsParams{
		HistoryRetentionHours: in.HistoryRetentionHours,
	})
	if err != nil {
		return "", err
	}
	return toJSON(map[string]any{
		"success":                 true,
		"workspace_id":            workspaceID,
		"history_retention_hours": in.HistoryRetentionHours,
		"workspace":               toWorkspaceView(workspace),
	})
}

type updateWorkspacePrivateDNSInput struct {
	WorkspaceID string `json:"workspace_id" jsonschema:"workspace (project) id"`
	Enabled     bool   `json:"enabled" jsonschema:"true exposes private DNS names through public DNS"`
}

func updateWorkspacePrivateDNS(ctx context.Context, p *policy, in updateWorkspacePrivateDNSInput) (string, error) {
	client, workspaceID, err := p.writeClientFor(ctx, in.WorkspaceID)
	if err != nil {
		return "", err
	}
	if err := client.ApplyPrivateDNSToPublic(ctx, workspaceID, in.Enabled); err != nil {
		return "", err
	}
	return toJSON(map[string]any{
		"success":      true,
		"workspace_id": workspaceID,
		"enabled":      in.Enabled,
	})
}

func sleepWorkspace(ctx context.Context, p *policy, in workspaceTarget) (string, error) {
	client, workspaceID, err := p.writeClientFor(ctx, in.WorkspaceID)
	if err != nil {
		return "", err
	}
	if err := client.SuspendWorkspace(ctx, workspaceID); err != nil {
		return "", err
	}
	return toJSON(map[string]any{
		"success":      true,
		"workspace_id": workspaceID,
		"action":       "suspend",
	})
}

func wakeWorkspace(ctx context.Context, p *policy, in workspaceTarget) (string, error) {
	client, workspaceID, err := p.writeClientFor(ctx, in.WorkspaceID)
	if err != nil {
		return "", err
	}
	domain, statusCode, err := client.WakeWorkspace(ctx, workspaceID)
	if err != nil {
		return "", err
	}
	return toJSON(map[string]any{
		"success":      true,
		"workspace_id": workspaceID,
		"action":       "wake",
		"address":      domain,
		"status_code":  statusCode,
	})
}
