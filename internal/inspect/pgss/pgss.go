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

// Package pgss resolves where the pg_stat_statements extension is installed and
// rewrites the inspect queries that read it accordingly.
//
// The embedded *.sql files qualify the extension's relations with the
// "extensions" schema, which is where a Supabase-engine workspace keeps it. A
// PostgreSQL-engine workspace has no "extensions" schema — CREATE EXTENSION
// puts pg_stat_statements wherever the caller asked, usually "public" — so the
// hardcoded schema is replaced with the one the extension actually lives in,
// and its absence is reported in terms a user can act on instead of a bare
// "relation ... does not exist".
package pgss

import (
	"context"
	"database/sql"
	"strings"

	"github.com/go-errors/errors"
	pgx "github.com/jackc/pgx/v5"
)

// extension is the extension name and, in the embedded queries, the unqualified
// relation name its views share as a prefix (pg_stat_statements,
// pg_stat_statements_info).
const extension = "pg_stat_statements"

// hardcodedSchema is the schema the embedded queries qualify the extension's
// relations with. It is replaced with the resolved schema at run time.
const hardcodedSchema = "extensions"

// statsResetExpr is db-stats' only use of the extension: the reset time of the
// statistics. It is isolated so the command can drop just this field and keep
// working when the extension is absent, rather than failing whole.
const statsResetExpr = "(SELECT (now() - stats_reset)::text FROM " + hardcodedSchema + "." + extension + "_info)"

// ErrNotEnabled reports that pg_stat_statements is not installed on the target
// database. The commands that read it cannot run until it is enabled.
var ErrNotEnabled = errors.Errorf(
	"%s is not enabled on this database.\n\nEnable it, then re-run:\n\n  CREATE EXTENSION %s;", extension, extension)

// Requires reports whether a query reads pg_stat_statements at all.
func Requires(query string) bool {
	return strings.Contains(query, hardcodedSchema+"."+extension)
}

// QueryRower is the read side shared by *sql.DB and *sql.Conn. Callers pass a
// pinned *sql.Conn so the schema is resolved on the same connection — and so
// the same serverless compute node — the query then runs on.
type QueryRower interface {
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// ResolveSchema returns the schema pg_stat_statements is installed in, or
// ErrNotEnabled when the extension is not installed. Callers that can degrade
// without it check for ErrNotEnabled; callers that cannot return it as is.
func ResolveSchema(ctx context.Context, db QueryRower) (string, error) {
	var schema string
	err := db.QueryRowContext(ctx,
		`SELECT n.nspname FROM pg_extension e JOIN pg_namespace n ON n.oid = e.extnamespace WHERE e.extname = $1`,
		extension).Scan(&schema)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrNotEnabled
	}
	if err != nil {
		return "", errors.Errorf("failed to resolve the %s schema: %w", extension, err)
	}
	return schema, nil
}

// Qualify rewrites the hardcoded schema in a query to the one pg_stat_statements
// is actually installed in. The schema is quoted, so a non-default schema name
// is passed through safely.
func Qualify(query, schema string) string {
	quoted := pgx.Identifier{schema}.Sanitize()
	return strings.ReplaceAll(query, hardcodedSchema+"."+extension, quoted+"."+extension)
}

// DisableStatsReset removes db-stats' single dependency on the extension so the
// command still reports sizes and cache-hit rates when pg_stat_statements is
// absent; the reset time then falls through its COALESCE to N/A.
func DisableStatsReset(query string) string {
	return strings.ReplaceAll(query, statsResetExpr, "NULL")
}

// Prepare readies a query for a database where pg_stat_statements may or may
// not be enabled, using schema — the result of a single ResolveSchema call —
// and the error that came with it. It returns the query to run and whether to
// run it at all:
//
//   - a query that does not read the extension is returned unchanged;
//   - when the extension is enabled, its schema is qualified;
//   - when it is absent, db-stats drops the reset-time field and still runs,
//     while a query that reads the extension as its data source is skipped.
//
// It is the shared decision behind both the report sweep and the individual
// commands.
func Prepare(query, schema string, resolveErr error) (string, bool) {
	if !Requires(query) {
		return query, true
	}
	if resolveErr == nil {
		return Qualify(query, schema), true
	}
	if degraded := DisableStatsReset(query); errors.Is(resolveErr, ErrNotEnabled) && !Requires(degraded) {
		// The only reference was the reset-time field, so dropping it leaves a
		// query that no longer needs the extension.
		return degraded, true
	}
	return "", false
}
