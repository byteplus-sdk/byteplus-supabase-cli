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
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils/flags"
	"github.com/byteplus-sdk/byteplus-supabase-cli/pkg/api"
	"github.com/go-errors/errors"
	"github.com/spf13/afero"
)

type RunBytePlusParams struct {
	WorkspaceID string
	Search      string
	ParentID    string
	Limit       int
	Offset      int
}

func Run(ctx context.Context, fsys afero.Fs) error {
	branches, err := ListBranch(ctx, flags.Target.ProjectID)
	if err != nil {
		return err
	}

	switch utils.OutputFormat.Value {
	case utils.OutputPretty:
		table := ToMarkdown(branches)
		return utils.RenderTable(table)
	case utils.OutputToml:
		return utils.EncodeOutput(utils.OutputFormat.Value, os.Stdout, struct {
			Branches []api.BranchResponse `toml:"branches"`
		}{
			Branches: branches,
		})
	case utils.OutputEnv:
		return errors.New(utils.ErrEnvNotSupported)
	}

	return utils.EncodeOutput(utils.OutputFormat.Value, os.Stdout, branches)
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
	var result byteplus.DescribeBranchesResult
	if params.ParentID != "" {
		query := byteplus.DescribeChildBranchesParams{
			WorkspaceID: workspace.WorkspaceID,
			ParentID:    params.ParentID,
			Limit:       params.Limit,
			Offset:      params.Offset,
		}
		result, err = byteplus.NewClient(cfg).DescribeChildBranches(ctx, query)
	} else {
		query := byteplus.DescribeBranchesParams{
			WorkspaceID: workspace.WorkspaceID,
			Search:      params.Search,
			Limit:       params.Limit,
			Offset:      params.Offset,
		}
		result, err = byteplus.NewClient(cfg).DescribeBranches(ctx, query)
	}
	if err != nil {
		return err
	}
	switch utils.OutputFormat.Value {
	case utils.OutputPretty:
		if err := utils.RenderTable(toBytePlusMarkdown(result.Branches)); err != nil {
			return err
		}
		pagination.FprintFooter(os.Stderr, "branches", "", params.Offset, len(result.Branches), result.Total, params.Limit)
		return nil
	case utils.OutputEnv:
		return errors.New(utils.ErrEnvNotSupported)
	}
	items := make([]branchOutput, 0, len(result.Branches))
	for _, branch := range result.Branches {
		items = append(items, mapBytePlusBranch(branch))
	}
	return utils.EncodeOutput(utils.OutputFormat.Value, os.Stdout,
		pagination.NewListOutput(items, params.Offset, len(items), result.Total, params.Limit))
}

// branchOutput is the snake_case projection of a BytePlus branch used for
// structured (JSON/YAML/TOML) list output, so every list command exposes tidy
// snake_case fields instead of leaking the SDK's PascalCase wire names.
type branchOutput struct {
	WorkspaceID  string `json:"workspace_id" toml:"workspace_id" yaml:"workspace_id"`
	BranchID     string `json:"branch_id" toml:"branch_id" yaml:"branch_id"`
	BranchName   string `json:"branch_name" toml:"branch_name" yaml:"branch_name"`
	BranchStatus string `json:"branch_status" toml:"branch_status" yaml:"branch_status"`
	Default      bool   `json:"default" toml:"default" yaml:"default"`
	Protected    bool   `json:"protected" toml:"protected" yaml:"protected"`
	Archived     bool   `json:"archived" toml:"archived" yaml:"archived"`
	InitSource   string `json:"init_source" toml:"init_source" yaml:"init_source"`
	CreateTime   string `json:"create_time" toml:"create_time" yaml:"create_time"`
	UpdateTime   string `json:"update_time" toml:"update_time" yaml:"update_time"`
}

func mapBytePlusBranch(branch byteplus.Branch) branchOutput {
	return branchOutput{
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

func ToMarkdown(branches []api.BranchResponse) string {
	var table strings.Builder
	table.WriteString(`|ID|NAME|DEFAULT|GIT BRANCH|WITH DATA|STATUS|CREATED AT (UTC)|UPDATED AT (UTC)|
|-|-|-|-|-|-|-|-|
`)
	for _, branch := range branches {
		gitBranch := " "
		if branch.GitBranch != nil {
			gitBranch = *branch.GitBranch
		}
		fmt.Fprintf(&table, "|`%s`|`%s`|`%t`|`%s`|`%t`|`%s`|`%s`|`%s`|\n",
			branch.ProjectRef,
			strings.ReplaceAll(branch.Name, "|", "\\|"),
			branch.IsDefault,
			strings.ReplaceAll(gitBranch, "|", "\\|"),
			branch.WithData,
			branch.Status,
			utils.FormatTime(branch.CreatedAt),
			utils.FormatTime(branch.UpdatedAt))
	}
	return table.String()
}

func toBytePlusMarkdown(branches []byteplus.Branch) string {
	var table strings.Builder
	table.WriteString(`|ID|NAME|STATUS|DEFAULT|PROTECTED|ARCHIVED|INIT SOURCE|CREATED AT|UPDATED AT|
|-|-|-|-|-|-|-|-|-|
`)
	for _, branch := range branches {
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
	}
	return table.String()
}

type BranchFilter func(api.BranchResponse) bool

func ListBranch(ctx context.Context, ref string, filter ...BranchFilter) ([]api.BranchResponse, error) {
	resp, err := utils.GetSupabase().V1ListAllBranchesWithResponse(ctx, ref)
	if err != nil {
		return nil, errors.Errorf("failed to list branch: %w", err)
	} else if resp.JSON200 == nil {
		return nil, errors.Errorf("unexpected list branch status %d: %s", resp.StatusCode(), string(resp.Body))
	}
	var result []api.BranchResponse
OUTER:
	for _, branch := range *resp.JSON200 {
		for _, keep := range filter {
			if !keep(branch) {
				continue OUTER
			}
		}
		result = append(result, branch)
	}
	return result, nil
}

func FilterByName(branchName string) BranchFilter {
	return func(br api.BranchResponse) bool {
		return br.Name == branchName
	}
}

func findSupabaseWorkspace(ctx context.Context, cfgSet byteplus.ConfigSet, workspaceID string) (byteplus.Workspace, byteplus.Config, error) {
	workspace, cfg, _, err := byteplus.FindManageableWorkspace(ctx, cfgSet, workspaceID)
	return workspace, cfg, err
}
