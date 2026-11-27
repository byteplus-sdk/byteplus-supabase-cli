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

package describe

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

type ListParams struct {
	WorkspaceID string
	BranchID    string
	ServiceType string
	Limit       int
	Offset      int
}

type GetParams struct {
	WorkspaceID string
	BranchID    string
	ComputeID   string
}

func RunList(ctx context.Context, params ListParams) error {
	_, result, err := listSupabaseComputes(ctx, params)
	if err != nil {
		return err
	}
	total := len(result.Computes)
	result.Computes = pagination.Slice(result.Computes, params.Offset, params.Limit)
	count := len(result.Computes)
	switch utils.OutputFormat.Value {
	case utils.OutputPretty:
		if err := utils.RenderTable(toMarkdown(result.Computes)); err != nil {
			return err
		}
		pagination.FprintFooter(os.Stderr, "computes", "", params.Offset, count, total, params.Limit)
		return nil
	case utils.OutputEnv:
		return errors.New(utils.ErrEnvNotSupported)
	}
	return utils.EncodeOutput(utils.OutputFormat.Value, os.Stdout,
		pagination.NewListOutput(result.Computes, params.Offset, count, total, params.Limit))
}

func RunGet(ctx context.Context, params GetParams) error {
	compute, err := GetCompute(ctx, params)
	if err != nil {
		return err
	}
	switch utils.OutputFormat.Value {
	case utils.OutputPretty:
		return utils.RenderTable(toMarkdown([]byteplus.Compute{compute}))
	case utils.OutputToml:
		return utils.EncodeOutput(utils.OutputFormat.Value, os.Stdout, struct {
			Compute byteplus.Compute `toml:"compute"`
		}{
			Compute: compute,
		})
	case utils.OutputEnv:
		return errors.New(utils.ErrEnvNotSupported)
	}
	return utils.EncodeOutput(utils.OutputFormat.Value, os.Stdout, compute)
}

func GetCompute(ctx context.Context, params GetParams) (byteplus.Compute, error) {
	workspace, client, err := resolveWorkspace(ctx, params.WorkspaceID)
	if err != nil {
		return byteplus.Compute{}, err
	}
	branchID, err := client.ResolveDefaultBranchID(ctx, workspace.WorkspaceID, strings.TrimSpace(params.BranchID))
	if err != nil {
		return byteplus.Compute{}, err
	}
	return client.DescribeBranchCompute(ctx, workspace.WorkspaceID, branchID, strings.TrimSpace(params.ComputeID))
}

func PromptComputeID(ctx context.Context, params ListParams) (string, error) {
	branchID, result, err := listSupabaseComputes(ctx, params)
	if err != nil {
		return "", err
	}
	if len(result.Computes) == 0 {
		if branchID != "" {
			if params.ServiceType != "" {
				return "", errors.Errorf("no computes found for branch %s with service type %s", branchID, params.ServiceType)
			}
			return "", errors.Errorf("no computes found for branch %s", branchID)
		}
		return "", errors.New("no computes found")
	}
	items := make([]utils.PromptItem, len(result.Computes))
	for i, compute := range result.Computes {
		items[i] = utils.PromptItem{
			Summary: compute.ComputeID,
			Details: "name: " + compute.ComputeName + ", branch: " + compute.BranchID + ", role: " + compute.ComputeRole + ", service: " + compute.ServiceType + ", status: " + compute.ComputeStatus,
		}
	}
	choice, err := utils.PromptChoice(ctx, "Which compute do you want to select?", items)
	if err != nil {
		return "", err
	}
	return choice.Summary, nil
}

func listSupabaseComputes(ctx context.Context, params ListParams) (string, byteplus.DescribeComputesResult, error) {
	workspace, client, err := resolveWorkspace(ctx, params.WorkspaceID)
	if err != nil {
		return "", byteplus.DescribeComputesResult{}, err
	}
	branchID, err := client.ResolveDefaultBranchID(ctx, workspace.WorkspaceID, params.BranchID)
	if err != nil {
		return "", byteplus.DescribeComputesResult{}, err
	}
	result, err := client.DescribeBranchComputes(ctx, workspace.WorkspaceID, branchID, params.ServiceType)
	if err != nil {
		return branchID, result, err
	}
	return branchID, result, nil
}

func resolveWorkspace(ctx context.Context, workspaceID string) (byteplus.Workspace, *byteplus.Client, error) {
	cfgSet, err := byteplus.LoadConfigSetFromEnv()
	if err != nil {
		return byteplus.Workspace{}, nil, err
	}
	workspace, _, client, err := byteplus.FindManageableWorkspace(ctx, cfgSet, workspaceID)
	return workspace, client, err
}

func toMarkdown(computes []byteplus.Compute) string {
	var table strings.Builder
	table.WriteString(`|COMPUTE ID|NAME|BRANCH ID|STATUS|ROLE|SERVICE TYPE|MIN CU|MAX CU|ANALYTICS|DISABLED|CREATED AT|
|-|-|-|-|-|-|-|-|-|-|-|
`)
	for _, compute := range computes {
		fmt.Fprintf(&table, "|`%s`|`%s`|`%s`|`%s`|`%s`|`%s`|`%g`|`%g`|`%s`|`%t`|`%s`|\n",
			utils.FormatTableValue(compute.ComputeID),
			utils.FormatTableValue(compute.ComputeName),
			utils.FormatTableValue(compute.BranchID),
			utils.FormatTableValue(compute.ComputeStatus),
			utils.FormatTableValue(compute.ComputeRole),
			utils.FormatTableValue(compute.ServiceType),
			compute.AutoScalingLimitMinCU,
			compute.AutoScalingLimitMaxCU,
			utils.FormatTableValue(compute.EnableAnalytics),
			compute.Disabled,
			utils.FormatTableValue(compute.CreateTime))
	}
	return table.String()
}
