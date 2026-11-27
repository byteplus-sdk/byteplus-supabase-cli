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
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/pagination"
	"github.com/go-errors/errors"
)

// accountTools registers the account group: workspace (project) management, calling byteplus.Client directly.
// The entire group is hidden when the server is scoped to a single workspace (see policy.allows).
func accountTools() []toolSpec {
	return []toolSpec{
		defineTool(meta{
			name:        "list_projects",
			title:       "List ByteAIDAP projects",
			feature:     featureAccount,
			description: "List a bounded page of complete ByteAIDAP project records visible to the logged-in BytePlus site. Use search, offset, and count for pagination.",
		}, listProjects),
		defineTool(meta{
			name:        "search_projects",
			title:       "Search ByteAIDAP projects",
			feature:     featureAccount,
			description: "Search complete ByteAIDAP project records by project name and/or owner. Set mine to search projects owned by the logged-in user.",
		}, searchProjects),
		defineTool(meta{
			name:        "list_workspaces",
			title:       "List workspaces",
			feature:     featureAccount,
			description: "List Supabase workspaces (projects) of the logged-in BytePlus site.",
		}, listWorkspaces),
		defineTool(meta{
			name:        "get_workspace",
			title:       "Get workspace",
			feature:     featureAccount,
			description: "Get details of a single Supabase workspace.",
		}, getWorkspace),
		defineTool(meta{
			name:        "create_workspace",
			title:       "Create workspace",
			feature:     featureAccount,
			mutating:    true,
			description: "Create a new Supabase workspace. By default auto-suspend is disabled (suspend_timeout_seconds = -1, i.e. compute stays always-on / never suspends); pass suspend_timeout_seconds to set a different value at creation (>=300 to enable auto-suspend, -1 to keep always-on). After creation, proactively explain in one line what the auto-suspend idle timeout means and non-blockingly ask whether to set one — recommend 3600s (60 min) to save compute; if the user declines or does not answer, keep the always-on default and do NOT block. It can also be changed later with modify_compute_settings (suspend_timeout_seconds).",
		}, createWorkspace),
		defineTool(meta{
			name:        "stop_workspace",
			title:       "Stop workspace",
			aliases:     []string{"pause_workspace"},
			feature:     featureAccount,
			mutating:    true,
			description: "Stop (pause) a running Supabase workspace, matching the CLI `projects stop`. Only works when the workspace is in the Running state.",
		}, stopWorkspace),
		defineTool(meta{
			name:        "start_workspace",
			title:       "Start workspace",
			aliases:     []string{"restore_workspace"},
			feature:     featureAccount,
			mutating:    true,
			description: "Start (restore) a Supabase workspace that is paused (Stopped) or auto-suspended (Suspended), matching the CLI `projects start`.",
		}, startWorkspace),
		defineTool(meta{
			name:        "set_workspace_deletion_protection",
			title:       "Set workspace deletion protection",
			feature:     featureAccount,
			mutating:    true,
			description: "Enable or disable deletion protection on a Supabase workspace. Deletion protection must be disabled (enabled=false) before delete_workspace can succeed; use this first when a delete is blocked by protection. Set enabled=true to re-protect a workspace.",
		}, setWorkspaceDeletionProtection),
		defineTool(meta{
			name:        "delete_workspace",
			title:       "Delete workspace",
			feature:     featureAccount,
			mutating:    true,
			description: "Permanently delete a Supabase workspace. Irreversible. Fails if deletion protection is enabled (it is enabled by default on new workspaces); disable it first with set_workspace_deletion_protection (enabled=false).",
		}, deleteWorkspace),
	}
}

// workspaceView is the slim projection returned to the client.
type workspaceView struct {
	WorkspaceID              string `json:"workspace_id"`
	WorkspaceName            string `json:"workspace_name"`
	Status                   string `json:"status"`
	Region                   string `json:"region"`
	EngineType               string `json:"engine_type,omitempty"`
	EngineVersion            string `json:"engine_version,omitempty"`
	DeletionProtectionStatus string `json:"deletion_protection_status,omitempty"`
	CreatedAt                string `json:"created_at,omitempty"`
	UpdatedAt                string `json:"updated_at,omitempty"`
	// SuspendTimeoutSeconds is the auto-suspend idle timeout in seconds: >=300 suspends after
	// that many idle seconds; -1 disables auto-suspend (always-on / never suspend, the create
	// default); 0 means unset (platform default, behaves as always-on). Only backfilled for
	// get/create single-instance views (create echoes the value just sent; get reads it from
	// workspace detail ComputeSettings); omitted from list views to avoid misreading it as 0.
	SuspendTimeoutSeconds *int `json:"suspend_timeout_seconds,omitempty"`
}

