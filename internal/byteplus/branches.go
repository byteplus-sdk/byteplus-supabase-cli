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

// Copyright (c) 2026 ByteDance Ltd. and/or its affiliates
// SPDX-License-Identifier: MIT

package byteplus

import (
	"context"
	"encoding/json"

	"github.com/byteplus-sdk/byteplus-go-sdk-v2/service/aidap"
	"github.com/go-errors/errors"
)

type DescribeBranchesParams struct {
	WorkspaceID string
	Search      string
	Limit       int
	Offset      int
}

type DescribeChildBranchesParams struct {
	WorkspaceID string
	ParentID    string
	Limit       int
	Offset      int
}

type DescribeBranchesResult struct {
	Total         int
	WorkspaceName string
	Branches      []Branch
}

type DescribeBranchDetailResult struct {
	WorkspaceName string       `json:"WorkspaceName"`
	Branch        BranchDetail `json:"Branch"`
}

type CreateBranchParams struct {
	WorkspaceID string
	Name        string
	ParentID    string
	ParentTime  string
}

type CreateBranchResult struct {
	WorkspaceID string       `json:"WorkspaceId"`
	BranchID    string       `json:"BranchId"`
	Branch      BranchDetail `json:"Branch"`
}

// NormalizedBranch returns the result's branch detail with its branch/workspace
// ids backfilled from the top-level fields when the API leaves the nested Branch
// sparse. Shared by the CLI create command and the MCP create_branch tool.
func (r CreateBranchResult) NormalizedBranch() BranchDetail {
	branch := r.Branch
	if branch.BranchID == "" {
		branch.BranchID = r.BranchID
	}
	if branch.WorkspaceID == "" {
		branch.WorkspaceID = r.WorkspaceID
	}
	return branch
}

type UpdateBranchParams struct {
	WorkspaceID string
	BranchID    string
	Name        *string
}

type UpdateBranchResult struct {
	Branch BranchDetail `json:"Branch"`
}

type DeleteBranchResult struct {
	WorkspaceID string `json:"WorkspaceId"`
	BranchID    string `json:"BranchId"`
}

type RestartBranchParams struct {
	WorkspaceID string
	BranchID    string
}

type RestartBranchResult struct {
	WorkspaceID string `json:"WorkspaceId"`
	BranchID    string `json:"BranchId"`
}

type SetAsDefaultBranchResult struct {
	Branch BranchDetail `json:"Branch"`
}

type RestoreWindow struct {
	WorkspaceID        string `json:"WorkspaceId,omitempty"`
	BranchID           string `json:"BranchId"`
	WindowSizeSeconds  int64  `json:"WindowSizeSeconds"`
	BranchCreationTime string `json:"BranchCreateTime"`
	StartTime          string `json:"StartTime"`
	EndTime            string `json:"EndTime"`
}

type DescribeRestorableBranchesParams struct {
	WorkspaceID string
	Time        string
	Search      string
	Limit       int
	Offset      int
}

type DescribeRestorableBranchesResult struct {
	Total          int             `json:"Total"`
	WorkspaceName  string          `json:"WorkspaceName"`
	Branches       []Branch        `json:"Branches"`
	RestoreWindows []RestoreWindow `json:"RestoreWindows"`
}

type BranchRestoreParams struct {
	WorkspaceID    string
	BranchID       string
	Time           string
	SourceBranchID string
}

type BranchRestoreResult struct {
	WorkspaceID    string `json:"WorkspaceId"`
	BranchID       string `json:"BranchId"`
	SourceBranchID string `json:"SourceBranchId,omitempty"`
	Time           string `json:"Time,omitempty"`
	BackupBranchID string `json:"BackupBranchId,omitempty"`
}

type ResetWorkspaceAccountPasswordParams struct {
	WorkspaceID     string
	BranchID        string
	AccountName     string
	AccountPassword string
}

type APIKey struct {
	Name       string `json:"Name"`
	Key        string `json:"Key"`
	Type       string `json:"Type"`
	CreateTime string `json:"CreateTime"`
}

type Branch struct {
	WorkspaceID  string `json:"WorkspaceId"`
	BranchID     string `json:"BranchId"`
	BranchName   string `json:"BranchName"`
	BranchStatus string `json:"BranchStatus"`
	Default      bool   `json:"Default"`
	Protected    bool   `json:"Protected"`
	Archived     bool   `json:"Archived"`
	InitSource   string `json:"InitSource"`
	CreateTime   string `json:"CreateTime"`
	UpdateTime   string `json:"UpdateTime"`
}

