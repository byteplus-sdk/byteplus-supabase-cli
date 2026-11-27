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

package calls

import (
	"context"
	"testing"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/inspect/pgss"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/testing/dbtest"
	"github.com/byteplus-sdk/byteplus-supabase-cli/pkg/pgtest"
	"github.com/jackc/pgconn"
	"github.com/spf13/afero"
	"github.com/stretchr/testify/assert"
)

const resolveSchemaQuery = `SELECT n.nspname FROM pg_extension e JOIN pg_namespace n ON n.oid = e.extnamespace WHERE e.extname = $1`

var dbConfig = pgconn.Config{
	Host:     "127.0.0.1",
	Port:     5432,
	User:     "admin",
	Password: "password",
	Database: "postgres",
}

func TestCallsCommand(t *testing.T) {
	t.Run("inspects calls", func(t *testing.T) {
		// Setup in-memory fs
		fsys := afero.NewMemMapFs()
		// Setup mock postgres
		conn := pgtest.NewConn()
		defer conn.Close(t)
		conn.Query(resolveSchemaQuery, "pg_stat_statements").
			Reply("SELECT 1", []any{"extensions"})
		conn.Query(pgss.Qualify(CallsQuery, "extensions")).
			Reply("SELECT 1", Result{
				Total_exec_time: "0.9",
				Prop_exec_time:  "0.9",
				Ncalls:          "0.9",
				Sync_io_time:    "0.9",
				Query:           "SELECT 1",
			})
		// Run test
		db := dbtest.MockDB(t, conn, dbConfig)
		defer db.Close()
		err := Run(context.Background(), db, dbConfig.Database, fsys)
		// Check error
		assert.NoError(t, err)
	})

	t.Run("errors clearly when pg_stat_statements is disabled", func(t *testing.T) {
		fsys := afero.NewMemMapFs()
		conn := pgtest.NewConn()
		defer conn.Close(t)
		// No rows means the extension is not installed.
		conn.Query(resolveSchemaQuery, "pg_stat_statements").Reply("SELECT 0")
		db := dbtest.MockDB(t, conn, dbConfig)
		defer db.Close()
		err := Run(context.Background(), db, dbConfig.Database, fsys)
		assert.ErrorIs(t, err, pgss.ErrNotEnabled)
	})
}
