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
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils"
	"github.com/go-errors/errors"
)

type UpdateParams struct {
	WorkspaceID           string
	BranchID              string
	ComputeID             string
	ComputeName           string
	AutoScalingLimitMinCU float64
	AutoScalingLimitMaxCU float64
	ModifySpec            bool
}

func Update(ctx context.Context, params UpdateParams) error {
	cfgSet, err := byteplus.LoadConfigSetFromEnv()
	if err != nil {
		return err
	}
	workspace, cfg, client, err := resolveWorkspace(ctx, cfgSet, params.WorkspaceID)
	if err != nil {
		return err
	}
	branchID, err := client.ResolveDefaultBranchID(ctx, workspace.WorkspaceID, strings.TrimSpace(params.BranchID))
	if err != nil {
		return err
	}
	current, err := client.DescribeBranchCompute(ctx, workspace.WorkspaceID, branchID, params.ComputeID)
	if err != nil {
		return err
	}
	title := fmt.Sprintf("Do you want to update compute %s in project %s?", utils.Aqua(params.ComputeID), utils.Aqua(workspace.WorkspaceID))
	if shouldRun, err := utils.NewConsole().PromptYesNo(ctx, title, false); err != nil {
		return err
	} else if !shouldRun {
		return errors.New(context.Canceled)
	}
	writeClient := byteplus.NewWriteClient(cfg)
	updated := current
	if params.ComputeName != "" {
		if err := writeClient.ModifyComputeName(ctx, byteplus.ModifyComputeNameParams{
			WorkspaceID: workspace.WorkspaceID,
			ComputeID:   params.ComputeID,
			ComputeName: params.ComputeName,
		}); err != nil {
			return err
		}
		updated.ComputeName = params.ComputeName
	}
	if params.ModifySpec {
		specUpdated, err := writeClient.ModifyComputeSpec(ctx, byteplus.ModifyComputeSpecParams{
			WorkspaceID:           workspace.WorkspaceID,
			ComputeID:             params.ComputeID,
			AutoScalingLimitMinCU: params.AutoScalingLimitMinCU,
			AutoScalingLimitMaxCU: params.AutoScalingLimitMaxCU,
		})
		if err != nil {
			return err
		}
		if specUpdated.ComputeID != "" {
			updated = specUpdated
			if params.ComputeName != "" {
				updated.ComputeName = params.ComputeName
			}
		} else {
			updated.AutoScalingLimitMinCU = params.AutoScalingLimitMinCU
			updated.AutoScalingLimitMaxCU = params.AutoScalingLimitMaxCU
		}
	}
	switch utils.OutputFormat.Value {
	case utils.OutputPretty:
		fmt.Printf("Updated compute %s:\n", utils.Aqua(params.ComputeID))
		if params.ComputeName != "" {
			fmt.Printf("  ComputeName: %s\n", updated.ComputeName)
		}
		if params.ModifySpec {
			fmt.Printf("  AutoScalingLimitMinCU: %v\n", updated.AutoScalingLimitMinCU)
			fmt.Printf("  AutoScalingLimitMaxCU: %v\n", updated.AutoScalingLimitMaxCU)
		}
		return nil
	case utils.OutputToml:
		return utils.EncodeOutput(utils.OutputFormat.Value, os.Stdout, struct {
			Compute byteplus.Compute `toml:"compute"`
		}{
			Compute: updated,
		})
	case utils.OutputEnv:
		return errors.New(utils.ErrEnvNotSupported)
	}
	return utils.EncodeOutput(utils.OutputFormat.Value, os.Stdout, updated)
}

func resolveWorkspace(ctx context.Context, cfgSet byteplus.ConfigSet, workspaceID string) (byteplus.Workspace, byteplus.Config, *byteplus.Client, error) {
	return byteplus.FindManageableWorkspace(ctx, cfgSet, workspaceID)
}
