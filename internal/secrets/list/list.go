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

// Copyright (c) 2021 Supabase, Inc. and contributors
//
// This file has been modified by BytePlus Pte. Ltd.
//
// Original file was released under MIT License, with the full license text
// available at https://github.com/supabase/cli/blob/main/LICENSE.
//
// This modified file is released under the same license.

package list

import (
	"context"
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/pagination"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils"
	"github.com/byteplus-sdk/byteplus-supabase-cli/pkg/api"
	"github.com/go-errors/errors"
	"github.com/spf13/afero"
)

func Run(ctx context.Context, projectRef string, fsys afero.Fs) error {
	secrets, err := GetSecretDigests(ctx, projectRef)
	if err != nil {
		return err
	}
	return outputSecrets(secrets, pagination.DefaultLimit, 0)
}

func pageArgs(paging []int) (int, int) {
	limit, offset := pagination.DefaultLimit, 0
	if len(paging) > 0 {
		limit = paging[0]
	}
	if len(paging) > 1 {
		offset = paging[1]
	}
	return limit, offset
}

func outputSecrets(secrets []api.SecretResponse, limit, offset int) error {
	total := len(secrets)
	secrets = pagination.Slice(secrets, offset, limit)
	count := len(secrets)
	switch utils.OutputFormat.Value {
	case utils.OutputPretty:
		table := `|NAME|DIGEST|
|-|-|
`
		for _, secret := range secrets {
			table += fmt.Sprintf("|`%s`|`%s`|\n", strings.ReplaceAll(secret.Name, "|", "\\|"), secret.Value)
		}
		if err := utils.RenderTable(table); err != nil {
			return err
		}
		pagination.FprintFooter(os.Stderr, "secrets", "", offset, count, total, limit)
		return nil
	case utils.OutputEnv:
		return errors.New(utils.ErrEnvNotSupported)
	}

	return utils.EncodeOutput(utils.OutputFormat.Value, os.Stdout,
		pagination.NewListOutput(secrets, offset, count, total, limit))
}

func GetSecretDigests(ctx context.Context, projectRef string) ([]api.SecretResponse, error) {
	resp, err := utils.GetSupabase().V1ListAllSecretsWithResponse(ctx, projectRef)
	if err != nil {
		return nil, errors.Errorf("failed to list secrets: %w", err)
	} else if resp.JSON200 == nil {
		return nil, errors.Errorf("unexpected list secrets status %d: %s", resp.StatusCode(), string(resp.Body))
	}
	secrets := *resp.JSON200
	sort.Slice(secrets, func(i, j int) bool {
		return secrets[i].Name < secrets[j].Name
	})
	return secrets, nil
}