func toWorkspaceView(w byteplus.Workspace) workspaceView {
	return workspaceView{
		WorkspaceID:              w.WorkspaceID,
		WorkspaceName:            w.WorkspaceName,
		Status:                   w.WorkspaceStatus,
		Region:                   w.RegionID,
		EngineType:               w.EngineType,
		EngineVersion:            w.EngineVersion,
		DeletionProtectionStatus: w.DeletionProtectionStatus,
		CreatedAt:                w.CreateTime,
		UpdatedAt:                w.UpdateTime,
	}
}

// projectView is the slim snake_case projection of a ByteAIDAP project returned
// to the client. It matches the CLI's `projects list` element style so an MCP
// consumer sees the same tidy fields instead of the SDK's PascalCase wire names
// (ProjectId, ProjectName, ...).
type projectView struct {
	ProjectID   string `json:"project_id"`
	ProjectName string `json:"project_name"`
	ProjectDesc string `json:"project_desc,omitempty"`
	Owner       string `json:"owner,omitempty"`
	CreatedAt   string `json:"created_at,omitempty"`
	UpdatedAt   string `json:"updated_at,omitempty"`
}

func toProjectView(p byteplus.Project) projectView {
	return projectView{
		ProjectID:   p.ProjectID,
		ProjectName: p.ProjectName,
		ProjectDesc: p.ProjectDesc,
		Owner:       p.Owner,
		CreatedAt:   p.CreateTime,
		UpdatedAt:   p.UpdateTime,
	}
}

func projectViews(projects []byteplus.Project) []projectView {
	views := make([]projectView, 0, len(projects))
	for _, p := range projects {
		views = append(views, toProjectView(p))
	}
	return views
}

// workspacesListPayload is the shared flat list envelope
// (items/count/total/limit/offset/next_offset) plus one workspaces-only
// diagnostic: skipped_projects counts projects the caller could see but not
// read when enumerating across every visible project. Embedding ListOutput
// keeps the envelope byte-for-byte identical to every other list tool.
type workspacesListPayload struct {
	pagination.ListOutput
	SkippedProjects int `json:"skipped_projects,omitempty"`
}

// workspaceTarget identifies a single workspace.
type workspaceTarget struct {
	WorkspaceID string `json:"workspace_id" jsonschema:"workspace (project) id"`
	Region      string `json:"region,omitempty"`
}

type listWorkspacesInput struct {
	ProjectName string `json:"project_name,omitempty" jsonschema:"filter by ByteAIDAP Project ID (e.g. aidap_demo); when omitted, uses the first page of visible projects"`
	Count       int    `json:"count,omitempty" jsonschema:"maximum number of workspaces to return per page; defaults to 10"`
	Offset      int    `json:"offset,omitempty" jsonschema:"pagination offset (number of workspaces to skip); defaults to 0"`
	Region      string `json:"region,omitempty"`
}

type listProjectsInput struct {
	ProjectName string `json:"project_name,omitempty" jsonschema:"filter by project name"`
	Owner       string `json:"owner,omitempty" jsonschema:"optional exact project owner filter"`
	Search      string `json:"search,omitempty" jsonschema:"deprecated alias for project_name"`
	Count       int    `json:"count,omitempty" jsonschema:"maximum number of projects to return per page; defaults to 10"`
	Offset      int    `json:"offset,omitempty" jsonschema:"pagination offset (number of projects to skip); defaults to 0"`
	Star        bool   `json:"star,omitempty" jsonschema:"list favorited projects instead of all visible projects"`
	Region      string `json:"region,omitempty"`
}

