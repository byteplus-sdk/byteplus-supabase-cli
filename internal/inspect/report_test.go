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

package inspect

import (
	"context"
	"fmt"
	"io/fs"
	"testing"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/inspect/pgss"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/testing/dbtest"
	"github.com/byteplus-sdk/byteplus-supabase-cli/pkg/pgtest"
	"github.com/jackc/pgconn"
	"github.com/spf13/afero"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const resolveSchemaQuery = `SELECT n.nspname FROM pg_extension e JOIN pg_namespace n ON n.oid = e.extnamespace WHERE e.extname = $1`

var dbConfig = pgconn.Config{
	Host:     "127.0.0.1",
	Port:     5432,
	User:     "admin",
	Password: "password",
	Database: "postgres",
}

func TestReportCommand(t *testing.T) {
	t.Run("runs all queries", func(t *testing.T) {
		fsys := afero.NewMemMapFs()
		// Setup mock postgres
		conn := pgtest.NewConn()
		defer conn.Close(t)
		// The sweep resolves the pg_stat_statements schema once, up front.
		conn.Query(resolveSchemaQuery, "pg_stat_statements").
			Reply("SELECT 1", []any{"extensions"})
		// Iterate over all embedded SQL files
		sqlPaths, err := fs.Glob(queries, "*/*.sql")
		require.NoError(t, err)
		for _, fp := range sqlPaths {
			data, err := queries.ReadFile(fp)
			require.NoError(t, err)
			// The queries that read the extension are schema-qualified before
			// being wrapped, exactly as the sweep does it.
			prepared, ok := pgss.Prepare(string(data), "extensions", nil)
			require.True(t, ok)
			conn.Query(prepared, ignoreSchemas, dbConfig.Database).Reply("SELECT 0")
		}
		// Run test
		db := dbtest.MockDB(t, conn, dbConfig)
		defer db.Close()
		err = Report(context.Background(), ".", db, dbConfig.Database, fsys)
		assert.NoError(t, err)
		matches, err := afero.Glob(fsys, "*/*.csv")
		assert.NoError(t, err)
		assert.Len(t, matches, len(sqlPaths))
	})

	t.Run("skips extension queries when pg_stat_statements is disabled", func(t *testing.T) {
		fsys := afero.NewMemMapFs()
		conn := pgtest.NewConn()
		defer conn.Close(t)
		// No rows: the extension is not installed.
		conn.Query(resolveSchemaQuery, "pg_stat_statements").Reply("SELECT 0")
		sqlPaths, err := fs.Glob(queries, "*/*.sql")
		require.NoError(t, err)
		expected := 0
		for _, fp := range sqlPaths {
			data, err := queries.ReadFile(fp)
			require.NoError(t, err)
			prepared, ok := pgss.Prepare(string(data), "", pgss.ErrNotEnabled)
			if !ok {
				// calls and outliers read the extension as their data source,
				// so they are skipped entirely.
				continue
			}
			expected++
			conn.Query(prepared, ignoreSchemas, dbConfig.Database).Reply("SELECT 0")
		}
		db := dbtest.MockDB(t, conn, dbConfig)
		defer db.Close()
		err = Report(context.Background(), ".", db, dbConfig.Database, fsys)
		assert.NoError(t, err)
		matches, err := afero.Glob(fsys, "*/*.csv")
		assert.NoError(t, err)
		// Fewer CSVs than SQL files: the skipped queries produce none.
		assert.Len(t, matches, expected)
		assert.Less(t, expected, len(sqlPaths))
	})
}

func TestWrapQuery(t *testing.T) {
	t.Run("wraps query in csv", func(t *testing.T) {
		assert.Equal(t,
			"COPY (SELECT 1) TO STDOUT WITH CSV HEADER",
			wrapQuery("SELECT 1"),
		)
	})

	t.Run("replaces placeholder value", func(t *testing.T) {
		assert.Equal(t,
			fmt.Sprintf("COPY (SELECT 'a' LIKE ANY(%s)) TO STDOUT WITH CSV HEADER", ignoreSchemas),
			wrapQuery("SELECT 'a' LIKE ANY($1)", ignoreSchemas),
		)
	})
}
