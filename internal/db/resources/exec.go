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

// Package resources manages a Supabase branch's database accounts (Postgres
// roles) and databases through the data-plane pg-meta surface, the same HTTP
// route `db query` uses. It replaces the control-plane ByteAIDAP Actions that
// previously backed these commands: the operations are ordinary SQL
// (CREATE/ALTER/DROP ROLE, CREATE/DROP DATABASE), so running them over pg-meta
// with the branch service-role key removes the dependency on the control plane
// having the corresponding Action enabled for a workspace.
package resources

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/byteplus"
	"github.com/go-errors/errors"
)

// pgMetaQuery is the postgres-meta request body. It matches the shape used by
// db query and db api-config.
type pgMetaQuery struct {
	Query    string `json:"query"`
	ReadOnly bool   `json:"read_only"`
}

// ExecPgMetaSQL runs sql against the branch's Supabase pg-meta surface. It uses
// ResolveSupabasePgMetaAccess so a non-Supabase-engine workspace fails with a
// clear "not supported" error rather than an opaque endpoint-resolution failure.
// A non-2xx response is returned as *byteplus.StatusError, whose body carries
// the postgres error JSON verbatim (error passthrough).
func ExecPgMetaSQL(ctx context.Context, client *byteplus.Client, workspaceID, branchID, sql string, readOnly bool) ([]byte, error) {
	access, err := client.ResolveSupabasePgMetaAccess(ctx, workspaceID, branchID, "db accounts/databases")
	if err != nil {
		return nil, err
	}
	return executePgMetaSQL(ctx, access, sql, readOnly)
}

func executePgMetaSQL(ctx context.Context, access byteplus.PgMetaAccess, sql string, readOnly bool) ([]byte, error) {
	payload, err := json.Marshal(pgMetaQuery{Query: sql, ReadOnly: readOnly})
	if err != nil {
		return nil, errors.Errorf("failed to encode query request: %w", err)
	}
	return access.DoRequest(ctx, http.MethodPost, "/postgres/query", bytes.NewReader(payload), byteplus.WithTimeout(byteplus.DBRequestTimeout))
}

// dollarQuote wraps s in a PostgreSQL dollar-quoted string literal. Dollar
// quoting performs no escape processing, so the returned token embeds arbitrary
// user input safely: the tag is chosen so it never appears in s ($q$, then
// $q0$, $q1$, ... until free). This is the single Go-side escaping primitive;
// all identifier/literal quoting proper is done server-side by format().
func dollarQuote(s string) string {
	tag := "$q$"
	for i := 0; strings.Contains(s, tag); i++ {
		tag = "$q" + itoa(i) + "$"
	}
	return tag + s + tag
}

// itoa is a tiny non-negative int formatter, kept local so dollarQuote has no
// strconv dependency and stays trivially auditable.
func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}

// composeStatement asks Postgres to build a statement with format(), so all %I
// (identifier) and %L (literal) quoting happens server-side. formatSpec and
// every arg are embedded via dollarQuote, so no user input is concatenated into
// SQL unescaped. It returns the composed statement text for a follow-up
// ExecPgMetaSQL call — a two-step compose-then-execute that also works for
// CREATE DATABASE, which cannot run inside a function/DO block.
func composeStatement(ctx context.Context, client *byteplus.Client, workspaceID, branchID, formatSpec string, args ...string) (string, error) {
	var sql strings.Builder
	sql.WriteString("select format(")
	sql.WriteString(dollarQuote(formatSpec))
	for _, arg := range args {
		sql.WriteString(", ")
		sql.WriteString(dollarQuote(arg))
	}
	sql.WriteString(") as stmt;")

	body, err := ExecPgMetaSQL(ctx, client, workspaceID, branchID, sql.String(), true)
	if err != nil {
		return "", err
	}
	var rows []struct {
		Stmt string `json:"stmt"`
	}
	if err := json.Unmarshal(body, &rows); err != nil {
		return "", errors.Errorf("failed to parse composed statement: %w", err)
	}
	if len(rows) == 0 {
		return "", errors.New("failed to compose statement: empty response")
	}
	return rows[0].Stmt, nil
}

// execComposed composes a statement with format() then executes it as a plain
// (non-read-only) statement. Used by every write helper in this package.
func execComposed(ctx context.Context, client *byteplus.Client, workspaceID, branchID, formatSpec string, args ...string) error {
	stmt, err := composeStatement(ctx, client, workspaceID, branchID, formatSpec, args...)
	if err != nil {
		return err
	}
	_, err = ExecPgMetaSQL(ctx, client, workspaceID, branchID, stmt, false)
	return err
}
