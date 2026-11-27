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

package manage

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/byteplus"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/pagination"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils"
	"github.com/go-errors/errors"
)

type BranchActionParams struct {
	WorkspaceID    string
	BranchID       string
	RestoreTime    string
	SourceBranchID string
	Search         string
	Limit          int
	Offset         int
}

type GetDefaultParams struct {
	WorkspaceID string
}

type UpdateStudioLoginParams struct {
	WorkspaceID string
	BranchID    string
	Username    string
	Password    string
}

type UpdateStudioLoginResult struct {
	WorkspaceID string `json:"WorkspaceId" toml:"workspace_id" yaml:"workspace_id"`
	BranchID    string `json:"BranchId" toml:"branch_id" yaml:"branch_id"`
	Username    string `json:"Username" toml:"username" yaml:"username"`
}

func RunGetDefault(ctx context.Context, params GetDefaultParams) error {
	return runWorkspaceAction(ctx, params.WorkspaceID, func(client *byteplus.Client, workspace byteplus.Workspace) error {
		result, err := client.DescribeDefaultBranch(ctx, workspace.WorkspaceID)
		if err != nil {
			return err
		}
		if result.Branch.BranchID == "" {
			return errors.Errorf("default branch for workspace %s not found", workspace.WorkspaceID)
		}
		switch utils.OutputFormat.Value {
		case utils.OutputPretty:
			return utils.RenderTable(toBranchMarkdown(branchDetailFromBranch(result.Branch)))
		case utils.OutputToml:
			return utils.EncodeOutput(utils.OutputFormat.Value, os.Stdout, struct {
				Branch byteplus.Branch `toml:"branch"`
			}{
				Branch: result.Branch,
			})
		case utils.OutputEnv:
			return errors.New(utils.ErrEnvNotSupported)
		}
		return utils.EncodeOutput(utils.OutputFormat.Value, os.Stdout, result)
	})
}

func RunSetDefault(ctx context.Context, params BranchActionParams) error {
	return runWorkspaceWriteAction(ctx, params.WorkspaceID, func(client *byteplus.Client, workspace byteplus.Workspace) error {
		if err := confirmBranchAction(ctx, "set branch "+params.BranchID+" as default"); err != nil {
			return err
		}
		result, err := client.SetAsDefaultBranch(ctx, workspace.WorkspaceID, params.BranchID)
		if err != nil {
			return err
		}
		if result.Branch.BranchID == "" {
			return errors.Errorf("branch %s not found", params.BranchID)
		}
		fmt.Fprintln(os.Stderr, "Set default preview branch:", result.Branch.BranchID)
		switch utils.OutputFormat.Value {
		case utils.OutputPretty:
			return utils.RenderTable(toBranchMarkdown(result.Branch))
		case utils.OutputToml:
			return utils.EncodeOutput(utils.OutputFormat.Value, os.Stdout, struct {
				Branch byteplus.BranchDetail `toml:"branch"`
			}{
				Branch: result.Branch,
			})
		case utils.OutputEnv:
			return errors.New(utils.ErrEnvNotSupported)
		}
		return utils.EncodeOutput(utils.OutputFormat.Value, os.Stdout, result)
	})
}

func RunRestart(ctx context.Context, params BranchActionParams) error {
	return runWorkspaceWriteAction(ctx, params.WorkspaceID, func(client *byteplus.Client, workspace byteplus.Workspace) error {
		if err := confirmBranchAction(ctx, "restart branch "+params.BranchID); err != nil {
			return err
		}
		result, err := client.RestartBranch(ctx, byteplus.RestartBranchParams{
			WorkspaceID: workspace.WorkspaceID,
			BranchID:    params.BranchID,
		})
		if err != nil {
			return err
		}
		fmt.Fprintln(os.Stderr, "Restarted preview branch:", result.BranchID)
		switch utils.OutputFormat.Value {
		case utils.OutputPretty:
			return nil
		case utils.OutputToml:
			return utils.EncodeOutput(utils.OutputFormat.Value, os.Stdout, struct {
				WorkspaceID string `toml:"workspace_id"`
				BranchID    string `toml:"branch_id"`
			}{
				WorkspaceID: result.WorkspaceID,
				BranchID:    result.BranchID,
			})
		case utils.OutputEnv:
			return errors.New(utils.ErrEnvNotSupported)
		}
		return utils.EncodeOutput(utils.OutputFormat.Value, os.Stdout, result)
	})
}

