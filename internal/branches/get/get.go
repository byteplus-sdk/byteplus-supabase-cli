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

package get

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/byteplus"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/projects/apiKeys"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils/flags"
	"github.com/byteplus-sdk/byteplus-supabase-cli/pkg/api"
	"github.com/byteplus-sdk/byteplus-supabase-cli/pkg/cast"
	"github.com/go-errors/errors"
	"github.com/google/uuid"
	"github.com/jackc/pgconn"
	"github.com/spf13/afero"
)

type RunBytePlusParams struct {
	WorkspaceID string
	BranchID    string
}

func Run(ctx context.Context, branchId string, fsys afero.Fs) error {
	detail, err := getBranchDetail(ctx, branchId)
	if err != nil {
		return err
	}

	if utils.OutputFormat.Value != utils.OutputPretty {
		keys, err := apiKeys.RunGetApiKeys(ctx, detail.Ref)
		if err != nil {
			return err
		}
		pooler, err := utils.GetPoolerConfigPrimary(ctx, detail.Ref)
		if err != nil {
			return err
		}
		envs := toStandardEnvs(detail, pooler, keys)
		return utils.EncodeOutput(utils.OutputFormat.Value, os.Stdout, envs)
	}

	table := `|HOST|PORT|USER|PASSWORD|JWT SECRET|POSTGRES VERSION|STATUS|
|-|-|-|-|-|-|-|
` + fmt.Sprintf(
		"|`%s`|`%d`|`%s`|`%s`|`%s`|`%s`|`%s`|\n",
		detail.DbHost,
		detail.DbPort,
		*detail.DbUser,
		*detail.DbPass,
		*detail.JwtSecret,
		detail.PostgresVersion,
		detail.Status,
	)

	return utils.RenderTable(table)
}

func RunBytePlus(ctx context.Context, params RunBytePlusParams) error {
	cfgSet, err := byteplus.LoadConfigSetFromEnv()
	if err != nil {
		return err
	}
	workspace, cfg, err := findSupabaseWorkspace(ctx, cfgSet, params.WorkspaceID)
	if err != nil {
		return err
	}
	result, err := byteplus.NewClient(cfg).DescribeBranchDetail(ctx, workspace.WorkspaceID, params.BranchID)
	if err != nil {
		return err
	}
	if result.Branch.BranchID == "" {
		return errors.Errorf("branch %s not found", params.BranchID)
	}
	if result.WorkspaceName == "" {
		result.WorkspaceName = workspace.WorkspaceName
	}

	switch utils.OutputFormat.Value {
	case utils.OutputPretty:
		return utils.RenderTable(toBytePlusMarkdown(result))
	case utils.OutputToml:
		return utils.EncodeOutput(utils.OutputFormat.Value, os.Stdout, struct {
			Branch byteplus.BranchDetail `toml:"branch"`
		}{
			Branch: result.Branch,
		})
	case utils.OutputEnv:
		return errors.New(utils.ErrEnvNotSupported)
	}
	return utils.EncodeOutput(utils.OutputFormat.Value, os.Stdout, result)
}

func getBranchDetail(ctx context.Context, branchId string) (api.BranchDetailResponse, error) {
	var result api.BranchDetailResponse
	if err := uuid.Validate(branchId); err != nil && !utils.ProjectRefPattern.Match([]byte(branchId)) {
		resp, err := utils.GetSupabase().V1GetABranchWithResponse(ctx, flags.Target.ProjectID, branchId)
		if err != nil {
			return result, errors.Errorf("failed to find branch: %w", err)
		} else if resp.JSON200 == nil {
			return result, errors.Errorf("unexpected find branch status %d: %s", resp.StatusCode(), string(resp.Body))
		}
		branchId = resp.JSON200.ProjectRef
	}
	resp, err := utils.GetSupabase().V1GetABranchConfigWithResponse(ctx, branchId)
	if err != nil {
		return result, errors.Errorf("failed to get branch: %w", err)
	} else if resp.JSON200 == nil {
		return result, errors.Errorf("unexpected get branch status %d: %s", resp.StatusCode(), string(resp.Body))
	}
	masked := "******"
	if resp.JSON200.DbUser == nil {
		resp.JSON200.DbUser = &masked
	}
	if resp.JSON200.DbPass == nil {
		resp.JSON200.DbPass = &masked
	}
	if resp.JSON200.JwtSecret == nil {
		resp.JSON200.JwtSecret = &masked
	}
	return *resp.JSON200, nil
}