func listProjects(ctx context.Context, p *policy, in listProjectsInput) (string, error) {
	client, err := p.readClient(ctx)
	if err != nil {
		return "", err
	}
	if err := pagination.ValidateOffset(in.Offset); err != nil {
		return "", err
	}
	search := strings.TrimSpace(in.ProjectName)
	if search == "" {
		search = strings.TrimSpace(in.Search)
	}
	owners := []string{strings.TrimSpace(in.Owner)}
	var result byteplus.ListProjectsResult
	if in.Star {
		favorites, callErr := client.ListFavoriteProjects(ctx, listLimit(in.Count), in.Offset, search)
		if callErr != nil {
			return "", callErr
		}
		result = byteplus.ListProjectsResult{Projects: favorites.Favorites, Total: favorites.Total}
	} else {
		var callErr error
		result, callErr = client.ListProjectsFiltered(ctx, listLimit(in.Count), in.Offset, search, owners...)
		if callErr != nil {
			return "", callErr
		}
	}
	return toJSON(pagination.NewListOutput(
		projectViews(result.Projects), in.Offset, len(result.Projects), result.Total, listLimit(in.Count),
	))
}

type searchProjectsInput struct {
	Name   string `json:"name,omitempty" jsonschema:"filter by project name"`
	Mine   bool   `json:"mine,omitempty" jsonschema:"filter to projects owned by the logged-in user"`
	Owner  string `json:"owner,omitempty" jsonschema:"filter by exact project owner"`
	Count  int    `json:"count,omitempty" jsonschema:"maximum number of projects to return; defaults to 10"`
	Offset int    `json:"offset,omitempty" jsonschema:"number of matching projects to skip"`
	Region string `json:"region,omitempty"`
}

func searchProjects(ctx context.Context, p *policy, in searchProjectsInput) (string, error) {
	if strings.TrimSpace(in.Name) == "" && !in.Mine && strings.TrimSpace(in.Owner) == "" {
		return "", errors.New("search_projects requires name, mine, or owner")
	}
	client, err := p.readClient(ctx)
	if err != nil {
		return "", err
	}
	if err := pagination.ValidateOffset(in.Offset); err != nil {
		return "", err
	}
	owners := []string{strings.TrimSpace(in.Owner)}
	if in.Mine {
		owners, err = byteplus.CurrentUserIdentifiers(ctx)
		if err != nil {
			return "", err
		}
	}
	result, err := client.ListProjectsFiltered(ctx, listLimit(in.Count), in.Offset, strings.TrimSpace(in.Name), owners...)
	if err != nil {
		return "", err
	}
	return toJSON(pagination.NewListOutput(
		projectViews(result.Projects), in.Offset, len(result.Projects), result.Total, listLimit(in.Count),
	))
}

func listWorkspaces(ctx context.Context, p *policy, in listWorkspacesInput) (string, error) {
	client, err := p.readClient(ctx)
	if err != nil {
		return "", err
	}
	if err := pagination.ValidateOffset(in.Offset); err != nil {
		return "", err
	}
	// DescribeWorkspaces is IAM-scoped by ByteAIDAP Project ID (sent as the
	// misleadingly named ProjectName field); an unscoped call 403s with
	// "psm not found". The CLI asks which project to use, but an MCP server has
	// nobody to ask: use the caller-supplied project, else walk every visible
	// one and skip those the caller cannot read.
	scopedProjectID := strings.TrimSpace(in.ProjectName)
	projectIDs := []string{scopedProjectID}
	if scopedProjectID == "" {
		page, callErr := client.ListProjects(ctx, listLimit(in.Count), 0)
		if callErr != nil {
			return "", errors.Errorf("failed to list ByteAIDAP projects: %w", callErr)
		}
		projects := page.Projects
		projectIDs = projectIDs[:0]
		seen := map[string]struct{}{}
		for _, project := range projects {
			id := strings.TrimSpace(project.ProjectID)
			if id == "" {
				continue
			}
			if _, ok := seen[id]; ok {
				continue
			}
			seen[id] = struct{}{}
			projectIDs = append(projectIDs, id)
		}
		if len(projectIDs) == 0 {
			return "", errors.New("no visible ByteAIDAP projects; create one or ask the project owner to grant access.")
		}
	}
	enumerating := scopedProjectID == ""
	views := make([]workspaceView, 0)
	total := 0
	denied := 0
	maxViews := listLimit(in.Count)
	for _, projectID := range projectIDs {
		if enumerating && len(views) >= maxViews {
			break
		}
		query := byteplus.ListWorkspacesParams{
			ProjectName: projectID,
			Limit:       listLimit(in.Count),
			Offset:      in.Offset,
		}
		var result byteplus.ListWorkspacesResult
		result, err = client.ListWorkspaces(ctx, query)
		if err != nil {
			// Being able to see a project does not imply permission to read its
			// workspaces, so skip the refused ones instead of failing the whole
			// listing. A project the caller named is reported as an error.
			if enumerating && byteplus.IsPermissionDenied(err) {
				denied++
				continue
			}
			return "", err
		}
		for _, w := range result.Workspaces {
			if enumerating && len(views) >= maxViews {
				break
			}
			views = append(views, toWorkspaceView(w))
		}
		total += result.Total
	}
	if enumerating && denied == len(projectIDs) {
		return "", errors.Errorf("no resource permission on any of the %d visible ByteAIDAP project(s); apply for resource permission on the ByteAIDAP:2025-10-01 component, or pass a project you can read", denied)
	}
	// Same flat envelope as every other list tool (items/count/total/limit/
	// offset/next_offset). When enumerating across multiple projects there is no
	// single stable offset cursor, so a next page is never advertised; the
	// scoped path derives next_offset normally from the server total.
	base := pagination.NewListOutput(views, in.Offset, len(views), total, listLimit(in.Count))
	if enumerating {
		base.NextOffset = nil
	}
	return toJSON(workspacesListPayload{ListOutput: base, SkippedProjects: denied})
}