func RunUpdateStudioLogin(ctx context.Context, params UpdateStudioLoginParams) error {
	return runWorkspaceWriteAction(ctx, params.WorkspaceID, func(client *byteplus.Client, workspace byteplus.Workspace) error {
		if err := confirmBranchAction(ctx, "update Studio login for branch "+params.BranchID); err != nil {
			return err
		}
		if err := client.ResetWorkspaceAccountPassword(ctx, byteplus.ResetWorkspaceAccountPasswordParams{
			WorkspaceID:     workspace.WorkspaceID,
			BranchID:        params.BranchID,
			AccountName:     params.Username,
			AccountPassword: params.Password,
		}); err != nil {
			return err
		}
		result := UpdateStudioLoginResult{
			WorkspaceID: workspace.WorkspaceID,
			BranchID:    params.BranchID,
			Username:    params.Username,
		}
		switch utils.OutputFormat.Value {
		case utils.OutputPretty:
			fmt.Printf("Updated Studio login for branch %s (username: %s).\n", utils.Aqua(params.BranchID), utils.Aqua(params.Username))
			return nil
		case utils.OutputEnv:
			return errors.New(utils.ErrEnvNotSupported)
		}
		return utils.EncodeOutput(utils.OutputFormat.Value, os.Stdout, result)
	})
}

func RunRestoreWindow(ctx context.Context, params BranchActionParams) error {
	return runWorkspaceAction(ctx, params.WorkspaceID, func(client *byteplus.Client, workspace byteplus.Workspace) error {
		window, err := client.GetRestoreWindow(ctx, workspace.WorkspaceID, params.BranchID)
		if err != nil {
			return err
		}
		if window.BranchID == "" {
			return errors.Errorf("restore window for branch %s not found", params.BranchID)
		}
		switch utils.OutputFormat.Value {
		case utils.OutputPretty:
			return utils.RenderTable(toRestoreWindowMarkdown([]byteplus.RestoreWindow{window}))
		case utils.OutputToml:
			return utils.EncodeOutput(utils.OutputFormat.Value, os.Stdout, struct {
				RestoreWindow byteplus.RestoreWindow `toml:"restore_window"`
			}{
				RestoreWindow: window,
			})
		case utils.OutputEnv:
			return errors.New(utils.ErrEnvNotSupported)
		}
		return utils.EncodeOutput(utils.OutputFormat.Value, os.Stdout, window)
	})
}

func RunRestorable(ctx context.Context, params BranchActionParams) error {
	return runWorkspaceAction(ctx, params.WorkspaceID, func(client *byteplus.Client, workspace byteplus.Workspace) error {
		result, err := client.DescribeRestorableBranches(ctx, byteplus.DescribeRestorableBranchesParams{
			WorkspaceID: workspace.WorkspaceID,
			Time:        params.RestoreTime,
			Search:      params.Search,
			Limit:       params.Limit,
			Offset:      params.Offset,
		})
		if err != nil {
			return err
		}
		switch utils.OutputFormat.Value {
		case utils.OutputPretty:
			if err := utils.RenderTable(toRestorableBranchesMarkdown(result)); err != nil {
				return err
			}
			pagination.FprintFooter(os.Stderr, "restorable branches", "", params.Offset, len(result.Branches), result.Total, params.Limit)
			return nil
		case utils.OutputEnv:
			return errors.New(utils.ErrEnvNotSupported)
		}
		return utils.EncodeOutput(utils.OutputFormat.Value, os.Stdout, restorableListOutput{
			Items:          result.Branches,
			RestoreWindows: result.RestoreWindows,
			Count:          len(result.Branches),
			Total:          result.Total,
			Limit:          params.Limit,
			Offset:         params.Offset,
			NextOffset:     pagination.NewListOutput(result.Branches, params.Offset, len(result.Branches), result.Total, params.Limit).NextOffset,
		})
	})
}

