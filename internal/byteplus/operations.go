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

package byteplus

import (
	"context"
	"strings"

	"github.com/go-errors/errors"
)

type DescribeOperationsParams struct {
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

type DescribeOperationsResult struct {
	Total      int         `json:"Total"`
	Operations []Operation `json:"Operations"`
}

type Operation struct {
	OperationID  string `json:"OperationId"`
	WorkspaceID  string `json:"WorkspaceId"`
	BranchID     string `json:"BranchId"`
	ComputeID    string `json:"ComputeId"`
	ActionName   string `json:"ActionName"`
	ActionStatus string `json:"ActionStatus"`
	CreateTime   string `json:"CreateTime"`
	FinishTime   string `json:"FinishTime,omitempty"`
	DurationTime string `json:"DurationTime,omitempty"`
}

func (c *Client) DescribeOperations(ctx context.Context, params DescribeOperationsParams) (DescribeOperationsResult, error) {
	limit := params.Limit
	if limit == 0 {
		limit = 10
	}
	projectName := strings.TrimSpace(params.ProjectName)
	if projectName == "" && params.WorkspaceID != "" {
		if detail, err := c.DescribeWorkspaceDetail(ctx, params.WorkspaceID); err == nil {
			projectName = strings.TrimSpace(detail.Workspace.ProjectName)
		}
	}
	body := map[string]interface{}{
		"Limit":  limit,
		"Offset": params.Offset,
	}
	if projectName != "" {
		body["ProjectName"] = projectName
	}
	if params.CreateTimeStart != "" {
		body["CreateTimeStart"] = params.CreateTimeStart
	}
	if params.CreateTimeEnd != "" {
		body["CreateTimeEnd"] = params.CreateTimeEnd
	}
	var filters []map[string]string
	for _, filter := range []struct {
		name  string
		value string
	}{
		{"WorkspaceId", params.WorkspaceID},
		{"BranchId", params.BranchID},
		{"ComputeId", params.ComputeID},
		{"ActionName", params.ActionName},
		{"Status", params.Status},
	} {
		if filter.value != "" {
			filters = append(filters, map[string]string{"Name": filter.name, "Value": filter.value})
		}
	}
	if len(filters) > 0 {
		body["Filters"] = filters
	}
	resp, err := c.doRawAction(ctx, "DescribeOperations", body)
	if err != nil {
		return DescribeOperationsResult{}, errors.Errorf("failed to describe operations: %w", err)
	}
	var result DescribeOperationsResult
	if err := remarshal(resp, &result); err != nil {
		return DescribeOperationsResult{}, err
	}
	return result, nil
}
