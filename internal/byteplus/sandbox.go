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

// Sandbox control-plane Actions. These mirror the BytePlus AIDAP BaasSandbox
// surface; the BytePlus gateway exposes the same action names on version
// 2025-10-01. Runtime/data-plane work (create, exec, files, code) does not go
// through AIDAP — it uses the branch data-plane proxy in internal/sandbox.

type DescribeSandboxesParams struct {
	WorkspaceID string
	BranchID    string
	SandboxID   string
	Limit       int
	Offset      int
}

type DescribeSandboxTemplatesParams struct {
	WorkspaceID string
	BranchID    string
	Limit       int
	Offset      int
}

type DescribeSandboxUserSummariesParams struct {
	WorkspaceID string
	BranchID    string
	UserID      string
	UserName    string
	Email       string
	Limit       int
	Offset      int
}

func (c *Client) DescribeSandboxes(ctx context.Context, params DescribeSandboxesParams) (map[string]interface{}, error) {
	body := map[string]interface{}{}
	if params.WorkspaceID != "" {
		body["WorkspaceId"] = params.WorkspaceID
	}
	if params.BranchID != "" {
		body["BranchId"] = params.BranchID
	}
	if params.SandboxID != "" {
		body["SandboxId"] = params.SandboxID
	}
	if params.Limit > 0 {
		body["Limit"] = params.Limit
	}
	if params.Offset > 0 {
		body["Offset"] = params.Offset
	}
	return c.sandboxAction(ctx, "DescribeBaasSandboxes", body)
}

func (c *Client) DescribeSandboxTemplates(ctx context.Context, params DescribeSandboxTemplatesParams) (map[string]interface{}, error) {
	body := map[string]interface{}{}
	if params.WorkspaceID != "" {
		body["WorkspaceId"] = params.WorkspaceID
	}
	if params.BranchID != "" {
		body["BranchId"] = params.BranchID
	}
	if params.Limit > 0 {
		body["Limit"] = params.Limit
	}
	if params.Offset > 0 {
		body["Offset"] = params.Offset
	}
	return c.sandboxAction(ctx, "DescribeBaasSandboxTemplates", body)
}

func (c *Client) DescribeSandboxGlobalQuota(ctx context.Context, workspaceID, branchID string) (map[string]interface{}, error) {
	body := map[string]interface{}{}
	if workspaceID != "" {
		body["WorkspaceId"] = workspaceID
	}
	if branchID != "" {
		body["BranchId"] = branchID
	}
	return c.sandboxAction(ctx, "DescribeBaasSandboxGlobalQuota", body)
}

func (c *Client) ModifySandboxGlobalQuota(ctx context.Context, workspaceID, branchID string, dailySandboxLimit int64) error {
	body := map[string]interface{}{
		"UserDefaultQuota": map[string]interface{}{
			"DailySandboxLimit": dailySandboxLimit,
		},
	}
	if workspaceID != "" {
		body["WorkspaceId"] = workspaceID
	}
	if branchID != "" {
		body["BranchId"] = branchID
	}
	_, err := c.sandboxAction(ctx, "ModifyBaasSandboxGlobalQuota", body)
	return err
}

func (c *Client) DescribeSandboxUserSummaries(ctx context.Context, params DescribeSandboxUserSummariesParams) (map[string]interface{}, error) {
	body := map[string]interface{}{}
	if params.WorkspaceID != "" {
		body["WorkspaceId"] = params.WorkspaceID
	}
	if params.BranchID != "" {
		body["BranchId"] = params.BranchID
	}
	if params.UserID != "" {
		body["UserId"] = params.UserID
	}
	if params.UserName != "" {
		body["UserName"] = params.UserName
	}
	if params.Email != "" {
		body["Email"] = params.Email
	}
	if params.Limit > 0 {
		body["Limit"] = params.Limit
	}
	if params.Offset > 0 {
		body["Offset"] = params.Offset
	}
	return c.sandboxAction(ctx, "DescribeBaasSandboxUserSummaries", body)
}

// OperateSandbox drives the control-plane lifecycle transitions that have no
// data-plane equivalent (for example pause/resume/delete). The operation string
// is validated by the gateway, so callers pass the raw value through.
func (c *Client) OperateSandbox(ctx context.Context, workspaceID, branchID, sandboxID, operation string) (map[string]interface{}, error) {
	body := map[string]interface{}{
		"WorkspaceId": workspaceID,
		"BranchId":    branchID,
		"SandboxId":   sandboxID,
		"Operation":   operation,
	}
	return c.sandboxAction(ctx, "OperateBaasSandbox", body)
}

func (c *Client) DownloadSandboxLogs(ctx context.Context, workspaceID, branchID, sandboxID string) (map[string]interface{}, error) {
	body := map[string]interface{}{
		"WorkspaceId": workspaceID,
		"BranchId":    branchID,
		"SandboxId":   sandboxID,
	}
	return c.sandboxAction(ctx, "DownloadBaasSandboxLogs", body)
}

// sandboxAction unwraps the Result envelope so callers get the payload directly
// and a nil map (rather than a nil error) is never returned on success.
func (c *Client) sandboxAction(ctx context.Context, action string, body map[string]interface{}) (map[string]interface{}, error) {
	if strings.TrimSpace(action) == "" {
		return nil, errors.New("sandbox action name is required")
	}
	resp, err := c.legacyAction(ctx, action, body)
	if err != nil {
		return nil, err
	}
	if result, ok := resp["Result"].(map[string]interface{}); ok {
		return result, nil
	}
	return resp, nil
}
