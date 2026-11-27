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

package cmd

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/byteplus"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/pagination"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/projects/list"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils/flags"
	"github.com/go-errors/errors"
	"github.com/spf13/afero"
	"github.com/spf13/cobra"
	"golang.org/x/term"
)

var volcProjectName string

var (
	byteplusDefaultListLimit = pagination.DefaultLimit
	dbPassword               string
)

// promptBytePlusProjectID lists the ByteAIDAP projects visible in the current
// region and asks which one to use.
func promptBytePlusProjectID(ctx context.Context, title string) (string, error) {
	if !term.IsTerminal(int(os.Stdin.Fd())) {
		// Check before listing: there is nobody to answer the prompt, so the
		// round trip would be wasted.
		return "", errors.New("missing ByteAIDAP project. Supply --project-id <project-id>; run `projects list` to see the ones you can use.")
	}
	cfgSet, err := byteplus.LoadConfigSetFromEnv()
	if err != nil {
		return "", err
	}
	// This legacy picker is still used by workspace commands, which have not
	// yet migrated to the Console STS client.
	client := byteplus.NewClient(cfgSet.SiteConfig())
	choice, err := utils.PromptPaged(
		ctx,
		func(offset int) (utils.PagedPage, error) {
			page, err := client.ListProjects(ctx, pagination.InteractiveLimit, offset)
			if err != nil {
				return utils.PagedPage{}, errors.Errorf("failed to list ByteAIDAP projects: %w", err)
			}
			items := make([]utils.PromptItem, 0, len(page.Projects))
			for _, project := range page.Projects {
				id := strings.TrimSpace(project.ProjectID)
				if id == "" {
					continue
				}
				items = append(items, utils.PromptItem{
					Summary: id,
					Details: fmt.Sprintf("name: %s, owner: %s", project.ProjectName, project.Owner),
				})
			}
			if len(items) == 0 && offset == 0 {
				return utils.PagedPage{}, errors.New("no visible ByteAIDAP projects; create one or ask the project owner to grant access.")
			}
			return utils.PagedPage{Items: items, Count: len(page.Projects), Total: page.Total}, nil
		},
		func(offset, pageEnd, total int) string {
			return fmt.Sprintf("%s (showing %d-%d of %d):", title, offset+1, pageEnd, total)
		},
	)
	if err != nil {
		return "", err
	}
	fmt.Fprintln(os.Stderr, "Selected project:", choice.Summary)
	return choice.Summary, nil
}

func validateBytePlusPageFlags(limit, offset int, _ bool) error {
	if limit < 0 || limit > pagination.MaxLimit {
		return utils.NewValidationError("invalid --limit. Expected a value from 0 to 100.")
	}
	if err := pagination.ValidateOffset(offset); err != nil {
		return utils.ValidationErrorf("invalid --offset. %v.", err)
	}
	return nil
}

func normalizeBytePlusPageLimit(limit int) int {
	return pagination.NormalizeListLimit(limit)
}

func normalizeOperationStatus(value string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "":
		return "", nil
	case "start":
		return "Start", nil
	case "running":
		return "Running", nil
	case "success":
		return "Success", nil
	case "failed":
		return "Failed", nil
	default:
		return "", utils.NewValidationError("invalid --status. Expected Start, Running, Success, or Failed.")
	}
}

func validateOperationTimeRange(start, end string) error {
	var startTime, endTime time.Time
	var err error
	if strings.TrimSpace(start) != "" {
		startTime, err = time.Parse(time.RFC3339, strings.TrimSpace(start))
		if err != nil {
			return utils.NewValidationError("invalid --start-time. Expected RFC3339 format like 2026-05-25T10:00:00Z.")
		}
	}
	if strings.TrimSpace(end) != "" {
		endTime, err = time.Parse(time.RFC3339, strings.TrimSpace(end))
		if err != nil {
			return utils.NewValidationError("invalid --end-time. Expected RFC3339 format like 2026-05-25T10:00:00Z.")
		}
	}
	if !startTime.IsZero() && !endTime.IsZero() && startTime.After(endTime) {
		return utils.NewValidationError("--start-time must be earlier than or equal to --end-time.")
	}
	return nil
}

func promptBytePlusFloat64(ctx context.Context, label string, current float64) (float64, error) {
	input, err := utils.NewConsole().PromptText(ctx, fmt.Sprintf("%s (current: %v): ", label, current))
	if err != nil {
		return 0, err
	}
	if strings.TrimSpace(input) == "" {
		return current, nil
	}
	value, err := strconv.ParseFloat(strings.TrimSpace(input), 64)
	if err != nil {
		return 0, errors.Errorf("invalid %s: %w", label, err)
	}
	return value, nil
}

