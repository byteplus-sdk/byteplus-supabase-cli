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

package delete

import (
	"context"
	"fmt"
	"net/http"
	"os"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/branches/pause"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/byteplus"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils"
	"github.com/byteplus-sdk/byteplus-supabase-cli/pkg/api"
	"github.com/go-errors/errors"
)

type RunBytePlusParams struct {
	WorkspaceID string
	BranchID    string
}

func Run(ctx context.Context, branchId string, force *bool) error {
	projectRef, err := pause.GetBranchProjectRef(ctx, branchId)
	if err != nil {
		return err
	}
	resp, err := utils.GetSupabase().V1DeleteABranchWithResponse(ctx, projectRef, &api.V1DeleteABranchParams{
		Force: force,
	})
	if err != nil {
		return errors.Errorf("failed to delete preview branch: %w", err)
	} else if resp.StatusCode() != http.StatusOK {
		return errors.Errorf("unexpected delete branch status %d: %s", resp.StatusCode(), string(resp.Body))
	}
	fmt.Fprintln(os.Stderr, "Deleted preview branch:", projectRef)
	return nil
}

func RunBytePlus(ctx context.Context, params RunBytePlusParams) error {
	cfgSet, err := byteplus.LoadConfigSetFromEnv()
	if err != nil {
		return err
	}
	workspace, cfg, err := findSupabaseWorkspace(ctx, cfgSet, params.WorkspaceID)
	if err != nil {
		return err
	}
	if err := preRunBytePlus(ctx, params.BranchID); err != nil {
		return err
	}
	result, err := byteplus.NewWriteClient(cfg).DeleteBranch(ctx, workspace.WorkspaceID, params.BranchID)
	if err != nil {
		return err
	}
	if result.BranchID == "" {
		result.BranchID = params.BranchID
	}
	if result.WorkspaceID == "" {
		result.WorkspaceID = workspace.WorkspaceID
	}
	switch utils.OutputFormat.Value {
	case utils.OutputPretty:
		fmt.Fprintln(os.Stderr, "Deleted preview branch:", result.BranchID)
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
}

func preRunBytePlus(ctx context.Context, branchID string) error {
	title := fmt.Sprintf("Do you want to delete branch %s? This action is irreversible.", utils.Aqua(branchID))
	if shouldDelete, err := utils.NewConsole().PromptYesNo(ctx, title, false); err != nil {
		return err
	} else if !shouldDelete {
		return errors.New(context.Canceled)
	}
	return nil
}

func findSupabaseWorkspace(ctx context.Context, cfgSet byteplus.ConfigSet, workspaceID string) (byteplus.Workspace, byteplus.Config, error) {
	workspace, cfg, _, err := byteplus.FindManageableWorkspace(ctx, cfgSet, workspaceID)
	return workspace, cfg, err
}