func getWorkspace(ctx context.Context, p *policy, in workspaceTarget) (string, error) {
	client, workspaceID, err := p.client(ctx, in.WorkspaceID)
	if err != nil {
		return "", err
	}
	result, err := client.DescribeWorkspaceDetail(ctx, workspaceID)
	if err != nil {
		return "", err
	}
	if result.Workspace.WorkspaceID == "" {
		return "", errors.Errorf("workspace %s not found", workspaceID)
	}
	view := toWorkspaceView(result.Workspace)
	suspend := result.Workspace.ComputeSettings.SuspendTimeoutSeconds
	view.SuspendTimeoutSeconds = &suspend
	return toJSON(view)
}

type createWorkspaceInput struct {
	WorkspaceName         string `json:"workspace_name" jsonschema:"name for the new workspace"`
	ProjectName           string `json:"project_name,omitempty" jsonschema:"optional project name to group the workspace under"`
	SuspendTimeoutSeconds *int   `json:"suspend_timeout_seconds,omitempty" jsonschema:"auto-suspend (scale-to-zero) idle timeout for the new workspace: >=300 = suspend after that many idle seconds; -1 = disable auto-suspend (always-on / never suspend). Omit to default to -1 (always-on). Recommend 3600 (60 min) to save compute"`
	Region                string `json:"region,omitempty"`
}

func createWorkspace(ctx context.Context, p *policy, in createWorkspaceInput) (string, error) {
	name := strings.TrimSpace(in.WorkspaceName)
	if name == "" {
		return "", errors.New("workspace_name is required")
	}
	// New workspaces explicitly default to auto-suspend disabled (-1 = always-on), avoiding the
	// easily-misread 0 (the unset default); callers may override with an explicit value.
	suspend := suspendTimeoutDisabled
	if in.SuspendTimeoutSeconds != nil {
		if err := validateSuspendTimeoutSeconds(*in.SuspendTimeoutSeconds); err != nil {
			return "", err
		}
		suspend = *in.SuspendTimeoutSeconds
	}
	client, err := p.writeClient(ctx)
	if err != nil {
		return "", err
	}
	result, err := client.CreateSupabaseWorkspace(ctx, byteplus.CreateWorkspaceParams{
		WorkspaceName:         name,
		ProjectName:           strings.TrimSpace(in.ProjectName),
		SuspendTimeoutSeconds: &suspend,
	})
	if err != nil {
		return "", err
	}
	view := toWorkspaceView(result.Workspace)
	// Echo the value we just sent: the suspend value lands in the BaaS settings, whereas
	// result's ComputeSettings is the Database service (reading it would yield 0 — a known
	// display quirk), so we don't rely on the response and echo the applied value directly.
	view.SuspendTimeoutSeconds = &suspend
	return toJSON(map[string]any{
		"success":      true,
		"workspace_id": result.WorkspaceID,
		"workspace":    view,
		"suspend_hint": "新建实例默认关闭自动休眠(suspend_timeout_seconds = -1,即算力常驻、永不自动休眠)。请主动、非阻塞地问用户是否开启自动休眠,可直接用这段话:「关于空闲自动休眠:当前算力常驻、不会自动休眠——稳定但更耗资源。如果想节省算力,可配置空闲自动休眠时间(再次访问无需手动操作,Supabase 自动唤醒),推荐 1 小时。」用户同意后,调用一次 modify_compute_settings,只传 workspace_id 和 suspend_timeout_seconds=3600 即可(休眠超时是 workspace 级设置,无需 compute_id);如需之后再次关闭自动休眠,传 suspend_timeout_seconds=-1(算力常驻);用户拒绝或不回答则保持常驻默认,不要阻塞。",
	})
}

