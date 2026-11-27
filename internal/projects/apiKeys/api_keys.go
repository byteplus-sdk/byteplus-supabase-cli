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

package apiKeys

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/byteplus"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/pagination"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils"
	"github.com/byteplus-sdk/byteplus-supabase-cli/pkg/api"
	"github.com/go-errors/errors"
	"github.com/oapi-codegen/nullable"
	"github.com/spf13/afero"
)

type RunBytePlusParams struct {
	WorkspaceID string
	BranchID    string
	Limit       int
	Offset      int
	Reveal      bool
	Fsys        afero.Fs
}

func Run(ctx context.Context, projectRef string, fsys afero.Fs) error {
	keys, err := RunGetApiKeys(ctx, projectRef)
	if err != nil {
		return err
	}

	switch utils.OutputFormat.Value {
	case utils.OutputPretty:
		table := `|NAME|KEY VALUE|
|-|-|
`
		for _, entry := range keys {
			k := strings.ReplaceAll(entry.Name, "|", "\\|")
			v := utils.MaskSecret(utils.SecretKindAPIKey, toValue(entry.ApiKey))
			table += fmt.Sprintf("|`%s`|`%s`|\n", k, v)
		}

		return utils.RenderTable(table)
	case utils.OutputToml, utils.OutputEnv:
		return utils.EncodeOutput(utils.OutputFormat.Value, os.Stdout, toEnv(keys, false))
	}

	return utils.EncodeOutput(utils.OutputFormat.Value, os.Stdout, mapAPIKeys(keys, false))
}

func RunBytePlus(ctx context.Context, params RunBytePlusParams) error {
	fsys := params.Fsys
	if fsys == nil {
		fsys = afero.NewOsFs()
	}
	cfgSet, err := byteplus.LoadConfigSetFromEnv()
	if err != nil {
		return err
	}
	workspace, cfg, err := findSupabaseWorkspace(ctx, cfgSet, params.WorkspaceID)
	if err != nil {
		return err
	}
	client := byteplus.NewClient(cfg)
	branchID, err := client.ResolveDefaultBranchID(ctx, workspace.WorkspaceID, params.BranchID)
	if err != nil {
		return err
	}
	result, err := client.DescribeAPIKeys(ctx, byteplus.DescribeAPIKeysParams{
		WorkspaceID: workspace.WorkspaceID,
		BranchID:    branchID,
		Limit:       params.Limit,
		Offset:      params.Offset,
	})
	if err != nil {
		return err
	}
	keys := mapBytePlusAPIKeys(result.APIKeys, params.Reveal)
	switch utils.OutputFormat.Value {
	case utils.OutputPretty:
		table := `|NAME|KEY VALUE|
|-|-|
`
		for _, entry := range keys {
			table += fmt.Sprintf("|`%s`|`%s`|\n", strings.ReplaceAll(entry.Name, "|", "\\|"), entry.Key)
		}
		if err := utils.RenderTable(table); err != nil {
			return err
		}
		pagination.FprintFooter(os.Stderr, "API keys", "", params.Offset, len(keys), result.Total, params.Limit)
		return nil
	case utils.OutputToml, utils.OutputEnv:
		return utils.EncodeOutput(utils.OutputFormat.Value, os.Stdout, toBytePlusEnv(keys))
	}
	return utils.EncodeOutput(utils.OutputFormat.Value, os.Stdout,
		pagination.NewListOutput(keys, params.Offset, len(keys), result.Total, params.Limit))
}

func RunGetApiKeys(ctx context.Context, projectRef string) ([]api.ApiKeyResponse, error) {
	resp, err := utils.GetSupabase().V1GetProjectApiKeysWithResponse(ctx, projectRef, &api.V1GetProjectApiKeysParams{})
	if err != nil {
		return nil, errors.Errorf("failed to get api keys: %w", err)
	} else if resp.JSON200 == nil {
		return nil, errors.Errorf("unexpected get api keys status %d: %s", resp.StatusCode(), string(resp.Body))
	}
	return *resp.JSON200, nil
}

func ToEnv(keys []api.ApiKeyResponse) map[string]string {
	return toEnv(keys, true)
}

func toEnv(keys []api.ApiKeyResponse, reveal bool) map[string]string {
	envs := make(map[string]string, len(keys))
	for _, entry := range keys {
		name := strings.ToUpper(entry.Name)
		key := fmt.Sprintf("SUPABASE_%s_KEY", name)
		envs[key] = utils.NewSecretValue(utils.SecretKindAPIKey, toValue(entry.ApiKey)).Render(reveal)
	}
	return envs
}

type apiKeyOutput struct {
	Name string `json:"name" toml:"name" yaml:"name"`
	Key  string `json:"api_key" toml:"api_key" yaml:"api_key"`
}

func mapAPIKeys(keys []api.ApiKeyResponse, reveal bool) []apiKeyOutput {
	result := make([]apiKeyOutput, 0, len(keys))
	for _, entry := range keys {
		result = append(result, apiKeyOutput{
			Name: entry.Name,
			Key:  utils.NewSecretValue(utils.SecretKindAPIKey, toValue(entry.ApiKey)).Render(reveal),
		})
	}
	return result
}

func toValue(v nullable.Nullable[string]) string {
	if value, err := v.Get(); err == nil {
		return value
	}
	return "******"
}

type byteplusAPIKey struct {
	Name       string `json:"name" toml:"name" yaml:"name"`
	Key        string `json:"api_key" toml:"api_key" yaml:"api_key"`
	Type       string `json:"type" toml:"type" yaml:"type"`
	CreateTime string `json:"created_at" toml:"created_at" yaml:"created_at"`
}

func mapBytePlusAPIKeys(keys []byteplus.APIKey, reveal bool) []byteplusAPIKey {
	result := make([]byteplusAPIKey, 0, len(keys))
	for _, key := range keys {
		name := key.Name
		if name == "" {
			name = byteplusAPIKeyName(key.Type)
		}
		result = append(result, byteplusAPIKey{
			Name:       name,
			Key:        utils.NewSecretValue(utils.SecretKindAPIKey, key.Key).Render(reveal),
			Type:       key.Type,
			CreateTime: key.CreateTime,
		})
	}
	return result
}

func byteplusAPIKeyName(keyType string) string {
	switch keyType {
	case "Public":
		return "anon"
	case "Service":
		return "service_role"
	default:
		return strings.ToLower(keyType)
	}
}

func toBytePlusEnv(keys []byteplusAPIKey) map[string]string {
	envs := make(map[string]string, len(keys))
	for _, entry := range keys {
		name := strings.ToUpper(entry.Name)
		name = strings.ReplaceAll(name, "-", "_")
		name = strings.ReplaceAll(name, " ", "_")
		envs[fmt.Sprintf("SUPABASE_%s_KEY", name)] = entry.Key
	}
	return envs
}

func findSupabaseWorkspace(ctx context.Context, cfgSet byteplus.ConfigSet, workspaceID string) (byteplus.Workspace, byteplus.Config, error) {
	workspace, cfg, _, err := byteplus.FindManageableWorkspace(ctx, cfgSet, workspaceID)
	return workspace, cfg, err
}
