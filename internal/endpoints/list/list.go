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

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/byteplus"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/engine"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/pagination"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils"
	"github.com/go-errors/errors"
)

type RunBytePlusParams struct {
	WorkspaceID string
	BranchID    string
	Limit       int
	Offset      int
}

func RunBytePlus(ctx context.Context, params RunBytePlusParams) error {
	cfgSet, err := byteplus.LoadConfigSetFromEnv()
	if err != nil {
		return err
	}
	workspace, cfg, err := findWorkspace(ctx, cfgSet, params.WorkspaceID)
	if err != nil {
		return err
	}
	// The endpoint comes from a different API on each engine, so dispatch to the
	// engine's resolver instead of hardcoding the Supabase (kong) one: a
	// PostgreSQL workspace answers from its managed BytePG connection.
	provider, err := engine.For(workspace.EngineType)
	if err != nil {
		return err
	}
	if provider.Endpoint == nil {
		return engine.Unsupported("endpoints list", workspace.EngineType)
	}
	client := byteplus.NewClient(cfg)
	set, err := provider.Endpoint.ResolveEndpoints(ctx, client, engine.WorkspaceRef{
		WorkspaceID: workspace.WorkspaceID,
		BranchID:    params.BranchID,
	})
	if err != nil {
		return err
	}
	total := len(set.Endpoints)
	set.Endpoints = pagination.Slice(set.Endpoints, params.Offset, params.Limit)
	count := len(set.Endpoints)
	switch utils.OutputFormat.Value {
	case utils.OutputPretty:
		if err := utils.RenderTable(toMarkdown(set.Endpoints)); err != nil {
			return err
		}
		pagination.FprintFooter(os.Stderr, "endpoints", "", params.Offset, count, total, params.Limit)
		return nil
	case utils.OutputEnv:
		return errors.New(utils.ErrEnvNotSupported)
	}
	return utils.EncodeOutput(utils.OutputFormat.Value, os.Stdout,
		pagination.NewListOutput(set.Endpoints, params.Offset, count, total, params.Limit))
}

func toMarkdown(endpoints []byteplus.Endpoint) string {
	var table strings.Builder
	table.WriteString(`|ENDPOINT ID|ENDPOINT NAME|ENDPOINT TYPE|ADDRESS TYPE|DOMAIN|PORT|IP|IPV6|
|-|-|-|-|-|-|-|-|
`)
	for _, endpoint := range endpoints {
		if len(endpoint.Addresses) == 0 {
			fmt.Fprintf(&table, "|`%s`|`%s`|`%s`|-|-|-|-|-|\n",
				utils.FormatTableValue(endpoint.EndpointID),
				utils.FormatTableValue(endpoint.EndpointName),
				utils.FormatTableValue(endpoint.EndpointType))
			continue
		}
		for _, address := range endpoint.Addresses {
			fmt.Fprintf(&table, "|`%s`|`%s`|`%s`|`%s`|`%s`|`%d`|`%s`|`%s`|\n",
				utils.FormatTableValue(endpoint.EndpointID),
				utils.FormatTableValue(endpoint.EndpointName),
				utils.FormatTableValue(endpoint.EndpointType),
				utils.FormatTableValue(address.AddressType),
				utils.FormatTableValue(address.AddressDomain),
				address.AddressPort,
				utils.FormatTableValue(address.IPAddress),
				utils.FormatTableValue(address.IPv6Address))
		}
	}
	return table.String()
}

// findWorkspace locates the workspace through the site gateway. The engine gate
// is left to engine.For at the call site, so this returns the workspace of
// whatever engine and the dispatch decides what to do with it.
func findWorkspace(ctx context.Context, cfgSet byteplus.ConfigSet, workspaceID string) (byteplus.Workspace, byteplus.Config, error) {
	workspace, cfg, _, err := byteplus.FindWorkspace(ctx, cfgSet, workspaceID)
	return workspace, cfg, err
}
