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

package query

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/byteplus"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/engine"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/resources"
	"github.com/go-errors/errors"
)

type BytePlusParams struct {
	Target    resources.ResourceContext
	SQL       string
	ReadOnly  bool
	Format    string
	AgentMode bool
}

type byteplusQueryRequest struct {
	Query    string `json:"query"`
	ReadOnly bool   `json:"read_only"`
}

// RunBytePlus executes SQL against a workspace, dispatching to the executor
// that fits its engine: Supabase runs through the postgres-meta route Kong
// exposes, PostgreSQL over a BytePG wire connection. Both render through the
// same formatter, so the output shape is identical across engines.
func RunBytePlus(ctx context.Context, client *byteplus.Client, params BytePlusParams, w io.Writer) error {
	detail, err := client.DescribeWorkspaceDetail(ctx, params.Target.WorkspaceID)
	if err != nil {
		return err
	}
	provider, err := engine.For(detail.Workspace.EngineType)
	if err != nil {
		return err
	}
	if provider.Query == nil {
		return engine.Unsupported("db query", detail.Workspace.EngineType)
	}
	result, err := provider.Query.ExecuteQuery(ctx, client, engine.WorkspaceRef{
		WorkspaceID: params.Target.WorkspaceID,
		BranchID:    params.Target.BranchID,
	}, engine.QueryRequest{SQL: params.SQL, ReadOnly: params.ReadOnly})
	if err != nil {
		return err
	}
	switch {
	case result.Response != nil:
		// Supabase: render the postgres-meta body exactly as before.
		return formatLinkedResponse(w, result.Response, params.Format, params.AgentMode)
	case result.Command != "":
		// A wire statement with no result set (DDL/DML): print its tag.
		_, err := fmt.Fprintln(w, result.Command)
		return err
	default:
		return formatOutput(w, params.Format, params.AgentMode, result.Columns, result.Values, nil)
	}
}

// ExecuteBytePlus executes SQL against the workspace and returns a JSON row
// array. Supabase returns the postgres-meta body directly; PostgreSQL runs over
// BytePG and is encoded into the same shape for callers that need raw rows.
func ExecuteBytePlus(ctx context.Context, client *byteplus.Client, params BytePlusParams) ([]byte, error) {
	detail, err := client.DescribeWorkspaceDetail(ctx, params.Target.WorkspaceID)
	if err != nil {
		return nil, err
	}
	provider, err := engine.For(detail.Workspace.EngineType)
	if err != nil {
		return nil, err
	}
	if provider.Query == nil {
		return nil, engine.Unsupported("db query", detail.Workspace.EngineType)
	}
	result, err := provider.Query.ExecuteQuery(ctx, client, engine.WorkspaceRef{
		WorkspaceID: params.Target.WorkspaceID,
		BranchID:    params.Target.BranchID,
	}, engine.QueryRequest{SQL: params.SQL, ReadOnly: params.ReadOnly})
	if err != nil {
		return nil, err
	}
	if result.Response != nil {
		return result.Response, nil
	}
	return encodeQueryRows(result)
}

func encodeQueryRows(result engine.QueryResult) ([]byte, error) {
	rows := make([]map[string]any, len(result.Values))
	for i, values := range result.Values {
		row := make(map[string]any, len(result.Columns))
		for j, col := range result.Columns {
			if j < len(values) {
				row[col] = normalizeJSONValue(values[j])
			}
		}
		rows[i] = row
	}
	body, err := json.Marshal(rows)
	if err != nil {
		return nil, errors.Errorf("failed to encode query response: %w", err)
	}
	return body, nil
}

func normalizeJSONValue(v any) any {
	switch value := v.(type) {
	case []byte:
		if json.Valid(value) {
			return json.RawMessage(value)
		}
		return string(value)
	default:
		return value
	}
}

func runBytePlusHTTPQuery(ctx context.Context, queryURL, serviceRoleKey, sql, format string, agentMode bool, w io.Writer) error {
	body, err := runBytePlusHTTPQueryRaw(ctx, queryURL, serviceRoleKey, sql, false)
	if err != nil {
		return err
	}
	return formatLinkedResponse(w, body, format, agentMode)
}

func runBytePlusHTTPQueryRaw(ctx context.Context, queryURL, serviceRoleKey, sql string, readOnly bool) ([]byte, error) {
	payload, err := json.Marshal(byteplusQueryRequest{Query: sql, ReadOnly: readOnly})
	if err != nil {
		return nil, errors.Errorf("failed to encode query request: %w", err)
	}
	access := byteplus.PgMetaAccess{ServiceRoleKey: serviceRoleKey}
	return access.DoRequestRaw(ctx, http.MethodPost, queryURL, bytes.NewReader(payload), byteplus.WithTimeout(byteplus.DBRequestTimeout))
}

func formatLinkedResponse(w io.Writer, body []byte, format string, agentMode bool) error {
	var rows []map[string]interface{}
	if err := json.Unmarshal(body, &rows); err != nil {
		_, err := w.Write(append(body, '\n'))
		return err
	}
	if len(rows) == 0 {
		return formatOutput(w, format, agentMode, nil, nil, nil)
	}
	cols := orderedKeys(body)
	if len(cols) == 0 {
		for key := range rows[0] {
			cols = append(cols, key)
		}
	}
	data := make([][]interface{}, len(rows))
	for i, row := range rows {
		values := make([]interface{}, len(cols))
		for j, col := range cols {
			values[j] = row[col]
		}
		data[i] = values
	}
	return formatOutput(w, format, agentMode, cols, data, nil)
}

func resolveQueryURL(endpoints []byteplus.Endpoint) (string, error) {
	baseURL, err := byteplus.ResolvePgMetaBaseURL(endpoints)
	if err != nil {
		return "", err
	}
	return byteplus.BuildPgMetaURL(baseURL, "/postgres/query")
}
