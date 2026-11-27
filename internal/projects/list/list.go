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

// Copyright (c) 2021 Supabase, Inc. and contributors
//
// This file has been modified by BytePlus Pte. Ltd.
//
// Original file was released under MIT License, with the full license text
// available at https://github.com/supabase/cli/blob/main/LICENSE.
//
// This modified file is released under the same license.

package list

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/byteplus"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/pagination"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils"
	"github.com/go-errors/errors"
	"github.com/spf13/afero"
)

type RunParams struct {
	// WorkspaceID selects a single workspace for --detail instead of listing
	// every workspace of the project. It is a workspace, not a project: the
	// ByteAIDAP project arrives as ProjectName.
	WorkspaceID string
	Detail      bool
	ProjectName string
	Limit       int
	Offset      int
}

// projectOutput is the snake_case projection of a ByteAIDAP project used for
// structured (JSON/YAML/TOML) list output, so `projects list` exposes the same
// tidy field style as `workspaces list`/`branches list` instead of the SDK's
// PascalCase wire names.
type projectOutput struct {
	ProjectID   string `json:"project_id" toml:"project_id" yaml:"project_id"`
	ProjectName string `json:"project_name" toml:"project_name" yaml:"project_name"`
	ProjectDesc string `json:"project_desc" toml:"project_desc" yaml:"project_desc"`
	Owner       string `json:"owner" toml:"owner" yaml:"owner"`
	CreateTime  string `json:"create_time" toml:"create_time" yaml:"create_time"`
	UpdateTime  string `json:"update_time" toml:"update_time" yaml:"update_time"`
}

func mapBytePlusProjectEntry(project byteplus.Project) projectOutput {
	return projectOutput{
		ProjectID:   project.ProjectID,
		ProjectName: project.ProjectName,
		ProjectDesc: project.ProjectDesc,
		Owner:       project.Owner,
		CreateTime:  project.CreateTime,
		UpdateTime:  project.UpdateTime,
	}
}

func Run(ctx context.Context, fsys afero.Fs, params ...RunParams) error {
	var runParams RunParams
	if len(params) > 0 {
		runParams = params[0]
	}
	return runBytePlus(ctx, fsys, runParams)
}

func RunProjectsFiltered(ctx context.Context, limit, offset int, search string, owners ...string) error {
	if limit < 0 || limit > pagination.MaxLimit {
		return errors.New("invalid --limit. Expected a value from 0 to 100.")
	}
	if err := pagination.ValidateOffset(offset); err != nil {
		return errors.Errorf("invalid --offset. %w.", err)
	}
	limit = pagination.NormalizeListLimit(limit)

	cfg, err := byteplus.LoadConfigSetFromEnv()
	if err != nil {
		return err
	}
	client := byteplus.NewClient(cfg.SiteConfig())
	page, err := client.ListProjectsFiltered(ctx, limit, offset, strings.TrimSpace(search), owners...)
	if err != nil {
		return err
	}
	projects := make([]byteplus.Project, 0, len(page.Projects))
	for _, project := range page.Projects {
		projects = append(projects, byteplus.Project{
			ProjectID:   project.ProjectID,
			ProjectName: project.ProjectName,
			ProjectDesc: project.ProjectDesc,
			Owner:       project.Owner,
			CreateTime:  project.CreateTime,
			UpdateTime:  project.UpdateTime,
		})
	}
	return renderProjects(projects, page.Total, offset, limit)
}

func renderProjects(projects []byteplus.Project, total, offset, limit int) error {
	switch utils.OutputFormat.Value {
	case utils.OutputPretty:
		if err := renderProjectsTable(projects); err != nil {
			return err
		}
		pagination.FprintFooter(os.Stderr, "projects", "", offset, len(projects), total, limit)
		return nil
	case utils.OutputEnv:
		return errors.New(utils.ErrEnvNotSupported)
	default:
		items := make([]projectOutput, 0, len(projects))
		for _, project := range projects {
			items = append(items, mapBytePlusProjectEntry(project))
		}
		return utils.EncodeOutput(utils.OutputFormat.Value, os.Stdout,
			pagination.NewListOutput(items, offset, len(items), total, limit))
	}
}

