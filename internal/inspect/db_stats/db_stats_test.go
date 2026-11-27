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

package db_stats

import (
	"context"
	"testing"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/db/reset"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/inspect/pgss"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/testing/dbtest"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils"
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

func TestDBStatsCommand(t *testing.T) {
	t.Run("inspects size of all indexes", func(t *testing.T) {
		// Setup in-memory fs
		fsys := afero.NewMemMapFs()
		// Setup mock postgres
		conn := pgtest.NewConn()
		defer conn.Close(t)
		conn.Query(resolveSchemaQuery, "pg_stat_statements").
			Reply("SELECT 1", []any{"extensions"})
		conn.Query(pgss.Qualify(DBStatsQuery, "extensions"), reset.LikeEscapeSchema(utils.InternalSchemas), dbConfig.Database).
			Reply("SELECT 1", Result{
				Database_size:          "8GB",
				Total_index_size:       "8GB",
				Total_table_size:       "8GB",
				Total_toast_size:       "8GB",
				Time_since_stats_reset: "8GB",
				Index_hit_rate:         "0.89",
				Table_hit_rate:         "0.98",
				WAL_size:               "8GB",
			})
		db := dbtest.MockDB(t, conn, dbConfig)
		defer db.Close()
		// Run test
		err := Run(context.Background(), db, dbConfig.Database, fsys)
		// Check error
		assert.NoError(t, err)
	})

	t.Run("still runs when pg_stat_statements is disabled", func(t *testing.T) {
		// The extension is absent, so the reset-time field is dropped and the
		// rest of db-stats — sizes, cache-hit rates — still reports.
		fsys := afero.NewMemMapFs()
		conn := pgtest.NewConn()
		defer conn.Close(t)
		conn.Query(resolveSchemaQuery, "pg_stat_statements").Reply("SELECT 0")
		conn.Query(pgss.DisableStatsReset(DBStatsQuery), reset.LikeEscapeSchema(utils.InternalSchemas), dbConfig.Database).
			Reply("SELECT 1", Result{
				Database_size:          "8GB",
				Total_index_size:       "8GB",
				Total_table_size:       "8GB",
				Total_toast_size:       "8GB",
				Time_since_stats_reset: "N/A",
				Index_hit_rate:         "0.89",
				Table_hit_rate:         "0.98",
				WAL_size:               "8GB",
			})
		db := dbtest.MockDB(t, conn, dbConfig)
		defer db.Close()
		err := Run(context.Background(), db, dbConfig.Database, fsys)
		assert.NoError(t, err)
	})
}
