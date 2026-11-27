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

	"github.com/byteplus-sdk/byteplus-go-sdk-v2/service/aidap"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/pagination"
	"github.com/go-errors/errors"
)

type DescribeDBAccountConnectionParams struct {
	WorkspaceID  string
	BranchID     string
	ComputeID    string
	AccountName  string
	DatabaseName string
}

type DBAccountConnection struct {
	WorkspaceID            string
	BranchID               string
	ComputeID              string
	AccountName            string
	AccountPassword        string
	AllowHost              string
	DatabaseName           string
	ConnectionURL          string
	ConnectionExampleCount int
}

type Database struct {
	WorkspaceID   string
	BranchID      string
	DatabaseName  string
	DatabaseOwner string
	DatabaseDesc  string
	CreateTime    string
	UpdateTime    string
}

type DescribeDatabasesParams struct {
	WorkspaceID string
	BranchID    string
	Search      string
	Limit       int
	Offset      int
}

type DescribeDatabasesResult struct {
	Databases []Database
	Total     int
}

type DBAccount struct {
	WorkspaceID string
	BranchID    string
	AccountName string
	AccountDesc string
	CreateTime  string
	UpdateTime  string
}

type DescribeDBAccountsParams struct {
	WorkspaceID string
	BranchID    string
	Search      string
	Limit       int
	Offset      int
}

type DescribeDBAccountsResult struct {
	Accounts []DBAccount
	Total    int
}

func (c *Client) DescribeDBAccountConnection(ctx context.Context, params DescribeDBAccountConnectionParams) (DBAccountConnection, error) {
	input := (&aidap.DescribeDBAccountConnectionInput{}).
		SetWorkspaceId(params.WorkspaceID).
		SetBranchId(params.BranchID).
		SetComputeId(params.ComputeID).
		SetAccountName(params.AccountName).
		SetDatabaseName(params.DatabaseName)
	resp, err := c.aidap.DescribeDBAccountConnectionWithContext(ctx, input)
	if err != nil {
		return DBAccountConnection{}, errors.Errorf("failed to describe dbaccount connection: %w", err)
	}
	var out struct {
		WorkspaceID        string        `json:"WorkspaceId"`
		BranchID           string        `json:"BranchId"`
		ComputeID          string        `json:"ComputeId"`
		AccountName        string        `json:"AccountName"`
		AccountPassword    string        `json:"AccountPassword"`
		AllowHost          string        `json:"AllowHost"`
		DatabaseName       string        `json:"DatabaseName"`
		ConnectionURL      string        `json:"ConnectionUrl"`
		ConnectionExamples []interface{} `json:"ConnectionExamples"`
	}
	if err := remarshal(resp, &out); err != nil {
		return DBAccountConnection{}, err
	}
	return DBAccountConnection{
		WorkspaceID: out.WorkspaceID, BranchID: out.BranchID, ComputeID: out.ComputeID,
		AccountName: out.AccountName, AccountPassword: out.AccountPassword,
		AllowHost: out.AllowHost, DatabaseName: out.DatabaseName,
		ConnectionURL: out.ConnectionURL, ConnectionExampleCount: len(out.ConnectionExamples),
	}, nil
}

func (c *Client) DescribeDatabases(ctx context.Context, params DescribeDatabasesParams) (DescribeDatabasesResult, error) {
	limit := params.Limit
	if limit <= 0 {
		limit = pagination.DefaultLimit
	}
	input := (&aidap.DescribeDatabasesInput{}).
		SetWorkspaceId(params.WorkspaceID).
		SetBranchId(params.BranchID).
		SetLimit(int32(limit)).
		SetOffset(int32(params.Offset))
	if params.Search != "" {
		input.SetSearch(params.Search)
	}
	resp, err := c.aidap.DescribeDatabasesWithContext(ctx, input)
	if err != nil {
		return DescribeDatabasesResult{}, errors.Errorf("failed to describe databases: %w", err)
	}
	var out struct {
		Total     int        `json:"Total"`
		Databases []Database `json:"Databases"`
	}
	if err := remarshal(resp, &out); err != nil {
		return DescribeDatabasesResult{}, err
	}
	return DescribeDatabasesResult{Total: out.Total, Databases: out.Databases}, nil
}

func (c *Client) DescribeDBAccounts(ctx context.Context, params DescribeDBAccountsParams) (DescribeDBAccountsResult, error) {
	limit := params.Limit
	if limit <= 0 {
		limit = pagination.DefaultLimit
	}
	input := (&aidap.DescribeDBAccountsInput{}).
		SetWorkspaceId(params.WorkspaceID).
		SetBranchId(params.BranchID).
		SetLimit(int32(limit)).
		SetOffset(int32(params.Offset))
	if params.Search != "" {
		input.SetSearch(params.Search)
	}
	resp, err := c.aidap.DescribeDBAccountsWithContext(ctx, input)
	if err != nil {
		return DescribeDBAccountsResult{}, errors.Errorf("failed to describe dbaccounts: %w", err)
	}
	var out struct {
		Total    int         `json:"Total"`
		Accounts []DBAccount `json:"Accounts"`
	}
	if err := remarshal(resp, &out); err != nil {
		return DescribeDBAccountsResult{}, err
	}
	return DescribeDBAccountsResult{Total: out.Total, Accounts: out.Accounts}, nil
}

func (c *Client) ResolvePrimaryDatabaseComputeID(ctx context.Context, workspaceID, branchID string) (resolvedBranchID, computeID string, err error) {
	branchID, err = c.ResolveDefaultBranchID(ctx, workspaceID, branchID)
	if err != nil {
		return "", "", err
	}
	computes, err := c.DescribeComputes(ctx, workspaceID, branchID, ServiceTypeDatabase)
	if err != nil {
		return "", "", err
	}
	for _, compute := range computes.Computes {
		if compute.ServiceType == ServiceTypeDatabase && compute.ComputeRole == ComputeRolePrimary {
			return branchID, compute.ComputeID, nil
		}
	}
	return "", "", errors.Errorf("primary database compute not found for branch %s", branchID)
}