func renderProjectsTable(projects []byteplus.Project) error {
	table := `PROJECT ID|PROJECT NAME|OWNER|DESCRIPTION|CREATED AT (UTC)|UPDATED AT (UTC)
|-|-|-|-|-|-|
`
	for _, project := range projects {
		table += fmt.Sprintf(
			"|`%s`|`%s`|`%s`|`%s`|`%s`|`%s`|\n",
			project.ProjectID,
			strings.ReplaceAll(project.ProjectName, "|", "\\|"),
			strings.ReplaceAll(project.Owner, "|", "\\|"),
			strings.ReplaceAll(project.ProjectDesc, "|", "\\|"),
			utils.FormatTimestamp(project.CreateTime),
			utils.FormatTimestamp(project.UpdateTime),
		)
	}
	return utils.RenderTable(table)
}

func RunFavoriteProjects(ctx context.Context, limit, offset int, search string, _ bool) error {
	return errors.New("projects list --star is not supported by the BytePlus AIDAP SDK")
}

type byteplusProject struct {
	AccountID     string `json:"account_id" toml:"account_id" yaml:"account_id"`
	ReferenceID   string `json:"reference_id" toml:"reference_id" yaml:"reference_id"`
	Name          string `json:"name" toml:"name" yaml:"name"`
	Region        string `json:"region" toml:"region" yaml:"region"`
	Status        string `json:"status" toml:"status" yaml:"status"`
	EngineType    string `json:"engine_type" toml:"engine_type" yaml:"engine_type"`
	EngineVersion string `json:"engine_version" toml:"engine_version" yaml:"engine_version"`
	CreatedAt     string `json:"created_at" toml:"created_at" yaml:"created_at"`
}

type byteplusProjectDetail struct {
	AccountID                string  `json:"account_id" toml:"account_id" yaml:"account_id"`
	ReferenceID              string  `json:"reference_id" toml:"reference_id" yaml:"reference_id"`
	Name                     string  `json:"name" toml:"name" yaml:"name"`
	Region                   string  `json:"region" toml:"region" yaml:"region"`
	Status                   string  `json:"status" toml:"status" yaml:"status"`
	EngineType               string  `json:"engine_type" toml:"engine_type" yaml:"engine_type"`
	EngineVersion            string  `json:"engine_version" toml:"engine_version" yaml:"engine_version"`
	CreatedAt                string  `json:"created_at" toml:"created_at" yaml:"created_at"`
	ProjectName              string  `json:"project_name" toml:"project_name" yaml:"project_name"`
	UpdateTime               string  `json:"update_time" toml:"update_time" yaml:"update_time"`
	CreationSource           string  `json:"creation_source" toml:"creation_source" yaml:"creation_source"`
	DeletionProtectionStatus string  `json:"deletion_protection_status" toml:"deletion_protection_status" yaml:"deletion_protection_status"`
	InternetProtocol         string  `json:"internet_protocol" toml:"internet_protocol" yaml:"internet_protocol"`
	DNSVisibility            bool    `json:"dns_visibility" toml:"dns_visibility" yaml:"dns_visibility"`
	SharedPrivateNetwork     bool    `json:"shared_private_network" toml:"shared_private_network" yaml:"shared_private_network"`
	VpcID                    string  `json:"vpc_id" toml:"vpc_id" yaml:"vpc_id"`
	SubnetID                 string  `json:"subnet_id" toml:"subnet_id" yaml:"subnet_id"`
	DeletionProtection       string  `json:"deletion_protection" toml:"deletion_protection" yaml:"deletion_protection"`
	HistoryRetentionHours    int     `json:"history_retention_hours" toml:"history_retention_hours" yaml:"history_retention_hours"`
	PublicConnection         string  `json:"public_connection" toml:"public_connection" yaml:"public_connection"`
	DatabaseComputeMinCU     float64 `json:"database_compute_min_cu" toml:"database_compute_min_cu" yaml:"database_compute_min_cu"`
	DatabaseComputeMaxCU     float64 `json:"database_compute_max_cu" toml:"database_compute_max_cu" yaml:"database_compute_max_cu"`
	SupabaseComputeMinCU     float64 `json:"supabase_compute_min_cu" toml:"supabase_compute_min_cu" yaml:"supabase_compute_min_cu"`
	SupabaseComputeMaxCU     float64 `json:"supabase_compute_max_cu" toml:"supabase_compute_max_cu" yaml:"supabase_compute_max_cu"`
	EnableAnalytics          string  `json:"enable_analytics" toml:"enable_analytics" yaml:"enable_analytics"`
	SuspendTimeoutSeconds    int     `json:"suspend_timeout_seconds" toml:"suspend_timeout_seconds" yaml:"suspend_timeout_seconds"`
	DataSizeTotalBytes       int64   `json:"data_size_total_bytes" toml:"data_size_total_bytes" yaml:"data_size_total_bytes"`
	DataSizeUsedBytes        int64   `json:"data_size_used_bytes" toml:"data_size_used_bytes" yaml:"data_size_used_bytes"`
	StorageSizeUsedBytes     int64   `json:"storage_size_used_bytes" toml:"storage_size_used_bytes" yaml:"storage_size_used_bytes"`
	BranchCreatedNum         int64   `json:"branch_created_num" toml:"branch_created_num" yaml:"branch_created_num"`
	FunctionCallNum          int64   `json:"function_call_num" toml:"function_call_num" yaml:"function_call_num"`
	UsageStatTime            string  `json:"usage_stat_time" toml:"usage_stat_time" yaml:"usage_stat_time"`
}