type BranchDetail struct {
	WorkspaceID       string       `json:"WorkspaceId"`
	BranchID          string       `json:"BranchId"`
	BranchName        string       `json:"BranchName"`
	BranchStatus      string       `json:"BranchStatus"`
	Default           bool         `json:"Default"`
	Protected         bool         `json:"Protected"`
	Archived          bool         `json:"Archived"`
	InitSource        string       `json:"InitSource"`
	CreationSource    string       `json:"CreationSource"`
	CreateTime        string       `json:"CreateTime"`
	UpdateTime        string       `json:"UpdateTime"`
	LastResetTime     string       `json:"LastResetTime"`
	StartParentLSN    string       `json:"StartParentLSN"`
	StartParentTime   string       `json:"StartParentTime"`
	StatusChangedTime string       `json:"StatusChangedTime"`
	ParentBranch      ParentBranch `json:"ParentBranch"`
	BranchUsage       BranchUsage  `json:"BranchUsage"`
}

type ParentBranch struct {
	WorkspaceID  string `json:"WorkspaceId"`
	BranchID     string `json:"BranchId"`
	BranchName   string `json:"BranchName"`
	BranchStatus string `json:"BranchStatus"`
}

type BranchUsage struct {
	WorkspaceID          string `json:"WorkspaceId"`
	BranchID             string `json:"BranchId"`
	ComputeTimeSeconds   int64  `json:"ComputeTimeSeconds"`
	DataSizeTotalBytes   int64  `json:"DataSizeTotalBytes"`
	DataSizeUsedBytes    int64  `json:"DataSizeUsedBytes"`
	FunctionCallNum      int64  `json:"FunctionCallNum"`
	LastRunningTime      string `json:"LastRunningTime"`
	ServiceTimeSeconds   int64  `json:"ServiceTimeSeconds"`
	StatTime             string `json:"StatTime"`
	StorageSizeUsedBytes int64  `json:"StorageSizeUsedBytes"`
}

func (c *Client) DescribeBranches(ctx context.Context, params DescribeBranchesParams) (DescribeBranchesResult, error) {
	limit := params.Limit
	if limit == 0 {
		limit = maxWorkspaceLimit
	}
	req := (&aidap.DescribeBranchesInput{}).SetWorkspaceId(params.WorkspaceID).SetSortOrder(sortOrderDesc).SetLimit(int32(limit)).SetOffset(int32(params.Offset))
	if params.Search != "" {
		req.SetSearch(params.Search)
	}
	resp, err := c.aidap.DescribeBranchesWithContext(ctx, req)
	if err != nil {
		return DescribeBranchesResult{}, errors.Errorf("failed to describe branches: %w", err)
	}
	data, err := json.Marshal(resp)
	if err != nil {
		return DescribeBranchesResult{}, err
	}
	var result DescribeBranchesResult
	if err := json.Unmarshal(data, &result); err != nil {
		return DescribeBranchesResult{}, errors.Errorf("failed to decode branches: %w", err)
	}
	return result, nil
}

func (c *Client) DescribeChildBranches(ctx context.Context, params DescribeChildBranchesParams) (DescribeBranchesResult, error) {
	limit := params.Limit
	if limit == 0 {
		limit = maxWorkspaceLimit
	}
	req := (&aidap.DescribeChildBranchesInput{}).SetWorkspaceId(params.WorkspaceID).SetParentBranchId(params.ParentID).SetSortOrder(sortOrderDesc).SetLimit(int32(limit)).SetOffset(int32(params.Offset))
	resp, err := c.aidap.DescribeChildBranchesWithContext(ctx, req)
	if err != nil {
		return DescribeBranchesResult{}, errors.Errorf("failed to describe child branches: %w", err)
	}
	data, err := json.Marshal(resp)
	if err != nil {
		return DescribeBranchesResult{}, err
	}
	var result DescribeBranchesResult
	if err := json.Unmarshal(data, &result); err != nil {
		return DescribeBranchesResult{}, errors.Errorf("failed to decode child branches: %w", err)
	}
	return result, nil
}

func (c *Client) DescribeBranchDetail(ctx context.Context, workspaceID, branchID string) (DescribeBranchDetailResult, error) {
	if c.aidap == nil {
		return DescribeBranchDetailResult{}, errors.New("official BytePlus AIDAP client is unavailable")
	}
	resp, err := c.aidap.DescribeBranchDetailWithContext(ctx, (&aidap.DescribeBranchDetailInput{}).
		SetWorkspaceId(workspaceID).
		SetBranchId(branchID))
	if err != nil {
		return DescribeBranchDetailResult{}, errors.Errorf("failed to describe branch detail: %w", err)
	}
	data, err := json.Marshal(resp)
	if err != nil {
		return DescribeBranchDetailResult{}, err
	}
	var result DescribeBranchDetailResult
	if err := json.Unmarshal(data, &result); err != nil {
		return DescribeBranchDetailResult{}, errors.Errorf("failed to decode branch detail: %w", err)
	}
	return result, nil
}

