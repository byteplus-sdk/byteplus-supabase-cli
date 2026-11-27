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

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/byteplus"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils"
	"github.com/go-errors/errors"
)

type RenameParams struct {
	WorkspaceID   string
	WorkspaceName string
}

type DeletionProtectionParams struct {
	WorkspaceID string
	Enabled     bool
}

type ComputeSettingsParams struct {
	WorkspaceID           string
	AutoScalingLimitMinCU float64
	AutoScalingLimitMaxCU float64
	SuspendTimeoutSeconds *int
	ServiceType           string
}

type WorkspaceSettingsParams struct {
	WorkspaceID           string
	HistoryRetentionHours int
}

func RenameWorkspace(ctx context.Context, params RenameParams) error {
	return runWorkspaceWriteAction(ctx, params.WorkspaceID, func(client *byteplus.Client, workspace byteplus.Workspace) error {
		if err := client.ModifyWorkspaceName(ctx, workspace.WorkspaceID, params.WorkspaceName); err != nil {
			return err
		}
		fmt.Printf("Renamed workspace: %s [%s] -> %s [%s]\n", utils.Aqua(workspace.WorkspaceName), utils.Aqua(workspace.WorkspaceID), utils.Aqua(params.WorkspaceName), utils.Aqua(workspace.WorkspaceID))
		return nil
	})
}

func ModifyDeletionProtection(ctx context.Context, params DeletionProtectionParams) error {
	status := "Disabled"
	if params.Enabled {
		status = "Enabled"
	}
	return runWorkspaceWriteAction(ctx, params.WorkspaceID, func(client *byteplus.Client, workspace byteplus.Workspace) error {
		if err := client.ModifyWorkspaceDeletionProtectionPolicy(ctx, workspace.WorkspaceID, params.Enabled); err != nil {
			return err
		}
		fmt.Printf("Updated deletion protection for workspace %s [%s]: %s\n", utils.Aqua(workspace.WorkspaceName), utils.Aqua(workspace.WorkspaceID), utils.Aqua(status))
		return nil
	})
}

func ModifyComputeSettings(ctx context.Context, params ComputeSettingsParams) error {
	return runConfirmedWorkspaceAction(ctx, params.WorkspaceID, "modify compute settings for", func(client *byteplus.Client, workspace byteplus.Workspace) error {
		if _, err := client.ModifyComputeSettings(ctx, workspace.WorkspaceID, byteplus.ModifyComputeSettingsParams{
			AutoScalingLimitMinCU: params.AutoScalingLimitMinCU,
			AutoScalingLimitMaxCU: params.AutoScalingLimitMaxCU,
			SuspendTimeoutSeconds: params.SuspendTimeoutSeconds,
			ServiceType:           params.ServiceType,
		}); err != nil {
			return err
		}
		// Echo only the fields this invocation actually sent, so the output never
		// implies a field was set when the CLI did not change it. Min/max CU are
		// always sent (required flags) and apply to the chosen service-type
		// compute; SuspendTimeoutSeconds (workspace-level) is only sent when the
		// caller passed --suspend-timeout-seconds. We print the requested values
		// rather than re-reading the response, which reports the Database compute
		// (ComputeSettings) even for a Supabase-scoped change.
		serviceType := params.ServiceType
		if serviceType == "" {
			serviceType = byteplus.ServiceTypeSupabase
		}
		fmt.Printf("Updated %s compute settings for workspace %s [%s]:\n", serviceType, utils.Aqua(workspace.WorkspaceName), utils.Aqua(workspace.WorkspaceID))
		fmt.Printf("  AutoScalingLimitMinCU: %v\n", params.AutoScalingLimitMinCU)
		fmt.Printf("  AutoScalingLimitMaxCU: %v\n", params.AutoScalingLimitMaxCU)
		if params.SuspendTimeoutSeconds != nil {
			fmt.Printf("  SuspendTimeoutSeconds: %d\n", *params.SuspendTimeoutSeconds)
		}
		return nil
	})
}

func ModifyWorkspaceSettings(ctx context.Context, params WorkspaceSettingsParams) error {
	return runConfirmedWorkspaceAction(ctx, params.WorkspaceID, "modify workspace settings for", func(client *byteplus.Client, workspace byteplus.Workspace) error {
		updated, err := client.ModifyWorkspaceSettings(ctx, workspace.WorkspaceID, byteplus.ModifyWorkspaceSettingsParams{
			HistoryRetentionHours: params.HistoryRetentionHours,
		})
		if err != nil {
			return err
		}
		if updated.WorkspaceID == "" {
			updated = workspace
			updated.WorkspaceSetting.HistoryRetentionHours = params.HistoryRetentionHours
		}
		fmt.Printf("Updated workspace settings for workspace %s [%s]:\n", utils.Aqua(workspace.WorkspaceName), utils.Aqua(workspace.WorkspaceID))
		fmt.Printf("  HistoryRetentionHours: %d\n", updated.WorkspaceSetting.HistoryRetentionHours)
		return nil
	})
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

func runConfirmedWorkspaceAction(ctx context.Context, workspaceID, action string, run func(*byteplus.Client, byteplus.Workspace) error) error {
	cfgSet, err := byteplus.LoadConfigSetFromEnv()
	if err != nil {
		return err
	}
	workspace, cfg, err := findSupabaseWorkspace(ctx, cfgSet, workspaceID)
	if err != nil {
		return err
	}
	if err := confirmWorkspaceAction(ctx, action, workspace.WorkspaceID); err != nil {
		return err
	}
	return run(byteplus.NewWriteClient(cfg), workspace)
}

func confirmWorkspaceAction(ctx context.Context, action, workspaceID string) error {
	title := fmt.Sprintf("Do you want to %s workspace %s?", action, utils.Aqua(workspaceID))
	if shouldRun, err := utils.NewConsole().PromptYesNo(ctx, title, false); err != nil {
		return err
	} else if !shouldRun {
		return errors.New(context.Canceled)
	}
	return nil
}

func findSupabaseWorkspace(ctx context.Context, cfgSet byteplus.ConfigSet, workspaceID string) (byteplus.Workspace, byteplus.Config, error) {
	workspace, cfg, _, err := byteplus.FindManageableWorkspace(ctx, cfgSet, workspaceID)
	return workspace, cfg, err
}