func runBytePlus(ctx context.Context, fsys afero.Fs, params RunParams) error {
	cfgSet, err := byteplus.LoadConfigSetFromEnv()
	if err != nil {
		return err
	}
	if params.Detail && params.WorkspaceID == "" {
		return errors.New("missing workspace id. Supply --workspace-id with --detail.")
	}
	if params.WorkspaceID != "" {
		return runBytePlusDetail(ctx, cfgSet, params.WorkspaceID)
	}
	// The BytePlus gateway scopes DescribeWorkspaces by ByteAIDAP Project ID
	// (the API field is misleadingly named ProjectName, but IAM permission
	// scopes are registered per project id, e.g. "aidap_demo", not per display
	// name). The caller resolves it — from --project-id or the picker — before
	// getting here, so an empty one is a programming error, not a prompt.
	if strings.TrimSpace(params.ProjectName) == "" {
		return errors.New("missing ByteAIDAP project. Supply --project-id <project-id>; run `projects list` to see the ones you can use.")
	}
	// One call for the whole site: DescribeWorkspaces takes no region and one
	// gateway serves every region of a site, so the listing is already
	// site-wide and --limit/--offset describe one stable page of it.
	query := byteplus.ListWorkspacesParams{
		ProjectName: params.ProjectName,
		Limit:       params.Limit,
		Offset:      params.Offset,
	}
	client := byteplus.NewClient(cfgSet.SiteConfig())
	result, err := client.ListWorkspaces(ctx, query)
	if err != nil {
		return errors.Errorf("failed to list workspaces (project %s): %w", params.ProjectName, err)
	}
	workspaces := result.Workspaces
	projects := make([]byteplusProject, 0, len(workspaces))
	for _, workspace := range workspaces {
		project := mapBytePlusProject(workspace)
		projects = append(projects, project)
	}
	switch utils.OutputFormat.Value {
	case utils.OutputPretty:
		table := `ACCOUNT ID|REFERENCE ID|NAME|REGION|STATUS|ENGINE|CREATED AT (UTC)
|-|-|-|-|-|-|-|
`
		for _, project := range projects {
			table += fmt.Sprintf(
				"|`%s`|`%s`|`%s`|`%s`|`%s`|`%s`|`%s`|\n",
				project.AccountID,
				project.ReferenceID,
				strings.ReplaceAll(project.Name, "|", "\\|"),
				project.Region,
				project.Status,
				project.EngineType,
				utils.FormatTimestamp(project.CreatedAt),
			)
		}
		if err := utils.RenderTable(table); err != nil {
			return err
		}
		scope := ""
		if params.ProjectName != "" {
			scope = fmt.Sprintf("in project %s", params.ProjectName)
		}
		pagination.FprintFooter(os.Stderr, "workspaces", scope, params.Offset, len(projects), result.Total, params.Limit)
		return nil
	case utils.OutputEnv:
		return errors.New(utils.ErrEnvNotSupported)
	}
	return utils.EncodeOutput(utils.OutputFormat.Value, os.Stdout,
		pagination.NewListOutput(projects, params.Offset, len(projects), result.Total, params.Limit))
}

