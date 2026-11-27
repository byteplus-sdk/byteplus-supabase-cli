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
)

type Params struct {
	// ProjectName is the ByteAIDAP Project ID used to IAM-scope DescribeOperations.
	// When empty, Run falls back to the ProjectName of the resolved workspace.
	ProjectName     string
	WorkspaceID     string
	BranchID        string
	ComputeID       string
	ActionName      string
	Status          string
	CreateTimeStart string
	CreateTimeEnd   string
	Limit           int
	Offset          int
}

type Result struct {
	Items      []byteplus.Operation `json:"items" toml:"items" yaml:"items"`
	Count      int                  `json:"count" toml:"count" yaml:"count"`
	Total      int                  `json:"total" toml:"total" yaml:"total"`
	Limit      int                  `json:"limit" toml:"limit" yaml:"limit"`
	Offset     int                  `json:"offset" toml:"offset" yaml:"offset"`
	NextOffset *int                 `json:"next_offset,omitempty" toml:"next_offset,omitempty" yaml:"next_offset,omitempty"`
}

func Run(ctx context.Context, params Params) error {
	cfg, err := byteplus.LoadConfigFromEnv()
	if err != nil {
		return err
	}
	client := byteplus.NewClient(cfg)
	projectName := strings.TrimSpace(params.ProjectName)
	if params.WorkspaceID != "" {
		workspace, err := client.DescribeWorkspaceDetail(ctx, params.WorkspaceID)
		if err != nil {
			return errors.Errorf("failed to describe project %s: %w", params.WorkspaceID, err)
		}
		if workspace.Workspace.WorkspaceID == "" {
			return errors.Errorf("project %s not found", params.WorkspaceID)
		}
		if !byteplus.IsManageableEngine(workspace.Workspace.EngineType) {
			return errors.Errorf("workspace %s is %s, expected Supabase", params.WorkspaceID, workspace.Workspace.EngineType)
		}
		// DescribeOperations is IAM-scoped by the owning project. When the caller
		// did not pin one (--project-id), use the project the
		// resolved workspace belongs to.
		if projectName == "" {
			projectName = strings.TrimSpace(workspace.Workspace.ProjectName)
		}
	}
	response, err := client.DescribeOperations(ctx, byteplus.DescribeOperationsParams{
		ProjectName:     projectName,
		WorkspaceID:     params.WorkspaceID,
		BranchID:        params.BranchID,
		ComputeID:       params.ComputeID,
		ActionName:      params.ActionName,
		Status:          params.Status,
		CreateTimeStart: params.CreateTimeStart,
		CreateTimeEnd:   params.CreateTimeEnd,
		Limit:           params.Limit,
		Offset:          params.Offset,
	})
	if err != nil {
		return err
	}
	page := pagination.NewListOutput(response.Operations, params.Offset, len(response.Operations), response.Total, params.Limit)
	result := Result{
		Items:      response.Operations,
		Count:      page.Count,
		Total:      page.Total,
		Limit:      page.Limit,
		Offset:     page.Offset,
		NextOffset: page.NextOffset,
	}
	switch utils.OutputFormat.Value {
	case utils.OutputPretty:
		if err := utils.RenderTable(toMarkdown(result.Items)); err != nil {
			return err
		}
		pagination.FprintFooter(os.Stderr, "operations", "", params.Offset, len(result.Items), result.Total, params.Limit)
		return nil
	case utils.OutputEnv:
		return errors.New(utils.ErrEnvNotSupported)
	}
	return utils.EncodeOutput(utils.OutputFormat.Value, os.Stdout, result)
}

func toMarkdown(operations []byteplus.Operation) string {
	var table strings.Builder
	table.WriteString(`|OPERATION ID|ACTION|STATUS|WORKSPACE ID|BRANCH ID|COMPUTE ID|CREATED AT|FINISHED AT|DURATION|
|-|-|-|-|-|-|-|-|-|
`)
	for _, operation := range operations {
		fmt.Fprintf(&table, "|`%s`|`%s`|`%s`|`%s`|`%s`|`%s`|`%s`|`%s`|`%s`|\n",
			utils.FormatTableValue(operation.OperationID),
			utils.FormatTableValue(operation.ActionName),
			utils.FormatTableValue(operation.ActionStatus),
			utils.FormatTableValue(operation.WorkspaceID),
			utils.FormatTableValue(operation.BranchID),
			utils.FormatTableValue(operation.ComputeID),
			utils.FormatTableValue(operation.CreateTime),
			utils.FormatTableValue(operation.FinishTime),
			utils.FormatTableValue(operation.DurationTime),
		)
	}
	return table.String()
}
