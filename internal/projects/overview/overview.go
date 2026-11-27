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

package overview

import (
	"context"
	"fmt"
	"os"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/byteplus"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils"
	"github.com/go-errors/errors"
)

type RunParams struct {
	ProjectName string
}

// byteplusWorkspaceOverview is keyed by region: the gateway aggregates
// DescribeWorkspaceOverview per engine and the Action takes no region
// argument, so the rows below are the totals for the region the CLI is
// configured against.
type byteplusWorkspaceOverview struct {
	Region         string `json:"region" toml:"region" yaml:"region"`
	EngineType     string `json:"engine_type" toml:"engine_type" yaml:"engine_type"`
	WorkspaceTotal int    `json:"workspace_total" toml:"workspace_total" yaml:"workspace_total"`
	RunningTotal   int    `json:"running_total" toml:"running_total" yaml:"running_total"`
	CreatingTotal  int    `json:"creating_total" toml:"creating_total" yaml:"creating_total"`
	UpdatingTotal  int    `json:"updating_total" toml:"updating_total" yaml:"updating_total"`
	StoppedTotal   int    `json:"stopped_total" toml:"stopped_total" yaml:"stopped_total"`
	SuspendedTotal int    `json:"suspended_total" toml:"suspended_total" yaml:"suspended_total"`
	ClosedTotal    int    `json:"closed_total" toml:"closed_total" yaml:"closed_total"`
	ErrorTotal     int    `json:"error_total" toml:"error_total" yaml:"error_total"`
}

func Run(ctx context.Context, params RunParams) error {
	if err := byteplus.RequireAccessKeysEnv(); err != nil {
		return err
	}
	cfgSet, err := byteplus.LoadConfigSetFromEnv()
	if err != nil {
		return err
	}
	cfg := cfgSet.SiteConfig()
	result, err := byteplus.NewClient(cfg).DescribeWorkspaceOverview(ctx, byteplus.WorkspaceOverviewParams{
		ProjectName: params.ProjectName,
	})
	if err != nil {
		return errors.Errorf("failed to describe workspace overview: %w", err)
	}
	var overviews []byteplusWorkspaceOverview
	for _, overview := range result.Overviews {
		// The gateway groups by engine; keep only the engines this CLI
		// manages, so an unmanaged one (e.g. veDB_MySQL) is not counted.
		if !byteplus.IsManageableEngine(overview.EngineType) {
			continue
		}
		overviews = append(overviews, mapOverview(cfg.Region, overview))
	}
	switch utils.OutputFormat.Value {
	case utils.OutputPretty:
		table := `REGION|ENGINE|WORKSPACES|RUNNING|CREATING|UPDATING|STOPPED|SUSPENDED|CLOSED|ERROR
|-|-|-|-|-|-|-|-|-|-|
`
		for _, overview := range overviews {
			table += fmt.Sprintf(
				"|`%s`|`%s`|`%d`|`%d`|`%d`|`%d`|`%d`|`%d`|`%d`|`%d`|\n",
				overview.Region,
				overview.EngineType,
				overview.WorkspaceTotal,
				overview.RunningTotal,
				overview.CreatingTotal,
				overview.UpdatingTotal,
				overview.StoppedTotal,
				overview.SuspendedTotal,
				overview.ClosedTotal,
				overview.ErrorTotal,
			)
		}
		return utils.RenderTable(table)
	case utils.OutputToml:
		return utils.EncodeOutput(utils.OutputFormat.Value, os.Stdout, struct {
			Overviews []byteplusWorkspaceOverview `toml:"overviews"`
		}{
			Overviews: overviews,
		})
	case utils.OutputEnv:
		return errors.New(utils.ErrEnvNotSupported)
	}
	return utils.EncodeOutput(utils.OutputFormat.Value, os.Stdout, overviews)
}

func mapOverview(region string, overview byteplus.WorkspaceOverview) byteplusWorkspaceOverview {
	return byteplusWorkspaceOverview{
		Region:         region,
		EngineType:     overview.EngineType,
		WorkspaceTotal: overview.WorkspaceTotal,
		RunningTotal:   overview.RunningTotal,
		CreatingTotal:  overview.CreatingTotal,
		UpdatingTotal:  overview.UpdatingTotal,
		StoppedTotal:   overview.StoppedTotal,
		SuspendedTotal: overview.SuspendedTotal,
		ClosedTotal:    overview.ClosedTotal,
		ErrorTotal:     overview.ErrorTotal,
	}
}
