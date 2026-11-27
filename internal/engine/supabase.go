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

package engine

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/byteplus"
	"github.com/go-errors/errors"
)

// supabaseEndpointResolver answers from the workspace endpoint the Supabase
// surface serves — the kong address the console shows and supabase-js connects
// to.
type supabaseEndpointResolver struct{}

func (supabaseEndpointResolver) ResolveEndpoints(ctx context.Context, client *byteplus.Client, ref WorkspaceRef) (EndpointSet, error) {
	branchID, err := resolveBranchID(ctx, client, ref)
	if err != nil {
		return EndpointSet{}, err
	}
	result, err := client.DescribeWorkspaceEndpoints(ctx, byteplus.DescribeWorkspaceEndpointsParams{
		WorkspaceID: ref.WorkspaceID,
		BranchID:    branchID,
	})
	if err != nil {
		return EndpointSet{}, err
	}
	return EndpointSet{
		WorkspaceID: ref.WorkspaceID,
		BranchID:    branchID,
		Endpoints:   result.Endpoints,
	}, nil
}

// supabaseQueryExecutor runs SQL through the postgres-meta route Kong exposes,
// authenticated with the workspace's service role key. It returns the raw JSON
// body so the command renders it exactly as before this dispatch existed.
type supabaseQueryExecutor struct{}

type pgMetaQuery struct {
	Query    string `json:"query"`
	ReadOnly bool   `json:"read_only"`
}

func (supabaseQueryExecutor) ExecuteQuery(ctx context.Context, client *byteplus.Client, ref WorkspaceRef, req QueryRequest) (QueryResult, error) {
	access, err := client.ResolvePgMetaAccess(ctx, ref.WorkspaceID, ref.BranchID)
	if err != nil {
		return QueryResult{}, err
	}
	payload, err := json.Marshal(pgMetaQuery{Query: req.SQL, ReadOnly: req.ReadOnly})
	if err != nil {
		return QueryResult{}, errors.Errorf("failed to encode query request: %w", err)
	}
	body, err := access.DoRequest(ctx, http.MethodPost, "/postgres/query", bytes.NewReader(payload), byteplus.WithTimeout(byteplus.DBRequestTimeout))
	if err != nil {
		return QueryResult{}, err
	}
	return QueryResult{Response: body}, nil
}
