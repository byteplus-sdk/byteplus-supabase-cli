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

package vault

import (
	"context"
	"fmt"
	"os"

	"github.com/byteplus-sdk/byteplus-supabase-cli/pkg/config"
	"github.com/byteplus-sdk/byteplus-supabase-cli/pkg/pgxv5"
	"github.com/go-errors/errors"
	"github.com/jackc/pgx/v4"
)

const (
	CREATE_VAULT_KV = "SELECT vault.create_secret($1, $2)"
	READ_VAULT_KV   = "SELECT id, name FROM vault.secrets WHERE name = ANY($1)"
	UPDATE_VAULT_KV = "SELECT vault.update_secret($1, $2)"
)

type VaultTable struct {
	Id   string
	Name string
}

func UpsertVaultSecrets(ctx context.Context, secrets map[string]config.Secret, conn *pgx.Conn) error {
	var keys []string
	toInsert := map[string]string{}
	for k, v := range secrets {
		if len(v.SHA256) > 0 {
			keys = append(keys, k)
			toInsert[k] = v.Value
		}
	}
	if len(keys) == 0 {
		return nil
	}
	fmt.Fprintln(os.Stderr, "Updating vault secrets...")
	rows, err := conn.Query(ctx, READ_VAULT_KV, keys)
	if err != nil {
		return errors.Errorf("failed to read vault: %w", err)
	}
	toUpdate, err := pgxv5.CollectRows[VaultTable](rows)
	if err != nil {
		return err
	}
	batch := pgx.Batch{}
	for _, r := range toUpdate {
		secret := secrets[r.Name]
		batch.Queue(UPDATE_VAULT_KV, r.Id, secret.Value)
		delete(toInsert, r.Name)
	}
	// Remaining secrets should be created
	for k, v := range toInsert {
		batch.Queue(CREATE_VAULT_KV, v, k)
	}
	if err := conn.SendBatch(ctx, &batch).Close(); err != nil {
		return errors.Errorf("failed to update vault: %w", err)
	}
	return nil
}