func stopWorkspace(ctx context.Context, p *policy, in workspaceTarget) (string, error) {
	client, workspaceID, err := p.writeClientFor(ctx, in.WorkspaceID)
	if err != nil {
		return "", err
	}
	if err := client.StopWorkspace(ctx, workspaceID); err != nil {
		return "", err
	}
	return toJSON(map[string]any{"success": true, "workspace_id": workspaceID, "action": "stop"})
}

func startWorkspace(ctx context.Context, p *policy, in workspaceTarget) (string, error) {
	client, workspaceID, err := p.writeClientFor(ctx, in.WorkspaceID)
	if err != nil {
		return "", err
	}
	if err := client.StartWorkspace(ctx, workspaceID); err != nil {
		return "", err
	}
	return toJSON(map[string]any{"success": true, "workspace_id": workspaceID, "action": "start"})
}

// setDeletionProtectionInput 切换 workspace 删除保护开关。enabled 用指针区分"未传"与 false,
// 强制调用方显式表态(避免漏传字段被当成关闭保护)。
type setDeletionProtectionInput struct {
	WorkspaceID string `json:"workspace_id" jsonschema:"workspace (project) id"`
	Enabled     *bool  `json:"enabled" jsonschema:"true to enable deletion protection; false to disable it (required before delete_workspace)"`
	Region      string `json:"region,omitempty"`
}

// setWorkspaceDeletionProtection 开/关 workspace 删除保护。删除受保护的 workspace 会被服务端拒绝,
// 删除前需先用本工具关闭保护(enabled=false)。补齐 delete_workspace 在保护开启时无法经 MCP 清理的缺口。
func setWorkspaceDeletionProtection(ctx context.Context, p *policy, in setDeletionProtectionInput) (string, error) {
	if in.Enabled == nil {
		return "", errors.New("enabled is required: set false to disable deletion protection (allowing delete), true to enable it")
	}
	client, workspaceID, err := p.writeClientFor(ctx, in.WorkspaceID)
	if err != nil {
		return "", err
	}
	if err := client.ModifyWorkspaceDeletionProtectionPolicy(ctx, workspaceID, *in.Enabled); err != nil {
		return "", err
	}
	return toJSON(map[string]any{
		"success":             true,
		"workspace_id":        workspaceID,
		"deletion_protection": deletionProtectionLabel(*in.Enabled),
	})
}

func deletionProtectionLabel(enabled bool) string {
	if enabled {
		return "Enabled"
	}
	return "Disabled"
}

// deleteWorkspace permanently deletes a workspace. This is irreversible and is hidden by
// --read-only as a mutating tool; workspaces with deletion protection enabled are
// rejected by the backend and the error is propagated as-is. This fills the gap left by
// the legacy tool set, which only offered pause/restore and could not delete workspaces via MCP.
func deleteWorkspace(ctx context.Context, p *policy, in workspaceTarget) (string, error) {
	client, workspaceID, err := p.writeClientFor(ctx, in.WorkspaceID)
	if err != nil {
		return "", err
	}
	if _, err := client.DeleteWorkspace(ctx, workspaceID); err != nil {
		return "", err
	}
	return toJSON(map[string]any{"success": true, "workspace_id": workspaceID, "action": "delete"})
}
