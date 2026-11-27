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

package down

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/testing/helper"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils"
	"github.com/byteplus-sdk/byteplus-supabase-cli/pkg/migration"
	"github.com/byteplus-sdk/byteplus-supabase-cli/pkg/pgtest"
	"github.com/jackc/pgconn"
	"github.com/jackc/pgerrcode"
	"github.com/spf13/afero"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var dbConfig = pgconn.Config{
	Host:     "127.0.0.1",
	Port:     5432,
	User:     "admin",
	Password: "password",
	Database: "postgres",
}

func TestMigrationsDown(t *testing.T) {
	// Resetting migrations on a remote database needs confirmation, and a test
	// has no terminal to confirm at — so these cases stop at the gate, which is
	// exactly what must happen when nobody said yes.
	t.Run("stops without confirmation", func(t *testing.T) {
		// Setup in-memory fs
		fsys := afero.NewMemMapFs()
		files := []string{
			filepath.Join(utils.MigrationsDir, "20221201000000_test.sql"),
			filepath.Join(utils.MigrationsDir, "20221201000001_test.sql"),
			filepath.Join(utils.MigrationsDir, "20221201000002_test.sql"),
		}
		for _, path := range files {
			require.NoError(t, afero.WriteFile(fsys, path, []byte(""), 0644))
		}
		// Setup mock postgres
		conn := pgtest.NewConn()
		defer conn.Close(t)
		conn.Query(migration.LIST_MIGRATION_VERSION).
			Reply("SELECT 2", []any{"20221201000000"}, []any{"20221201000001"})
		// Run test
		err := Run(context.Background(), 1, dbConfig, fsys, conn.Intercept)
		// Check error
		assert.ErrorContains(t, err, "confirmation required")
	})

	t.Run("throws error on out of range", func(t *testing.T) {
		// Setup in-memory fs
		fsys := afero.NewMemMapFs()
		// Setup mock postgres
		conn := pgtest.NewConn()
		defer conn.Close(t)
		conn.Query(migration.LIST_MIGRATION_VERSION).
			Reply("SELECT 2", []any{"20221201000000"}, []any{"20221201000001"})
		// Run test
		err := Run(context.Background(), 2, dbConfig, fsys, conn.Intercept)
		// Check error
		assert.ErrorContains(t, err, "--last must be smaller than total applied migrations: 2")
	})

	t.Run("throws error on insufficient privilege", func(t *testing.T) {
		// Setup in-memory fs
		fsys := afero.NewMemMapFs()
		// Setup mock postgres
		conn := pgtest.NewConn()
		defer conn.Close(t)
		conn.Query(migration.LIST_MIGRATION_VERSION).
			ReplyError(pgerrcode.InsufficientPrivilege, "permission denied for relation supabase_migrations")
		// Run test
		err := Run(context.Background(), 1, dbConfig, fsys, conn.Intercept)
		// Check error
		assert.ErrorContains(t, err, "ERROR: permission denied for relation supabase_migrations (SQLSTATE 42501)")
	})
}

func TestResetRemote(t *testing.T) {
	t.Run("resets remote database", func(t *testing.T) {
		// Setup in-memory fs
		fsys := afero.NewMemMapFs()
		path := filepath.Join(utils.MigrationsDir, "0_schema.sql")
		require.NoError(t, afero.WriteFile(fsys, path, nil, 0644))
		// Setup mock postgres
		conn := pgtest.NewConn()
		defer conn.Close(t)
		conn.Query(migration.DropObjects).
			Reply("INSERT 0")
		helper.MockMigrationHistory(conn).
			Query("RESET ALL").
			Reply("RESET").
			Query(migration.INSERT_MIGRATION_VERSION, "0", "schema", nil).
			Reply("INSERT 0 1")
		// Run test
		err := ResetAll(context.Background(), "", conn.MockClient(t), fsys)
		// Check error
		assert.NoError(t, err)
	})

	t.Run("resets remote database with seed config disabled", func(t *testing.T) {
		// Setup in-memory fs
		fsys := afero.NewMemMapFs()
		path := filepath.Join(utils.MigrationsDir, "0_schema.sql")
		require.NoError(t, afero.WriteFile(fsys, path, nil, 0644))
		seedPath := filepath.Join(utils.SupabaseDirPath, "seed.sql")
		// Will raise an error when seeding
		require.NoError(t, afero.WriteFile(fsys, seedPath, []byte("INSERT INTO test_table;"), 0644))
		// Setup mock postgres
		conn := pgtest.NewConn()
		defer conn.Close(t)
		conn.Query(migration.DropObjects).
			Reply("INSERT 0")
		helper.MockMigrationHistory(conn).
			Query("RESET ALL").
			Reply("RESET").
			Query(migration.INSERT_MIGRATION_VERSION, "0", "schema", nil).
			Reply("INSERT 0 1")
		utils.Config.Db.Seed.Enabled = false
		// Run test
		err := ResetAll(context.Background(), "", conn.MockClient(t), fsys)
		// No error should be raised since we're skipping the seed
		assert.NoError(t, err)
	})

	t.Run("throws error on drop schema failure", func(t *testing.T) {
		// Setup in-memory fs
		fsys := afero.NewMemMapFs()
		// Setup mock postgres
		conn := pgtest.NewConn()
		defer conn.Close(t)
		conn.Query(migration.DropObjects).
			ReplyError(pgerrcode.InsufficientPrivilege, "permission denied for relation supabase_migrations")
		// Run test
		err := ResetAll(context.Background(), "", conn.MockClient(t), fsys)
		// Check error
		assert.ErrorContains(t, err, "ERROR: permission denied for relation supabase_migrations (SQLSTATE 42501)")
	})
}