type restorableListOutput struct {
	Items          []byteplus.Branch        `json:"items" toml:"items" yaml:"items"`
	RestoreWindows []byteplus.RestoreWindow `json:"restore_windows" toml:"restore_windows" yaml:"restore_windows"`
	Count          int                      `json:"count" toml:"count" yaml:"count"`
	Total          int                      `json:"total" toml:"total" yaml:"total"`
	Limit          int                      `json:"limit" toml:"limit" yaml:"limit"`
	Offset         int                      `json:"offset" toml:"offset" yaml:"offset"`
	NextOffset     *int                     `json:"next_offset,omitempty" toml:"next_offset,omitempty" yaml:"next_offset,omitempty"`
}

func RunRestore(ctx context.Context, params BranchActionParams) error {
	return runWorkspaceWriteAction(ctx, params.WorkspaceID, func(client *byteplus.Client, workspace byteplus.Workspace) error {
		action := "restore branch " + params.BranchID + " to " + params.RestoreTime
		if params.SourceBranchID != "" {
			action += " from source branch " + params.SourceBranchID
		}
		if err := confirmBranchAction(ctx, action); err != nil {
			return err
		}
		result, err := client.BranchRestore(ctx, byteplus.BranchRestoreParams{
			WorkspaceID:    workspace.WorkspaceID,
			BranchID:       params.BranchID,
			Time:           params.RestoreTime,
			SourceBranchID: params.SourceBranchID,
		})
		if err != nil {
			return err
		}
		fmt.Fprintln(os.Stderr, "Restored preview branch:", result.BranchID)
		switch utils.OutputFormat.Value {
		case utils.OutputPretty:
			if result.BackupBranchID != "" {
				fmt.Fprintln(os.Stderr, "Backup branch:", result.BackupBranchID)
			}
			return nil
		case utils.OutputToml:
			return utils.EncodeOutput(utils.OutputFormat.Value, os.Stdout, struct {
				WorkspaceID    string `toml:"workspace_id"`
				BranchID       string `toml:"branch_id"`
				SourceBranchID string `toml:"source_branch_id,omitempty"`
				Time           string `toml:"time,omitempty"`
				BackupBranchID string `toml:"backup_branch_id,omitempty"`
			}{
				WorkspaceID:    result.WorkspaceID,
				BranchID:       result.BranchID,
				SourceBranchID: result.SourceBranchID,
				Time:           result.Time,
				BackupBranchID: result.BackupBranchID,
			})
		case utils.OutputEnv:
			return errors.New(utils.ErrEnvNotSupported)
		}
		return utils.EncodeOutput(utils.OutputFormat.Value, os.Stdout, result)
	})
}

func runWorkspaceAction(ctx context.Context, workspaceID string, run func(*byteplus.Client, byteplus.Workspace) error) error {
	cfgSet, err := byteplus.LoadConfigSetFromEnv()
	if err != nil {
		return err
	}
	workspace, cfg, err := findSupabaseWorkspace(ctx, cfgSet, workspaceID)
	if err != nil {
		return err
	}
	return run(byteplus.NewClient(cfg), workspace)
}