func (c *Client) CreateBranch(ctx context.Context, params CreateBranchParams) (CreateBranchResult, error) {
	settings := (&aidap.BranchSettingsForCreateBranchInput{}).
		SetName(params.Name).
		SetInitSource(initSourceParentData)
	if params.ParentID != "" {
		settings.SetParentId(params.ParentID)
	}
	if params.ParentTime != "" {
		settings.SetParentTime(params.ParentTime)
	}
	resp, err := c.aidap.CreateBranchWithContext(ctx, (&aidap.CreateBranchInput{}).
		SetWorkspaceId(params.WorkspaceID).
		SetBranchSettings(settings))
	if err != nil {
		return CreateBranchResult{}, errors.Errorf("failed to create branch: %w", err)
	}
	data, err := json.Marshal(resp)
	if err != nil {
		return CreateBranchResult{}, err
	}
	var result CreateBranchResult
	if err := json.Unmarshal(data, &result); err != nil {
		return CreateBranchResult{}, err
	}
	return result, nil
}

func (c *Client) UpdateBranch(ctx context.Context, params UpdateBranchParams) (UpdateBranchResult, error) {
	if c.aidap == nil {
		return UpdateBranchResult{}, errors.New("official BytePlus AIDAP client is unavailable")
	}
	input := (&aidap.UpdateBranchInput{}).
		SetWorkspaceId(params.WorkspaceID).
		SetBranchId(params.BranchID)
	if params.Name != nil {
		input.SetName(*params.Name)
	}
	resp, err := c.aidap.UpdateBranchWithContext(ctx, input)
	if err != nil {
		return UpdateBranchResult{}, errors.Errorf("failed to update branch: %w", err)
	}
	data, err := json.Marshal(resp)
	if err != nil {
		return UpdateBranchResult{}, err
	}
	var result UpdateBranchResult
	if err := json.Unmarshal(data, &result); err != nil {
		return UpdateBranchResult{}, errors.Errorf("failed to decode updated branch: %w", err)
	}
	if result.Branch.BranchID == "" {
		return UpdateBranchResult{}, errors.New("updated branch response did not include branch details")
	}
	if result.Branch.WorkspaceID == "" {
		result.Branch.WorkspaceID = params.WorkspaceID
	}
	return result, nil
}

func (c *Client) DeleteBranch(ctx context.Context, workspaceID, branchID string) (DeleteBranchResult, error) {
	resp, err := c.aidap.DeleteBranchWithContext(ctx, (&aidap.DeleteBranchInput{}).
		SetWorkspaceId(workspaceID).
		SetBranchId(branchID))
	if err != nil {
		return DeleteBranchResult{}, errors.Errorf("failed to delete branch: %w", err)
	}
	var result DeleteBranchResult
	if err := remarshal(resp, &result); err != nil {
		return DeleteBranchResult{}, err
	}
	return result, nil
}

func (c *Client) RestartBranch(ctx context.Context, params RestartBranchParams) (RestartBranchResult, error) {
	_, err := c.aidap.RestartBranchWithContext(ctx, (&aidap.RestartBranchInput{}).
		SetWorkspaceId(params.WorkspaceID).
		SetBranchId(params.BranchID))
	if err != nil {
		return RestartBranchResult{}, errors.Errorf("failed to restart branch: %w", err)
	}
	return RestartBranchResult{
		WorkspaceID: params.WorkspaceID,
		BranchID:    params.BranchID,
	}, nil
}

func (c *Client) SetAsDefaultBranch(ctx context.Context, workspaceID, branchID string) (SetAsDefaultBranchResult, error) {
	resp, err := c.aidap.SetAsDefaultBranchWithContext(ctx, (&aidap.SetAsDefaultBranchInput{}).
		SetWorkspaceId(workspaceID).
		SetBranchId(branchID))
	if err != nil {
		return SetAsDefaultBranchResult{}, errors.Errorf("failed to set default branch: %w", err)
	}
	var result SetAsDefaultBranchResult
	if err := remarshal(resp, &result); err != nil {
		return SetAsDefaultBranchResult{}, err
	}
	return result, nil
}

func (c *Client) GetRestoreWindow(ctx context.Context, workspaceID, branchID string) (RestoreWindow, error) {
	resp, err := c.aidap.GetRestoreWindowWithContext(ctx, (&aidap.GetRestoreWindowInput{}).
		SetWorkspaceId(workspaceID).
		SetBranchId(branchID))
	if err != nil {
		return RestoreWindow{}, errors.Errorf("failed to get restore window: %w", err)
	}
	var result RestoreWindow
	if err := remarshal(resp, &result); err != nil {
		return RestoreWindow{}, err
	}
	return result, nil
}

