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

package vacuum_stats

import (
	"context"
	"testing"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/db/reset"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/testing/dbtest"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils"
	"github.com/byteplus-sdk/byteplus-supabase-cli/pkg/pgtest"
	"github.com/jackc/pgconn"
	"github.com/spf13/afero"
	"github.com/stretchr/testify/assert"
)

var dbConfig = pgconn.Config{
	Host:     "127.0.0.1",
	Port:     5432,
	User:     "admin",
	Password: "password",
	Database: "postgres",
}

func TestVacuumCommand(t *testing.T) {
	t.Run("inspects vacuum stats", func(t *testing.T) {
		// Setup in-memory fs
		fsys := afero.NewMemMapFs()
		// Setup mock postgres
		conn := pgtest.NewConn()
		defer conn.Close(t)
		conn.Query(VacuumStatsQuery, reset.LikeEscapeSchema(utils.InternalSchemas)).
			Reply("SELECT 1", Result{
				Name:                 "test_schema.test_table",
				Last_vacuum:          "2021-01-01 00:00:00",
				Last_autovacuum:      "2021-01-01 00:00:00",
				Last_analyze:         "2021-01-01 00:00:00",
				Last_autoanalyze:     "2021-01-01 00:00:00",
				Rowcount:             "1000",
				Dead_rowcount:        "100",
				Autovacuum_threshold: "100",
				Expect_autovacuum:    "yes",
				Expect_autoanalyze:   "yes",
			})
		// Run test
		db := dbtest.MockDB(t, conn, dbConfig)
		defer db.Close()
		err := Run(context.Background(), db, dbConfig.Database, fsys)
		// Check error
		assert.NoError(t, err)
	})
}