func toStandardEnvs(detail api.BranchDetailResponse, pooler api.SupavisorConfigResponse, keys []api.ApiKeyResponse) map[string]string {
	direct := pgconn.Config{
		Host:     detail.DbHost,
		Port:     cast.UIntToUInt16(cast.IntToUint(detail.DbPort)),
		User:     *detail.DbUser,
		Password: *detail.DbPass,
		Database: "postgres",
	}
	config, err := utils.ParsePoolerURL(pooler.ConnectionString)
	if err != nil {
		fmt.Fprintln(os.Stderr, utils.Yellow("WARNING:"), err)
		config = &direct
	} else {
		config.Password = direct.Password
	}
	envs := apiKeys.ToEnv(keys)
	envs["POSTGRES_URL"] = utils.ToPostgresURL(*config)
	envs["POSTGRES_URL_NON_POOLING"] = utils.ToPostgresURL(direct)
	envs["SUPABASE_URL"] = "https://" + utils.GetSupabaseHost(detail.Ref)
	envs["SUPABASE_JWT_SECRET"] = *detail.JwtSecret
	return envs
}

func toBytePlusMarkdown(result byteplus.DescribeBranchDetailResult) string {
	branch := result.Branch
	var table strings.Builder
	table.WriteString(`|WORKSPACE NAME|WORKSPACE ID|BRANCH ID|NAME|STATUS|DEFAULT|PROTECTED|ARCHIVED|INIT SOURCE|CREATION SOURCE|CREATED AT|UPDATED AT|LAST RESET TIME|
|-|-|-|-|-|-|-|-|-|-|-|-|-|
`)
	fmt.Fprintf(&table, "|`%s`|`%s`|`%s`|`%s`|`%s`|`%t`|`%t`|`%t`|`%s`|`%s`|`%s`|`%s`|`%s`|\n",
		utils.FormatTableValue(result.WorkspaceName),
		utils.FormatTableValue(branch.WorkspaceID),
		utils.FormatTableValue(branch.BranchID),
		utils.FormatTableValue(branch.BranchName),
		utils.FormatTableValue(branch.BranchStatus),
		branch.Default,
		branch.Protected,
		branch.Archived,
		utils.FormatTableValue(branch.InitSource),
		utils.FormatTableValue(branch.CreationSource),
		utils.FormatTableValue(branch.CreateTime),
		utils.FormatTableValue(branch.UpdateTime),
		utils.FormatTableValue(branch.LastResetTime))

	usage := branch.BranchUsage
	table.WriteString(`
|DATA SIZE TOTAL BYTES|DATA SIZE USED BYTES|STORAGE SIZE USED BYTES|FUNCTION CALL NUM|COMPUTE TIME SECONDS|SERVICE TIME SECONDS|LAST RUNNING TIME|STAT TIME|
|-|-|-|-|-|-|-|-|
`)
	fmt.Fprintf(&table, "|`%d`|`%d`|`%d`|`%d`|`%d`|`%d`|`%s`|`%s`|\n",
		usage.DataSizeTotalBytes,
		usage.DataSizeUsedBytes,
		usage.StorageSizeUsedBytes,
		usage.FunctionCallNum,
		usage.ComputeTimeSeconds,
		usage.ServiceTimeSeconds,
		usage.LastRunningTime,
		usage.StatTime)
	return table.String()
}

func findSupabaseWorkspace(ctx context.Context, cfgSet byteplus.ConfigSet, workspaceID string) (byteplus.Workspace, byteplus.Config, error) {
	workspace, cfg, _, err := byteplus.FindManageableWorkspace(ctx, cfgSet, workspaceID)
	return workspace, cfg, err
}
