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
	"regexp"
	"strings"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/byteplus"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/pagination"
	"github.com/go-errors/errors"
)

// pagesProjectNamePattern is the Pages project naming rule the backend enforces.
var pagesProjectNamePattern = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]*[a-z0-9])?$`)

// Preview-URL guidance shared across the Pages tools. The CLI prints the same
// hints on stderr; here the model only sees a tool's returned JSON, so the
// guidance rides along as a `note` field. The crux: get_pages_binding is the
// only source of an openable preview URL (its preview_domain carries a
// one-time token); the list tools return the bare, non-openable base domain.
const (
	pagesBareDomainNote = "The preview_domain in these results is the project's bare base domain; it carries no access token and will NOT open on its own. Call get_pages_binding (workspace_id, branch_id) and read its pages_project.preview_domain for an openable link (one-time token, short-lived)."

	pagesBindingOpenableNote = "pages_project.preview_domain is the openable site URL; open it as-is (it carries a one-time access token). Short-lived and single-use, so re-fetch for a fresh link."

	pagesDeployNextStep = "This deploy returns no site URL. Call get_pages_binding for the workspace/branch and read pages_project.preview_domain for the openable preview link (one-time token, short-lived)."
)

// pagesTools registers the Pages group: IGA Pages (static-site hosting)
// projects, their deployments, and the binding to a Supabase branch.
//
// The account-level tools (list projects, create/deploy by resource id) are
// hidden under a workspace-scoped server because they cannot be pinned to one
// workspace; the branch-scoped tools honour the scoped workspace.
func pagesTools() []toolSpec {
	return []toolSpec{
		defineTool(meta{
			name:        "list_pages_projects",
			title:       "List Pages projects",
			feature:     featurePages,
			description: "List IGA Pages projects, optionally filtered by name or by the Supabase workspace/branch they are bound to. The preview_domain in these results is the bare base domain and is NOT directly openable; only get_pages_binding returns the openable, token-carrying preview URL.",
		}, listPagesProjects),
		defineTool(meta{
			name:        "list_pages_deployments",
			title:       "List Pages deployments",
			feature:     featurePages,
			description: "List the deployment runs of a Pages project, newest first, including status and preview domain. That preview domain is the bare base domain and is NOT directly openable; use get_pages_binding for the openable, token-carrying preview URL.",
		}, listPagesDeployments),
		defineTool(meta{
			name:        "get_pages_env_vars",
			title:       "Get Pages env vars",
			feature:     featurePages,
			description: "List the Supabase environment variables available to inject into a Pages deployment for a branch. Values are masked unless show_values is true.",
		}, getPagesEnvVars),
		defineTool(meta{
			name:        "get_pages_binding",
			title:       "Get Pages binding",
			feature:     featurePages,
			description: "Show the Pages project bound to a Supabase branch and which environment variable names it injects. Its pages_project.preview_domain is the openable preview URL (one-time token, short-lived); the list tools return the bare, non-openable domain.",
		}, getPagesBinding),
		defineTool(meta{
			name:        "create_pages_project",
			title:       "Create Pages project",
			feature:     featurePages,
			mutating:    true,
			description: "Create a Pages project for a branch from an already-uploaded Pages resource id. The project name must contain only lowercase letters, digits, and hyphens. Set no_deploy to create the project without an initial deployment.",
		}, createPagesProject),
		defineTool(meta{
			name:        "deploy_pages_project",
			title:       "Deploy Pages project",
			feature:     featurePages,
			mutating:    true,
			description: "Start a new deployment of the Pages project bound to a branch from an already-uploaded Pages resource id. Returns no site URL; call get_pages_binding afterwards and read pages_project.preview_domain for the openable (short-lived) preview link.",
		}, deployPagesProject),
		defineTool(meta{
			name:        "bind_pages_project",
			title:       "Bind Pages project",
			feature:     featurePages,
			mutating:    true,
			description: "Bind an existing Pages project to a Supabase branch so the branch's environment variables can be injected into its builds. Use custom_prefix when the project is already bound to another branch, and framework_prefix for browser-exposed variables (for example VITE_, NEXT_PUBLIC_). Binding serves nothing by itself; deploy and then read get_pages_binding for the preview URL.",
		}, bindPagesProject),
		defineTool(meta{
			name:        "unbind_pages_project",
			title:       "Unbind Pages project",
			feature:     featurePages,
			mutating:    true,
			description: "Remove the Pages binding from a Supabase branch. The Pages project itself is account-level and is not deleted.",
		}, unbindPagesProject),
		defineTool(meta{
			name:        "sync_pages_env_vars",
			title:       "Sync Pages env vars",
			feature:     featurePages,
			mutating:    true,
			description: "Sync the branch's Supabase environment variables into its bound Pages project so the next build sees current values. Fails when no Pages project is bound to the branch.",
		}, syncPagesEnvVars),
	}
}

// pagesScopedInput targets one Supabase branch for the branch-scoped Pages tools.
type pagesScopedInput struct {
	WorkspaceID string `json:"workspace_id,omitempty" jsonschema:"Supabase workspace (project) id; omit when the server is scoped to a single workspace"`
	BranchID    string `json:"branch_id,omitempty" jsonschema:"branch id; defaults to the workspace's default branch"`
}

// pagesProjectView is the slim projection returned to the client.
type pagesProjectView struct {
	PagesProjectID   string `json:"pages_project_id"`
	PagesProjectName string `json:"pages_project_name,omitempty"`
	Status           string `json:"status,omitempty"`
	LatestDeploy     string `json:"latest_deploy,omitempty"`
	PreviewDomain    string `json:"preview_domain,omitempty"`
	CreatedAt        string `json:"created_at,omitempty"`
	UpdatedAt        string `json:"updated_at,omitempty"`
}

func toPagesProjectView(p byteplus.PagesProject) pagesProjectView {
	return pagesProjectView{
		PagesProjectID:   p.PagesProjectID,
		PagesProjectName: p.PagesProjectName,
		Status:           p.Status,
		LatestDeploy:     p.LatestDeploy,
		PreviewDomain:    p.PreviewDomain,
		CreatedAt:        p.CreateTime,
		UpdatedAt:        p.UpdateTime,
	}
}

type listPagesProjectsInput struct {
	Name        string `json:"name,omitempty" jsonschema:"filter by Pages project name"`
	WorkspaceID string `json:"workspace_id,omitempty" jsonschema:"optional Supabase workspace (project) id filter; applied automatically when the server is scoped to a single workspace"`
	BranchID    string `json:"branch_id,omitempty" jsonschema:"optional Supabase branch id filter"`
	Count       int    `json:"count,omitempty" jsonschema:"maximum number of projects to return per page; defaults to 10"`
	Offset      int    `json:"offset,omitempty" jsonschema:"pagination offset (number of projects to skip); defaults to 0"`
}

func listPagesProjects(ctx context.Context, p *policy, in listPagesProjectsInput) (string, error) {
	if err := pagination.ValidateOffset(in.Offset); err != nil {
		return "", err
	}
	workspaceFilter, err := pagesWorkspaceFilter(p, in.WorkspaceID)
	if err != nil {
		return "", err
	}
	client, err := p.readClient(ctx)
	if err != nil {
		return "", err
	}
	limit := listLimit(in.Count)
	result, err := client.ListPagesProjectsFiltered(ctx, byteplus.ListPagesProjectsParams{
		Name:        strings.TrimSpace(in.Name),
		WorkspaceID: workspaceFilter,
		BranchID:    strings.TrimSpace(in.BranchID),
		Limit:       limit,
		Offset:      in.Offset,
	})
	if err != nil {
		return "", err
	}
	views := make([]pagesProjectView, 0, len(result.Projects))
	for _, project := range result.Projects {
		views = append(views, toPagesProjectView(project))
	}
	out := pagination.NewListOutput(views, in.Offset, len(views), result.Total, limit)
	payload := map[string]any{
		"projects": out.Items,
		"count":    out.Count,
		"total":    out.Total,
		"limit":    out.Limit,
		"offset":   out.Offset,
	}
	if out.NextOffset != nil {
		payload["next_offset"] = *out.NextOffset
	}
	if anyPreviewDomain(views) {
		payload["note"] = pagesBareDomainNote
	}
	return toJSON(payload)
}

func anyPreviewDomain(views []pagesProjectView) bool {
	for _, view := range views {
		if strings.TrimSpace(view.PreviewDomain) != "" {
			return true
		}
	}
	return false
}

type listPagesDeploymentsInput struct {
	PagesProjectID string `json:"pages_project_id,omitempty" jsonschema:"id of the Pages project; omit to use the project bound to the branch"`
	WorkspaceID    string `json:"workspace_id,omitempty" jsonschema:"Supabase workspace (project) id; omit when the server is scoped to a single workspace"`
	BranchID       string `json:"branch_id,omitempty" jsonschema:"branch id; defaults to the workspace's default branch"`
	Count          int    `json:"count,omitempty" jsonschema:"maximum number of deployments to return per page; defaults to 10"`
	Offset         int    `json:"offset,omitempty" jsonschema:"pagination offset (number of deployments to skip); defaults to 0"`
}

// pagesDeployView is the slim projection returned to the client.
type pagesDeployView struct {
	DeployID       string `json:"deploy_id"`
	PagesProjectID string `json:"pages_project_id"`
	ResourceID     string `json:"resource_id,omitempty"`
	Status         string `json:"status,omitempty"`
	PreviewDomain  string `json:"preview_domain,omitempty"`
	CreatedAt      string `json:"created_at,omitempty"`
	UpdatedAt      string `json:"updated_at,omitempty"`
}

func listPagesDeployments(ctx context.Context, p *policy, in listPagesDeploymentsInput) (string, error) {
	if err := pagination.ValidateOffset(in.Offset); err != nil {
		return "", err
	}
	client, workspaceID, err := p.client(ctx, in.WorkspaceID)
	if err != nil {
		return "", err
	}
	branchID, err := client.ResolveDefaultBranchID(ctx, workspaceID, in.BranchID)
	if err != nil {
		return "", err
	}
	projectID := strings.TrimSpace(in.PagesProjectID)
	if projectID == "" {
		binding, bindErr := client.DescribePagesBinding(ctx, workspaceID, branchID)
		if bindErr != nil {
			return "", bindErr
		}
		projectID = strings.TrimSpace(binding.PagesProject.PagesProjectID)
		if projectID == "" {
			return "", errors.New("no Pages project is bound to this branch; pass pages_project_id or bind a project first")
		}
	}
	data, err := client.NewPagesDataClientForBranch(ctx, workspaceID, branchID)
	if err != nil {
		return "", err
	}
	limit := listLimit(in.Count)
	result, err := data.ListPagesDeploys(ctx, projectID, limit, in.Offset)
	if err != nil {
		return "", err
	}
	views := make([]pagesDeployView, 0, len(result.Deploys))
	for _, deploy := range result.Deploys {
		views = append(views, pagesDeployView{
			DeployID:       deploy.DeployID,
			PagesProjectID: deploy.PagesProjectID,
			ResourceID:     deploy.ResourceID,
			Status:         deploy.Status,
			PreviewDomain:  deploy.PreviewDomain,
			CreatedAt:      deploy.CreateTime,
			UpdatedAt:      deploy.UpdateTime,
		})
	}
	payload := map[string]any{
		"workspace_id":     workspaceID,
		"branch_id":        branchID,
		"pages_project_id": projectID,
		"deployments":      views,
		"count":            len(views),
		"total":            result.Total,
		"limit":            limit,
		"offset":           in.Offset,
	}
	for _, view := range views {
		if strings.TrimSpace(view.PreviewDomain) != "" {
			payload["note"] = pagesBareDomainNote
			break
		}
	}
	return toJSON(payload)
}

type getPagesEnvVarsInput struct {
	WorkspaceID string `json:"workspace_id,omitempty" jsonschema:"Supabase workspace (project) id; omit when the server is scoped to a single workspace"`
	BranchID    string `json:"branch_id,omitempty" jsonschema:"branch id; defaults to the workspace's default branch"`
	ShowValues  bool   `json:"show_values,omitempty" jsonschema:"return raw secret values instead of masked placeholders; defaults to false (masked)"`
}

type pagesEnvVarView struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

func getPagesEnvVars(ctx context.Context, p *policy, in getPagesEnvVarsInput) (string, error) {
	client, workspaceID, err := p.client(ctx, in.WorkspaceID)
	if err != nil {
		return "", err
	}
	branchID, err := client.ResolveDefaultBranchID(ctx, workspaceID, in.BranchID)
	if err != nil {
		return "", err
	}
	vars, err := client.DescribeSupabaseDeployEnvVars(ctx, workspaceID, branchID)
	if err != nil {
		return "", err
	}
	views := make([]pagesEnvVarView, 0, len(vars))
	for _, item := range vars {
		value := item.Value
		if !in.ShowValues && value != "" {
			value = "******"
		}
		views = append(views, pagesEnvVarView{Key: item.Key, Value: value})
	}
	return toJSON(map[string]any{
		"workspace_id": workspaceID,
		"branch_id":    branchID,
		"env_vars":     views,
		"count":        len(views),
		"masked":       !in.ShowValues,
	})
}

func getPagesBinding(ctx context.Context, p *policy, in pagesScopedInput) (string, error) {
	client, workspaceID, err := p.client(ctx, in.WorkspaceID)
	if err != nil {
		return "", err
	}
	branchID, err := client.ResolveDefaultBranchID(ctx, workspaceID, in.BranchID)
	if err != nil {
		return "", err
	}
	binding, err := client.DescribePagesBinding(ctx, workspaceID, branchID)
	if err != nil {
		return "", err
	}
	hasBinding := strings.TrimSpace(binding.Binding.PagesProjectID) != ""
	payload := map[string]any{
		"workspace_id": workspaceID,
		"branch_id":    branchID,
		"has_binding":  hasBinding,
	}
	if hasBinding {
		payload["binding"] = map[string]any{
			"pages_project_id": binding.Binding.PagesProjectID,
			"env_var_names":    binding.Binding.EnvVarNames,
			"framework_prefix": binding.Binding.FrameworkPrefix,
		}
	}
	if strings.TrimSpace(binding.PagesProject.PagesProjectID) != "" {
		payload["pages_project"] = toPagesProjectView(binding.PagesProject)
	}
	if strings.TrimSpace(binding.PagesProject.PreviewDomain) != "" {
		payload["note"] = pagesBindingOpenableNote
	}
	return toJSON(payload)
}

type createPagesProjectInput struct {
	Name          string `json:"name" jsonschema:"Pages project name: lowercase letters, digits, and hyphens only, with no leading or trailing hyphen"`
	ResourceID    string `json:"resource_id" jsonschema:"id of an already-uploaded Pages resource (the upload itself happens outside MCP)"`
	Scope         string `json:"scope,omitempty" jsonschema:"project scope: overseas (default), domestic, or global"`
	Framework     string `json:"framework,omitempty" jsonschema:"optional framework hint"`
	RootDir       string `json:"root_dir,omitempty" jsonschema:"optional project root directory"`
	OutputDir     string `json:"output_dir,omitempty" jsonschema:"optional build output directory"`
	BuildCmd      string `json:"build_cmd,omitempty" jsonschema:"optional build command"`
	InstallCmd    string `json:"install_cmd,omitempty" jsonschema:"optional dependency install command"`
	NodejsVersion string `json:"nodejs_version,omitempty" jsonschema:"optional Node.js version"`
	NoDeploy      bool   `json:"no_deploy,omitempty" jsonschema:"create the project without starting an initial deployment"`
	WorkspaceID   string `json:"workspace_id,omitempty" jsonschema:"Supabase workspace (project) id; omit when the server is scoped to a single workspace"`
	BranchID      string `json:"branch_id,omitempty" jsonschema:"branch id; defaults to the workspace's default branch"`
}

func createPagesProject(ctx context.Context, p *policy, in createPagesProjectInput) (string, error) {
	name := strings.TrimSpace(in.Name)
	if name == "" {
		return "", errors.New("name is required")
	}
	if !pagesProjectNamePattern.MatchString(name) {
		return "", errors.Errorf("invalid project name %q: use lowercase letters, numbers, and hyphens", name)
	}
	resourceID := strings.TrimSpace(in.ResourceID)
	if resourceID == "" {
		return "", errors.New("resource_id is required: upload the Pages source outside MCP first")
	}
	scope, err := normalizePagesScope(in.Scope)
	if err != nil {
		return "", err
	}
	client, workspaceID, err := p.writeClientFor(ctx, in.WorkspaceID)
	if err != nil {
		return "", err
	}
	branchID, err := client.ResolveDefaultBranchID(ctx, workspaceID, in.BranchID)
	if err != nil {
		return "", err
	}
	data, err := client.NewPagesDataClientForBranch(ctx, workspaceID, branchID)
	if err != nil {
		return "", err
	}
	project, err := data.CreatePagesProject(ctx, byteplus.CreatePagesProjectParams{
		Name: name, Scope: scope, ResourceID: resourceID, NoDeploy: in.NoDeploy,
		Config: byteplus.PagesProjectConfig{
			Framework:     trimmedStringPtr(in.Framework),
			RootDir:       trimmedStringPtr(in.RootDir),
			OutputDir:     trimmedStringPtr(in.OutputDir),
			BuildCmd:      trimmedStringPtr(in.BuildCmd),
			InstallCmd:    trimmedStringPtr(in.InstallCmd),
			NodejsVersion: trimmedStringPtr(in.NodejsVersion),
		},
	})
	if err != nil {
		return "", err
	}
	return toJSON(map[string]any{
		"success":      true,
		"workspace_id": workspaceID,
		"branch_id":    branchID,
		"project":      toPagesProjectView(project),
	})
}

type deployPagesProjectInput struct {
	ResourceID  string `json:"resource_id" jsonschema:"id of an already-uploaded Pages resource (the upload itself happens outside MCP)"`
	WorkspaceID string `json:"workspace_id,omitempty" jsonschema:"Supabase workspace (project) id; omit when the server is scoped to a single workspace"`
	BranchID    string `json:"branch_id,omitempty" jsonschema:"branch id; defaults to the workspace's default branch"`
}

func deployPagesProject(ctx context.Context, p *policy, in deployPagesProjectInput) (string, error) {
	resourceID := strings.TrimSpace(in.ResourceID)
	if resourceID == "" {
		return "", errors.New("resource_id is required: upload the Pages source outside MCP first")
	}
	client, workspaceID, err := p.writeClientFor(ctx, in.WorkspaceID)
	if err != nil {
		return "", err
	}
	branchID, err := client.ResolveDefaultBranchID(ctx, workspaceID, in.BranchID)
	if err != nil {
		return "", err
	}
	binding, err := client.DescribePagesBinding(ctx, workspaceID, branchID)
	if err != nil {
		return "", err
	}
	projectID := strings.TrimSpace(binding.PagesProject.PagesProjectID)
	if projectID == "" {
		return "", errors.New("no Pages project is bound to this branch; bind or create one first")
	}
	data, err := client.NewPagesDataClientForBranch(ctx, workspaceID, branchID)
	if err != nil {
		return "", err
	}
	if err := data.WaitForPagesProjectReady(ctx, projectID); err != nil {
		return "", err
	}
	deploy, err := data.CreatePagesDeploy(ctx, projectID, resourceID)
	if err != nil {
		return "", err
	}
	return toJSON(map[string]any{
		"success":          true,
		"workspace_id":     workspaceID,
		"branch_id":        branchID,
		"pages_project_id": projectID,
		"deploy":           deploy,
		"next_step":        pagesDeployNextStep,
	})
}

type bindPagesProjectInput struct {
	PagesProjectID  string `json:"pages_project_id" jsonschema:"id of the Pages project to bind"`
	CustomPrefix    string `json:"custom_prefix,omitempty" jsonschema:"environment variable prefix; required when the project is already bound to another branch"`
	FrameworkPrefix string `json:"framework_prefix,omitempty" jsonschema:"framework client prefix for browser-exposed Supabase environment variables (for example VITE_, NEXT_PUBLIC_)"`
	WorkspaceID     string `json:"workspace_id,omitempty" jsonschema:"Supabase workspace (project) id; omit when the server is scoped to a single workspace"`
	BranchID        string `json:"branch_id,omitempty" jsonschema:"branch id; defaults to the workspace's default branch"`
}

func bindPagesProject(ctx context.Context, p *policy, in bindPagesProjectInput) (string, error) {
	projectID := strings.TrimSpace(in.PagesProjectID)
	if projectID == "" {
		return "", errors.New("pages_project_id is required")
	}
	client, workspaceID, err := p.writeClientFor(ctx, in.WorkspaceID)
	if err != nil {
		return "", err
	}
	branchID, err := client.ResolveDefaultBranchID(ctx, workspaceID, in.BranchID)
	if err != nil {
		return "", err
	}
	if err := client.BindPagesProject(ctx, byteplus.BindPagesProjectParams{
		WorkspaceID: workspaceID, BranchID: branchID, PagesProjectID: projectID,
		CustomPrefix: strings.TrimSpace(in.CustomPrefix), FrameworkPrefix: strings.TrimSpace(in.FrameworkPrefix),
	}); err != nil {
		return "", err
	}
	return toJSON(map[string]any{
		"success":          true,
		"workspace_id":     workspaceID,
		"branch_id":        branchID,
		"pages_project_id": projectID,
		"next_step":        "Binding only injects environment variables; nothing is served until you deploy. Call deploy_pages_project, then get_pages_binding for the openable preview URL.",
	})
}

func unbindPagesProject(ctx context.Context, p *policy, in pagesScopedInput) (string, error) {
	client, workspaceID, err := p.writeClientFor(ctx, in.WorkspaceID)
	if err != nil {
		return "", err
	}
	branchID, err := client.ResolveDefaultBranchID(ctx, workspaceID, in.BranchID)
	if err != nil {
		return "", err
	}
	if err := client.UnbindPagesProject(ctx, workspaceID, branchID); err != nil {
		return "", err
	}
	return toJSON(map[string]any{
		"success":      true,
		"workspace_id": workspaceID,
		"branch_id":    branchID,
	})
}

func syncPagesEnvVars(ctx context.Context, p *policy, in pagesScopedInput) (string, error) {
	client, workspaceID, err := p.writeClientFor(ctx, in.WorkspaceID)
	if err != nil {
		return "", err
	}
	branchID, err := client.ResolveDefaultBranchID(ctx, workspaceID, in.BranchID)
	if err != nil {
		return "", err
	}
	binding, err := client.DescribePagesBinding(ctx, workspaceID, branchID)
	if err != nil {
		return "", err
	}
	projectID := strings.TrimSpace(binding.PagesProject.PagesProjectID)
	if projectID == "" {
		return "", errors.Errorf("no Pages project is bound to workspace %s branch %s; bind one first", workspaceID, branchID)
	}
	if err := client.SyncPagesDeployEnvVars(ctx, workspaceID, branchID, projectID); err != nil {
		return "", err
	}
	return toJSON(map[string]any{
		"success":          true,
		"workspace_id":     workspaceID,
		"branch_id":        branchID,
		"pages_project_id": projectID,
	})
}

// pagesWorkspaceFilter resolves the optional workspace filter for
// list_pages_projects. Under a workspace-scoped server the scoped workspace wins
// and a mismatched caller value is rejected; otherwise the caller value passes
// through verbatim (empty lists across the whole account).
func pagesWorkspaceFilter(p *policy, input string) (string, error) {
	input = strings.TrimSpace(input)
	if p.workspaceRef != "" {
		if input != "" && input != p.workspaceRef {
			return "", errors.Errorf("workspace %q is not allowed; this server is scoped to %s", input, p.workspaceRef)
		}
		return p.workspaceRef, nil
	}
	return input, nil
}

func normalizePagesScope(scope string) (string, error) {
	scope = strings.TrimSpace(scope)
	if scope == "" {
		return "overseas", nil
	}
	switch scope {
	case "domestic", "overseas", "global":
		return scope, nil
	default:
		return "", errors.New("invalid scope: expected domestic, overseas, or global")
	}
}

// trimmedStringPtr converts an optional tool argument into the pointer form the
// Pages config expects, dropping blanks so an omitted flag stays unset.
func trimmedStringPtr(value string) *string {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}