func runWorkspaceWriteAction(ctx context.Context, workspaceID string, run func(*byteplus.Client, byteplus.Workspace) error) error {
	cfgSet, err := byteplus.LoadConfigSetFromEnv()
	if err != nil {
		return err
	}
	workspace, cfg, err := findSupabaseWorkspace(ctx, cfgSet, workspaceID)
	if err != nil {
		return err
	}
	return run(byteplus.NewWriteClient(cfg), workspace)
}

func confirmBranchAction(ctx context.Context, action string) error {
	title := fmt.Sprintf("Do you want to %s?", utils.Aqua(action))
	if shouldRun, err := utils.NewConsole().PromptYesNo(ctx, title, false); err != nil {
		return err
	} else if !shouldRun {
		return errors.New(context.Canceled)
	}
	return nil
}

func toBranchMarkdown(branch byteplus.BranchDetail) string {
	var table strings.Builder
	table.WriteString(`|ID|NAME|STATUS|DEFAULT|PROTECTED|ARCHIVED|INIT SOURCE|CREATED AT|UPDATED AT|
|-|-|-|-|-|-|-|-|-|
`)
	fmt.Fprintf(&table, "|`%s`|`%s`|`%s`|`%t`|`%t`|`%t`|`%s`|`%s`|`%s`|\n",
		branch.BranchID,
		strings.ReplaceAll(branch.BranchName, "|", "\\|"),
		branch.BranchStatus,
		branch.Default,
		branch.Protected,
		branch.Archived,
		branch.InitSource,
		branch.CreateTime,
		branch.UpdateTime)
	return table.String()
}

func toRestoreWindowMarkdown(windows []byteplus.RestoreWindow) string {
	var table strings.Builder
	table.WriteString(`|BRANCH ID|WINDOW SIZE SECONDS|BRANCH CREATED AT|START TIME|END TIME|
|-|-|-|-|-|
`)
	for _, window := range windows {
		fmt.Fprintf(&table, "|`%s`|`%d`|`%s`|`%s`|`%s`|\n",
			window.BranchID,
			window.WindowSizeSeconds,
			window.BranchCreationTime,
			window.StartTime,
			window.EndTime)
	}
	return table.String()
}

func toRestorableBranchesMarkdown(result byteplus.DescribeRestorableBranchesResult) string {
	windows := make(map[string]byteplus.RestoreWindow, len(result.RestoreWindows))
	for _, window := range result.RestoreWindows {
		windows[window.BranchID] = window
	}
	var table strings.Builder
	table.WriteString(`|ID|NAME|STATUS|DEFAULT|START TIME|END TIME|WINDOW SIZE SECONDS|
|-|-|-|-|-|-|-|
`)
	for _, branch := range result.Branches {
		window := windows[branch.BranchID]
		fmt.Fprintf(&table, "|`%s`|`%s`|`%s`|`%t`|`%s`|`%s`|`%d`|\n",
			branch.BranchID,
			strings.ReplaceAll(branch.BranchName, "|", "\\|"),
			branch.BranchStatus,
			branch.Default,
			window.StartTime,
			window.EndTime,
			window.WindowSizeSeconds)
	}
	return table.String()
}

func branchDetailFromBranch(branch byteplus.Branch) byteplus.BranchDetail {
	return byteplus.BranchDetail{
		WorkspaceID:  branch.WorkspaceID,
		BranchID:     branch.BranchID,
		BranchName:   branch.BranchName,
		BranchStatus: branch.BranchStatus,
		Default:      branch.Default,
		Protected:    branch.Protected,
		Archived:     branch.Archived,
		InitSource:   branch.InitSource,
		CreateTime:   branch.CreateTime,
		UpdateTime:   branch.UpdateTime,
	}
}

func findSupabaseWorkspace(ctx context.Context, cfgSet byteplus.ConfigSet, workspaceID string) (byteplus.Workspace, byteplus.Config, error) {
	workspace, cfg, _, err := byteplus.FindManageableWorkspace(ctx, cfgSet, workspaceID)
	return workspace, cfg, err
}
