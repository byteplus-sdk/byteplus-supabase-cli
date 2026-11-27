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
	"context"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/byteplus"
)

// QueryRequest is a SQL statement to run against a workspace.
type QueryRequest struct {
	SQL      string
	ReadOnly bool
}

// QueryResult is a statement's output in whichever form the engine produced it,
// because the two engines answer over different transports:
//
//   - Response holds the postgres-meta JSON body an HTTP engine (Supabase)
//     returns; the command renders it with its postgres-meta formatter, so
//     column order and the agent envelope are unchanged.
//   - Columns/Values hold a row set a wire engine (PostgreSQL/BytePG) decoded.
//   - Command holds the tag of a statement with no result set (DDL/DML on the
//     wire), printed verbatim.
//
// Exactly one of the three is set. The command renders whichever it is, so it
// never has to know which transport ran the query.
type QueryResult struct {
	Response []byte
	Columns  []string
	Values   [][]any
	Command  string
}

// QueryExecutor runs SQL against a workspace. This is the second seam the
// engines diverge on: Supabase executes through the postgres-meta route Kong
// exposes, PostgreSQL over a BytePG wire connection — an HTTP call versus the
// Postgres protocol, which no endpoint address could paper over, so it is its
// own capability rather than something built on EndpointResolver.
type QueryExecutor interface {
	ExecuteQuery(ctx context.Context, client *byteplus.Client, ref WorkspaceRef, req QueryRequest) (QueryResult, error)
}
