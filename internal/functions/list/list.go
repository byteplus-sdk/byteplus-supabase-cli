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
	"strings"
	"time"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/pagination"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils"
	"github.com/byteplus-sdk/byteplus-supabase-cli/pkg/api"
	"github.com/go-errors/errors"
	"github.com/spf13/afero"
)

func Run(ctx context.Context, projectRef string, fsys afero.Fs) error {
	resp, err := utils.GetSupabase().V1ListAllFunctionsWithResponse(ctx, projectRef)
	if err != nil {
		return errors.Errorf("failed to list functions: %w", err)
	} else if resp.JSON200 == nil {
		return errors.Errorf("unexpected list functions status %d: %s", resp.StatusCode(), string(resp.Body))
	}
	return outputFunctions(*resp.JSON200, pagination.DefaultLimit, 0)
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

func outputFunctions(functions []api.FunctionResponse, limit, offset int) error {
	total := len(functions)
	functions = pagination.Slice(functions, offset, limit)
	count := len(functions)
	switch utils.OutputFormat.Value {
	case utils.OutputPretty:
		var table strings.Builder
		table.WriteString(`|ID|NAME|SLUG|STATUS|VERSION|UPDATED_AT (UTC)|
|-|-|-|-|-|-|
`)
		for _, function := range functions {
			t := time.UnixMilli(function.UpdatedAt)
			fmt.Fprintf(&table, "|`%s`|`%s`|`%s`|`%s`|`%d`|`%s`|\n",
				function.Id,
				function.Name,
				function.Slug,
				function.Status,
				function.Version,
				utils.FormatTime(t),
			)
		}
		if err := utils.RenderTable(table.String()); err != nil {
			return err
		}
		pagination.FprintFooter(os.Stderr, "functions", "", offset, count, total, limit)
		return nil
	case utils.OutputEnv:
		return errors.New(utils.ErrEnvNotSupported)
	}

	return utils.EncodeOutput(utils.OutputFormat.Value, os.Stdout,
		pagination.NewListOutput(functions, offset, count, total, limit))
}
