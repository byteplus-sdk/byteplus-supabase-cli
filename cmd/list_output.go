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

package cmd

import (
	"fmt"
	"sort"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/pagination"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils"
	"github.com/spf13/cobra"
)

func writeMapListPage(cmd *cobra.Command, result map[string]interface{}, noun string, offset, limit int, collectionKeys ...string) error {
	var items []interface{}
	for _, key := range collectionKeys {
		if value, ok := result[key]; ok {
			var valid bool
			items, valid = value.([]interface{})
			if !valid {
				return fmt.Errorf("%s response field %q is not an array", noun, key)
			}
			break
		}
	}
	if items == nil {
		keys := make([]string, 0, len(result))
		for key := range result {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		return fmt.Errorf("%s response contains no recognized collection (response keys: %v)", noun, keys)
	}
	total := numericTotal(result["Total"], offset+len(items))
	if utils.OutputFormat.Value == utils.OutputPretty {
		if err := utils.EncodeOutput(utils.OutputJson, cmd.OutOrStdout(), items); err != nil {
			return err
		}
		pagination.FprintFooter(cmd.ErrOrStderr(), noun, "", offset, len(items), total, limit)
		return nil
	}
	return utils.EncodeOutput(utils.OutputFormat.Value, cmd.OutOrStdout(),
		pagination.NewListOutput(items, offset, len(items), total, limit))
}

func writeTypedListPage[T any](cmd *cobra.Command, items []T, noun string, offset, total, limit int) error {
	if utils.OutputFormat.Value == utils.OutputPretty {
		if err := utils.EncodeOutput(utils.OutputJson, cmd.OutOrStdout(), items); err != nil {
			return err
		}
		pagination.FprintFooter(cmd.ErrOrStderr(), noun, "", offset, len(items), total, limit)
		return nil
	}
	return utils.EncodeOutput(utils.OutputFormat.Value, cmd.OutOrStdout(),
		pagination.NewListOutput(items, offset, len(items), total, limit))
}

func numericTotal(value interface{}, fallback int) int {
	switch total := value.(type) {
	case int:
		return total
	case int32:
		return int(total)
	case int64:
		return int(total)
	case float32:
		return int(total)
	case float64:
		return int(total)
	default:
		return fallback
	}
}