func (c *Client) DescribeRestorableBranches(ctx context.Context, params DescribeRestorableBranchesParams) (DescribeRestorableBranchesResult, error) {
	limit := params.Limit
	if limit == 0 {
		limit = maxWorkspaceLimit
	}
	input := (&aidap.DescribeRestorableBranchesInput{}).
		SetWorkspaceId(params.WorkspaceID).
		SetTime(params.Time).
		SetLimit(int32(limit)).
		SetOffset(int32(params.Offset))
	if params.Search != "" {
		input.SetSearch(params.Search)
	}
	resp, err := c.aidap.DescribeRestorableBranchesWithContext(ctx, input)
	if err != nil {
		return DescribeRestorableBranchesResult{}, errors.Errorf("failed to describe restorable branches: %w", err)
	}
	// The gateway returns the window list under the singular "RestoreWindow" key.
	var out struct {
		Total         int             `json:"Total"`
		WorkspaceName string          `json:"WorkspaceName"`
		Branches      []Branch        `json:"Branches"`
		RestoreWindow []RestoreWindow `json:"RestoreWindow"`
	}
	if err := remarshal(resp, &out); err != nil {
		return DescribeRestorableBranchesResult{}, err
	}
	return DescribeRestorableBranchesResult{
		Total:          out.Total,
		WorkspaceName:  out.WorkspaceName,
		Branches:       out.Branches,
		RestoreWindows: out.RestoreWindow,
	}, nil
}

func (c *Client) BranchRestore(ctx context.Context, params BranchRestoreParams) (BranchRestoreResult, error) {
	settings := (&aidap.RestoreSettingsForBranchRestoreInput{})
	if params.Time != "" {
		settings.SetTime(params.Time)
	}
	if params.SourceBranchID != "" {
		settings.SetSourceBranchId(params.SourceBranchID)
	}
	resp, err := c.aidap.BranchRestoreWithContext(ctx, (&aidap.BranchRestoreInput{}).
		SetWorkspaceId(params.WorkspaceID).
		SetBranchId(params.BranchID).
		SetRestoreSettings(settings))
	if err != nil {
		return BranchRestoreResult{}, errors.Errorf("failed to restore branch: %w", err)
	}
	var out struct {
		BackupBranchID string `json:"BackupBranchId"`
	}
	if err := remarshal(resp, &out); err != nil {
		return BranchRestoreResult{}, err
	}
	return BranchRestoreResult{
		WorkspaceID:    params.WorkspaceID,
		BranchID:       params.BranchID,
		SourceBranchID: params.SourceBranchID,
		Time:           params.Time,
		BackupBranchID: out.BackupBranchID,
	}, nil
}

func (c *Client) ResetWorkspaceAccountPassword(ctx context.Context, params ResetWorkspaceAccountPasswordParams) error {
	_, err := c.aidap.ResetWorkspaceAccountPasswordWithContext(ctx, (&aidap.ResetWorkspaceAccountPasswordInput{}).
		SetWorkspaceId(params.WorkspaceID).
		SetBranchId(params.BranchID).
		SetAccountName(params.AccountName).
		SetAccountPassword(params.AccountPassword))
	return err
}

func (c *Client) DescribeAllBranches(ctx context.Context, params DescribeBranchesParams) (DescribeBranchesResult, error) {
	limit := params.Limit
	if limit == 0 || limit > maxWorkspaceLimit {
		limit = maxWorkspaceLimit
	}
	params.Limit = limit

	var result DescribeBranchesResult
	for {
		page, err := c.DescribeBranches(ctx, params)
		if err != nil {
			return DescribeBranchesResult{}, err
		}
		result.Total = page.Total
		if result.WorkspaceName == "" {
			result.WorkspaceName = page.WorkspaceName
		}
		result.Branches = append(result.Branches, page.Branches...)
		if len(result.Branches) >= page.Total || len(page.Branches) == 0 {
			return result, nil
		}
		params.Offset += limit
	}
}

func (c *Client) DescribeAllChildBranches(ctx context.Context, params DescribeChildBranchesParams) (DescribeBranchesResult, error) {
	limit := params.Limit
	if limit == 0 || limit > maxWorkspaceLimit {
		limit = maxWorkspaceLimit
	}
	params.Limit = limit

	var result DescribeBranchesResult
	for {
		page, err := c.DescribeChildBranches(ctx, params)
		if err != nil {
			return DescribeBranchesResult{}, err
		}
		result.Total = page.Total
		if result.WorkspaceName == "" {
			result.WorkspaceName = page.WorkspaceName
		}
		result.Branches = append(result.Branches, page.Branches...)
		if len(result.Branches) >= page.Total || len(page.Branches) == 0 {
			return result, nil
		}
		params.Offset += limit
	}
}
