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

package list

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils/flags"
	"github.com/byteplus-sdk/byteplus-supabase-cli/pkg/api"
	"github.com/go-errors/errors"
	"github.com/spf13/afero"
)

func Run(ctx context.Context, fsys afero.Fs) error {
	opts := api.V1ListAllSnippetsParams{ProjectRef: &flags.Target.ProjectID}
	resp, err := utils.GetSupabase().V1ListAllSnippetsWithResponse(ctx, &opts)
	if err != nil {
		return errors.Errorf("failed to list snippets: %w", err)
	} else if resp.JSON200 == nil {
		return errors.Errorf("unexpected list snippets status %d: %s", resp.StatusCode(), string(resp.Body))
	}

	switch utils.OutputFormat.Value {
	case utils.OutputPretty:
		var table strings.Builder
		table.WriteString(`|ID|NAME|VISIBILITY|OWNER|CREATED AT (UTC)|UPDATED AT (UTC)|
|-|-|-|-|-|-|
`)
		for _, snippet := range resp.JSON200.Data {
			fmt.Fprintf(&table, "|`%s`|`%s`|`%s`|`%s`|`%s`|`%s`|\n",
				snippet.Id,
				strings.ReplaceAll(snippet.Name, "|", "\\|"),
				strings.ReplaceAll(string(snippet.Visibility), "|", "\\|"),
				strings.ReplaceAll(snippet.Owner.Username, "|", "\\|"),
				utils.FormatTimestamp(snippet.InsertedAt),
				utils.FormatTimestamp(snippet.UpdatedAt),
			)
		}
		return utils.RenderTable(table.String())
	case utils.OutputEnv:
		return errors.New(utils.ErrEnvNotSupported)
	}

	return utils.EncodeOutput(utils.OutputFormat.Value, os.Stdout, *resp.JSON200)
}