func runBytePlusDetail(ctx context.Context, cfgSet byteplus.ConfigSet, workspaceID string) error {
	if workspaceID == "" {
		return errors.New("missing workspace id. Supply --workspace-id.")
	}
	workspace, _, _, err := byteplus.FindManageableWorkspace(ctx, cfgSet, workspaceID)
	if err != nil {
		return err
	}
	project := mapBytePlusProjectDetail(workspace)
	switch utils.OutputFormat.Value {
	case utils.OutputPretty:
		table := `REFERENCE ID|NAME|REGION|STATUS|ENGINE|PUBLIC CONNECTION|CREATED AT (UTC)
|-|-|-|-|-|-|-|
`
		table += fmt.Sprintf(
			"|`%s`|`%s`|`%s`|`%s`|`%s`|`%s`|`%s`|\n",
			project.ReferenceID,
			strings.ReplaceAll(project.Name, "|", "\\|"),
			project.Region,
			project.Status,
			project.EngineType,
			project.PublicConnection,
			utils.FormatTimestamp(project.CreatedAt),
		)
		return utils.RenderTable(table)
	case utils.OutputToml:
		return utils.EncodeOutput(utils.OutputFormat.Value, os.Stdout, struct {
			Project byteplusProjectDetail `toml:"project"`
		}{
			Project: project,
		})
	case utils.OutputEnv:
		return errors.New(utils.ErrEnvNotSupported)
	}
	return utils.EncodeOutput(utils.OutputFormat.Value, os.Stdout, project)
}

func mapBytePlusProject(workspace byteplus.Workspace) byteplusProject {
	return byteplusProject{
		AccountID:     workspace.AccountID,
		ReferenceID:   workspace.WorkspaceID,
		Name:          workspace.WorkspaceName,
		Region:        workspace.RegionID,
		Status:        workspace.WorkspaceStatus,
		EngineType:    workspace.EngineType,
		EngineVersion: workspace.EngineVersion,
		CreatedAt:     workspace.CreateTime,
	}
}

func mapBytePlusProjectDetail(workspace byteplus.Workspace) byteplusProjectDetail {
	return byteplusProjectDetail{
		AccountID:                workspace.AccountID,
		ReferenceID:              workspace.WorkspaceID,
		Name:                     workspace.WorkspaceName,
		Region:                   workspace.RegionID,
		Status:                   workspace.WorkspaceStatus,
		EngineType:               workspace.EngineType,
		EngineVersion:            workspace.EngineVersion,
		CreatedAt:                workspace.CreateTime,
		ProjectName:              workspace.ProjectName,
		UpdateTime:               workspace.UpdateTime,
		CreationSource:           workspace.CreationSource,
		DeletionProtectionStatus: workspace.DeletionProtectionStatus,
		InternetProtocol:         workspace.InternetProtocol,
		DNSVisibility:            workspace.DNSVisibility,
		SharedPrivateNetwork:     workspace.SharedPrivateNetwork,
		VpcID:                    workspace.VpcID,
		SubnetID:                 workspace.SubnetID,
		DeletionProtection:       workspace.WorkspaceSetting.DeletionProtection,
		HistoryRetentionHours:    workspace.WorkspaceSetting.HistoryRetentionHours,
		PublicConnection:         workspace.WorkspaceSetting.PublicConnection,
		DatabaseComputeMinCU:     workspace.ComputeSettings.AutoScalingLimitMinCU,
		DatabaseComputeMaxCU:     workspace.ComputeSettings.AutoScalingLimitMaxCU,
		SupabaseComputeMinCU:     workspace.BaasComputeSettings.AutoScalingLimitMinCU,
		SupabaseComputeMaxCU:     workspace.BaasComputeSettings.AutoScalingLimitMaxCU,
		EnableAnalytics:          firstNonEmpty(workspace.BaasComputeSettings.EnableAnalytics, workspace.ComputeSettings.EnableAnalytics),
		SuspendTimeoutSeconds:    workspace.BaasComputeSettings.SuspendTimeoutSeconds,
		DataSizeTotalBytes:       workspace.WorkspaceUsage.DataSizeTotalBytes,
		DataSizeUsedBytes:        workspace.WorkspaceUsage.DataSizeUsedBytes,
		StorageSizeUsedBytes:     workspace.WorkspaceUsage.StorageSizeUsedBytes,
		BranchCreatedNum:         workspace.WorkspaceUsage.BranchCreatedNum,
		FunctionCallNum:          workspace.WorkspaceUsage.FunctionCallNum,
		UsageStatTime:            workspace.WorkspaceUsage.StatTime,
	}
}

// firstNonEmpty returns the first non-empty string, used for workspace-level
// settings the backend may report on either compute config.
func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}
