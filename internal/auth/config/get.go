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

package config

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"sort"
	"strings"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/byteplus"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils"
	"github.com/go-errors/errors"
)

// RunBytePlusGet retrieves Auth general config and outputs to stdout.
// If keys is empty, all config is output; otherwise only the specified keys.
func RunBytePlusGet(ctx context.Context, client *byteplus.Client, workspaceID, branchID string, keys []string) error {
	configMap, err := GetAuthConfig(ctx, client, workspaceID, branchID)
	if err != nil {
		return err
	}
	// Filter by --key if specified (case-insensitive substring match)
	if len(keys) > 0 {
		filtered := make(map[string]interface{})
		for k, v := range configMap {
			for _, pattern := range keys {
				if strings.Contains(strings.ToUpper(k), strings.ToUpper(pattern)) {
					filtered[k] = v
					break
				}
			}
		}
		if len(filtered) == 0 {
			return errors.Errorf("no config keys matched filter %v", keys)
		}
		configMap = filtered
	}
	return outputConfig(configMap)
}

// GetAuthConfig fetches Auth config via the Auth Admin API.
func GetAuthConfig(ctx context.Context, client *byteplus.Client, workspaceID, branchID string) (map[string]interface{}, error) {
	access, err := client.ResolvePgMetaAccess(ctx, workspaceID, branchID)
	if err != nil {
		return nil, err
	}
	body, err := access.DoRequest(ctx, http.MethodGet, "/auth/v1/config", nil)
	if err != nil {
		return nil, err
	}
	var configMap map[string]interface{}
	if err := json.Unmarshal(body, &configMap); err != nil {
		return nil, errors.Errorf("failed to decode auth config response: %w", err)
	}
	return configMap, nil
}

func outputConfig(configMap map[string]interface{}) error {
	// Sort by key
	keys := make([]string, 0, len(configMap))
	for k := range configMap {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	switch utils.OutputFormat.Value {
	case utils.OutputPretty:
		table := "|KEY|VALUE|\n|-|-|\n"
		for _, k := range keys {
			v := formatValue(configMap[k])
			table += fmt.Sprintf("|`%s`|`%s`|\n", utils.FormatTableValue(k), utils.FormatTableValue(v))
		}
		return utils.RenderTable(table)
	default:
		// JSON / YAML / TOML formats: output the map directly
		sorted := make(map[string]interface{}, len(keys))
		for _, k := range keys {
			sorted[k] = configMap[k]
		}
		return utils.EncodeOutput(utils.OutputFormat.Value, os.Stdout, sorted)
	}
}

func formatValue(v interface{}) string {
	switch val := v.(type) {
	case nil:
		return ""
	case string:
		return val
	case bool:
		if val {
			return "true"
		}
		return "false"
	default:
		b, _ := json.Marshal(val)
		return string(b)
	}
}