func describeBytePlusComputeSettingsForPrompt(ctx context.Context, workspaceID, serviceType string) (byteplus.Compute, error) {
	cfgSet, err := byteplus.LoadConfigSetFromEnv()
	if err != nil {
		return byteplus.Compute{}, err
	}
	workspace, _, client, err := byteplus.FindManageableWorkspace(ctx, cfgSet, workspaceID)
	if err != nil {
		return byteplus.Compute{}, err
	}
	defaultBranch, err := client.DescribeDefaultBranch(ctx, workspace.WorkspaceID)
	if err != nil {
		return byteplus.Compute{}, err
	}
	branchID := defaultBranch.Branch.BranchID
	if branchID == "" {
		return byteplus.Compute{}, errors.Errorf("failed to resolve default branch for workspace %s", workspace.WorkspaceID)
	}
	computes, err := client.DescribeComputes(ctx, workspace.WorkspaceID, branchID, serviceType)
	if err != nil {
		return byteplus.Compute{}, err
	}
	for _, compute := range computes.Computes {
		if strings.EqualFold(compute.ServiceType, serviceType) {
			return compute, nil
		}
	}
	return byteplus.Compute{}, errors.Errorf("no %s compute found for workspace %s branch %s", serviceType, workspace.WorkspaceID, branchID)
}

// validateBytePlusSuspendTimeout enforces the range both --suspend-timeout-seconds
// flags document. `create` used to accept anything from -1 up, so a value like
// 42 passed the CLI and was refused by the gateway — with a worse message than
// the one the flag's own help text implies.
func validateBytePlusSuspendTimeout(suspendTimeout *int) error {
	if suspendTimeout == nil {
		return nil
	}
	if *suspendTimeout < -1 || (*suspendTimeout > 0 && *suspendTimeout < 300) || *suspendTimeout > 604800 {
		return utils.NewValidationError("invalid --suspend-timeout-seconds. Expected -1, 0, or a value between 300 and 604800.")
	}
	return nil
}

func getBytePlusWorkspaceForRead(ctx context.Context, prompt string) (byteplus.Workspace, error) {
	fsys := afero.NewOsFs()
	if flags.Target.WorkspaceID == "" {
		if err := loadOrPromptBytePlusProjectRef(ctx, fsys, prompt); err != nil {
			return byteplus.Workspace{}, err
		}
	} else if err := byteplus.RequireAccessKeysEnv(); err != nil {
		return byteplus.Workspace{}, err
	}
	cfgSet, err := byteplus.LoadConfigSetFromEnv()
	if err != nil {
		return byteplus.Workspace{}, err
	}
	workspace, _, _, err := byteplus.FindManageableWorkspace(ctx, cfgSet, flags.Target.WorkspaceID)
	return workspace, err
}

type workspaceDeletionProtectionOutput struct {
	WorkspaceID        string `json:"workspace_id" yaml:"workspace_id" toml:"workspace_id"`
	DeletionProtection string `json:"deletion_protection" yaml:"deletion_protection" toml:"deletion_protection"`
	ProtectionStatus   string `json:"deletion_protection_status" yaml:"deletion_protection_status" toml:"deletion_protection_status"`
}

func outputWorkspaceDeletionProtection(workspace byteplus.Workspace) error {
	output := workspaceDeletionProtectionOutput{
		WorkspaceID:        workspace.WorkspaceID,
		DeletionProtection: workspace.WorkspaceSetting.DeletionProtection,
		ProtectionStatus:   workspace.DeletionProtectionStatus,
	}
	if utils.OutputFormat.Value != utils.OutputPretty {
		return utils.EncodeOutput(utils.OutputFormat.Value, os.Stdout, output)
	}
	return utils.RenderTable(fmt.Sprintf(
		"|WORKSPACE ID|DELETION PROTECTION|STATUS|\n|-|-|-|\n|`%s`|`%s`|`%s`|\n",
		utils.FormatTableValue(output.WorkspaceID),
		utils.FormatTableValue(output.DeletionProtection),
		utils.FormatTableValue(output.ProtectionStatus),
	))
}

type workspaceComputeSettingsOutput struct {
	WorkspaceID           string  `json:"workspace_id" yaml:"workspace_id" toml:"workspace_id"`
	ServiceType           string  `json:"service_type" yaml:"service_type" toml:"service_type"`
	AutoScalingLimitMinCU float64 `json:"auto_scaling_limit_min_cu" yaml:"auto_scaling_limit_min_cu" toml:"auto_scaling_limit_min_cu"`
	AutoScalingLimitMaxCU float64 `json:"auto_scaling_limit_max_cu" yaml:"auto_scaling_limit_max_cu" toml:"auto_scaling_limit_max_cu"`
	SuspendTimeoutSeconds int     `json:"suspend_timeout_seconds" yaml:"suspend_timeout_seconds" toml:"suspend_timeout_seconds"`
}

