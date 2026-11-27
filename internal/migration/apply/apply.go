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

package apply

import (
	"context"
	"fmt"
	"io/fs"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/migration/list"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils"
	"github.com/byteplus-sdk/byteplus-supabase-cli/pkg/migration"
	"github.com/jackc/pgx/v4"
	"github.com/spf13/afero"
	"github.com/spf13/viper"
)

func MigrateAndSeed(ctx context.Context, version string, conn *pgx.Conn, fsys afero.Fs) error {
	// If pg-delta is enabled, the source of truth for migrations is always the migrations only or the declarative files.
	// Declarative files must be used with `db schema declarative sync` commands always.
	if viper.GetBool("EXPERIMENTAL") && len(version) == 0 && !utils.IsPgDeltaEnabled() {
		if err := applySchemaFiles(ctx, conn, afero.NewIOFS(fsys)); err != nil {
			return err
		}
	} else if err := applyMigrationFiles(ctx, version, conn, fsys); err != nil {
		return err
	}
	return applySeedFiles(ctx, conn, fsys)
}

func applyMigrationFiles(ctx context.Context, version string, conn *pgx.Conn, fsys afero.Fs) error {
	if !utils.Config.Db.Migrations.Enabled {
		return nil
	}
	migrations, err := list.LoadPartialMigrations(version, fsys)
	if err != nil {
		return err
	}
	return migration.ApplyMigrations(ctx, migrations, conn, afero.NewIOFS(fsys))
}

func applySeedFiles(ctx context.Context, conn *pgx.Conn, fsys afero.Fs) error {
	if !utils.Config.Db.Seed.Enabled {
		return nil
	}
	seeds, err := migration.GetPendingSeeds(ctx, utils.Config.Db.Seed.SqlPaths, conn, afero.NewIOFS(fsys))
	if err != nil {
		return err
	}
	return migration.SeedData(ctx, seeds, conn, afero.NewIOFS(fsys))
}

func applySchemaFiles(ctx context.Context, conn *pgx.Conn, fsys fs.FS) error {
	declared, err := utils.Config.Db.Migrations.SchemaPaths.Files(fsys)
	if len(declared) == 0 {
		return err
	}
	for _, fp := range declared {
		schema, err := migration.NewMigrationFromFile(fp, fsys)
		if err != nil {
			return err
		}
		schema.Version = ""
		if err := schema.ExecBatch(ctx, conn); err != nil {
			utils.CmdSuggestion = fmt.Sprintf("See schema file: %s", utils.Bold(fp))
			return err
		}
	}
	return nil
}
