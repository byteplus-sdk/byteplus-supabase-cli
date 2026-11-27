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
	"fmt"
	"os"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/db/pgcache"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/migration/apply"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils"
	"github.com/byteplus-sdk/byteplus-supabase-cli/pkg/migration"
	"github.com/byteplus-sdk/byteplus-supabase-cli/pkg/vault"
	"github.com/go-errors/errors"
	"github.com/jackc/pgconn"
	"github.com/jackc/pgx/v4"
	"github.com/spf13/afero"
)

func Run(ctx context.Context, last uint, config pgconn.Config, fsys afero.Fs, options ...func(*pgx.ConnConfig)) error {
	if last == 0 {
		return errors.Errorf("--last must be greater than 0")
	}
	conn, err := utils.ConnectByConfig(ctx, config, options...)
	if err != nil {
		return err
	}
	defer conn.Close(context.Background())
	remoteMigrations, err := migration.ListRemoteMigrations(ctx, conn)
	if err != nil {
		return err
	}
	total := uint(len(remoteMigrations))
	if total <= last {
		utils.CmdSuggestion = fmt.Sprintf("Try %s if you want to revert all migrations.", utils.Aqua("supabase db reset"))
		return errors.Errorf("--last must be smaller than total applied migrations: %d", total)
	}
	msg := confirmResetAll(remoteMigrations[total-last:])
	if shouldReset, err := utils.NewConsole().PromptYesNo(ctx, msg, false); err != nil {
		return err
	} else if !shouldReset {
		return errors.New(context.Canceled)
	}
	version := remoteMigrations[total-last-1]
	fmt.Fprintln(os.Stderr, "Resetting database to version:", version)
	return ResetAll(ctx, version, conn, fsys)
}

func ResetAll(ctx context.Context, version string, conn *pgx.Conn, fsys afero.Fs) error {
	if err := migration.DropUserSchemas(ctx, conn); err != nil {
		return err
	}
	if err := vault.UpsertVaultSecrets(ctx, utils.Config.Db.Vault, conn); err != nil {
		return err
	}
	if err := apply.MigrateAndSeed(ctx, version, conn, fsys); err != nil {
		return err
	}
	if err := pgcache.TryCacheMigrationsCatalog(ctx, conn.Config().Config, "", version, fsys); err != nil {
		fmt.Fprintln(os.Stderr, "Warning: failed to cache migrations catalog:", err)
	}
	return nil
}

func confirmResetAll(pending []string) string {
	msg := fmt.Sprintln("Do you want to revert the following migrations?")
	for _, v := range pending {
		msg += fmt.Sprintf(" • %s\n", utils.Bold(v))
	}
	msg += fmt.Sprintf("%s you will lose all data in this database.", utils.Yellow("WARNING:"))
	return msg
}