func outputWorkspaceComputeSettings(workspace byteplus.Workspace, compute byteplus.Compute) error {
	output := workspaceComputeSettingsOutput{
		WorkspaceID:           workspace.WorkspaceID,
		ServiceType:           byteplus.ServiceTypeSupabase,
		AutoScalingLimitMinCU: compute.AutoScalingLimitMinCU,
		AutoScalingLimitMaxCU: compute.AutoScalingLimitMaxCU,
		SuspendTimeoutSeconds: workspace.BaasComputeSettings.SuspendTimeoutSeconds,
	}
	if utils.OutputFormat.Value != utils.OutputPretty {
		return utils.EncodeOutput(utils.OutputFormat.Value, os.Stdout, output)
	}
	return utils.RenderTable(fmt.Sprintf(
		"|WORKSPACE ID|SERVICE TYPE|MIN CU|MAX CU|SUSPEND TIMEOUT SECONDS|\n|-|-|-|-|-|\n|`%s`|`%s`|`%v`|`%v`|`%d`|\n",
		utils.FormatTableValue(output.WorkspaceID),
		utils.FormatTableValue(output.ServiceType),
		output.AutoScalingLimitMinCU,
		output.AutoScalingLimitMaxCU,
		output.SuspendTimeoutSeconds,
	))
}

type workspaceSettingsOutput struct {
	WorkspaceID           string `json:"workspace_id" yaml:"workspace_id" toml:"workspace_id"`
	HistoryRetentionHours int    `json:"history_retention_hours" yaml:"history_retention_hours" toml:"history_retention_hours"`
	PublicConnection      string `json:"public_connection" yaml:"public_connection" toml:"public_connection"`
	DeletionProtection    string `json:"deletion_protection" yaml:"deletion_protection" toml:"deletion_protection"`
}

func outputWorkspaceSettings(workspace byteplus.Workspace) error {
	output := workspaceSettingsOutput{
		WorkspaceID:           workspace.WorkspaceID,
		HistoryRetentionHours: workspace.WorkspaceSetting.HistoryRetentionHours,
		PublicConnection:      workspace.WorkspaceSetting.PublicConnection,
		DeletionProtection:    workspace.WorkspaceSetting.DeletionProtection,
	}
	if utils.OutputFormat.Value != utils.OutputPretty {
		return utils.EncodeOutput(utils.OutputFormat.Value, os.Stdout, output)
	}
	return utils.RenderTable(fmt.Sprintf(
		"|WORKSPACE ID|HISTORY RETENTION HOURS|PUBLIC CONNECTION|DELETION PROTECTION|\n|-|-|-|-|\n|`%s`|`%d`|`%s`|`%s`|\n",
		utils.FormatTableValue(output.WorkspaceID),
		output.HistoryRetentionHours,
		utils.FormatTableValue(output.PublicConnection),
		utils.FormatTableValue(output.DeletionProtection),
	))
}

func promptBytePlusProjectRef(ctx context.Context, projectID, title string) error {
	if !term.IsTerminal(int(os.Stdin.Fd())) {
		// Check before listing: there is nobody to answer the prompt.
		return utils.NewValidationError("missing workspace id. Supply --workspace-id; run `workspaces list` to see the ones you can use.")
	}
	cfgSet, err := byteplus.LoadConfigSetFromEnv()
	if err != nil {
		return err
	}
	choice, err := promptBytePlusWorkspaceID(ctx, cfgSet, projectID, title)
	if err != nil {
		return err
	}
	flags.Target.WorkspaceID = choice
	fmt.Fprintln(os.Stderr, "Selected workspace:", flags.Target.WorkspaceID)
	return nil
}

func promptBytePlusWorkspaceID(ctx context.Context, cfgSet byteplus.ConfigSet, projectID, title string) (string, error) {
	client := byteplus.NewClient(cfgSet.SiteConfig())
	choice, err := utils.PromptPaged(
		ctx,
		func(offset int) (utils.PagedPage, error) {
			page, err := client.ListWorkspaces(ctx, byteplus.ListWorkspacesParams{
				ProjectName: projectID,
				Limit:       pagination.InteractiveLimit,
				Offset:      offset,
			})
			if err != nil {
				return utils.PagedPage{}, errors.Errorf("failed to list workspaces (project %s): %w", projectID, err)
			}
			items := make([]utils.PromptItem, 0, len(page.Workspaces))
			for _, workspace := range page.Workspaces {
				items = append(items, utils.PromptItem{
					Summary: workspace.WorkspaceID,
					Details: fmt.Sprintf("name: %s, project: %s, region: %s, status: %s", workspace.WorkspaceName, workspace.ProjectName, workspace.RegionID, workspace.WorkspaceStatus),
				})
			}
			if len(items) == 0 && offset == 0 {
				return utils.PagedPage{}, errors.Errorf("no Supabase workspaces in project %s. Create one with `workspaces create --project-id %s`, or pick another project with --project-id.", projectID, projectID)
			}
			return utils.PagedPage{Items: items, Count: page.Count, Total: page.Total}, nil
		},
		func(offset, pageEnd, total int) string {
			return fmt.Sprintf("%s (showing %d-%d of %d):", title, offset+1, pageEnd, total)
		},
	)
	if err != nil {
		return "", err
	}
	return choice.Summary, nil
}

// Every BytePlus command resolves the same two-level target, in this order:
//
//	project    --project-id    > pick from the projects you can see > error
//	workspace  --workspace-id  > pick from that project's workspaces > error
//
// Each level is scoped by the one above it, and nothing is ever guessed: with no
// flag the CLI asks, and with no terminal to ask in it says which flag to pass.
// Scoping the workspace list by a chosen project also keeps the CLI off projects
// the caller has no resource permission on.

// requireBytePlusProject resolves the ByteAIDAP project level of the chain.
func requireBytePlusProject(ctx context.Context, fsys afero.Fs) (string, error) {
	_ = fsys
	if err := byteplus.RequireAccessKeysEnv(); err != nil {
		return "", err
	}
	if id := strings.TrimSpace(volcProjectName); id != "" {
		return id, nil
	}
	return promptBytePlusProjectID(ctx, "Select a project:")
}

// loadOrPromptBytePlusProjectRef resolves the workspace level of the chain,
// leaving the result in flags.Target.WorkspaceID. The choice lives for this command
// only; nothing is written to disk.
func loadOrPromptBytePlusProjectRef(ctx context.Context, fsys afero.Fs, titles ...string) error {
	if flags.Target.WorkspaceID != "" {
		return nil
	}
	projectID, err := requireBytePlusProject(ctx, fsys)
	if err != nil {
		return err
	}
	title := "Select a workspace:"
	if len(titles) > 0 && titles[0] != "" {
		title = titles[0]
	}
	return promptBytePlusProjectRef(ctx, projectID, title)
}
func newProjectsCmd(ctx RuntimeContext) *cobra.Command {
	_ = ctx
	command := &cobra.Command{
		GroupID: groupManagementAPI,
		Use:     "projects",
		Short:   "List ByteAIDAP projects",
		Long:    "List ByteAIDAP projects. After selecting a project, use `workspaces` to list or manage the Supabase workspaces that belong to it.",
	}
	base := CommandSpec{Plane: PlaneControl, Mutation: MutationReadOnly}
	ApplyCommandSpec(command, base)
	addSpecCommands(command, []specCommand{
		{newProjectsListCmd(), base},
		{newProjectsSearchCmd(), base},
	})
	return command
}

func newProjectsListCmd() *cobra.Command {
	var limit, offset int
	var search string
	var starred bool
	command := &cobra.Command{
		Use:   "list",
		Short: "List ByteAIDAP projects",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := validateBytePlusPageFlags(limit, offset, false); err != nil {
				return err
			}
			normalized := normalizeBytePlusPageLimit(limit)
			if starred {
				return list.RunFavoriteProjects(cmd.Context(), normalized, offset, search, false)
			}
			return list.RunProjectsFiltered(cmd.Context(), normalized, offset, search)
		},
	}
	command.Flags().IntVar(&limit, "limit", byteplusDefaultListLimit, "Maximum number of projects to return (0-100; 0 means 100).")
	command.Flags().IntVar(&offset, "offset", 0, "Number of projects to skip before returning results.")
	command.Flags().StringVar(&search, "search", "", "Filter projects by project name.")
	command.Flags().BoolVar(&starred, "star", false, "List favorited ByteAIDAP projects.")
	return command
}

func newProjectsSearchCmd() *cobra.Command {
	var name string
	var mine bool
	var limit, offset int
	command := &cobra.Command{
		Use:   "search",
		Short: "Search ByteAIDAP projects by name or owner",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if !mine && strings.TrimSpace(name) == "" {
				return utils.NewValidationError("projects search requires --name <project-name> or --mine")
			}
			if err := validateBytePlusPageFlags(limit, offset, false); err != nil {
				return err
			}
			if mine {
				return utils.NewValidationError("projects search --mine is not supported by the BytePlus Console/AIDAP project view")
			}
			return list.RunProjectsFiltered(cmd.Context(), normalizeBytePlusPageLimit(limit), offset, name)
		},
	}
	command.Flags().StringVar(&name, "name", "", "Filter projects by project name.")
	command.Flags().BoolVar(&mine, "mine", false, "List projects owned by the logged-in user.")
	command.Flags().IntVar(&limit, "limit", byteplusDefaultListLimit, "Maximum number of projects to return.")
	command.Flags().IntVar(&offset, "offset", 0, "Number of matching projects to skip.")
	return command
}
