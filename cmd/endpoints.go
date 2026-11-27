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
	"strings"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/byteplus"
	endpointlist "github.com/byteplus-sdk/byteplus-supabase-cli/internal/endpoints/list"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/resources"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils/flags"
	"github.com/spf13/afero"
	"github.com/spf13/cobra"
)

func newEndpointsCmd(ctx RuntimeContext) *cobra.Command {
	_ = ctx
	command := &cobra.Command{
		GroupID: groupManagementAPI,
		Use:     "endpoints",
		Short:   "Manage Supabase workspace endpoints",
	}
	base := CommandSpec{
		Plane:    PlaneControl,
		Mutation: MutationReadOnly,
		Resources: resources.ResourceRequirement{
			Project:   resources.Required,
			Workspace: resources.Required,
			Branch:    resources.Optional,
		},
	}
	ApplyCommandSpec(command, base)
	addSpecCommands(command, []specCommand{
		{newEndpointsListCmd(endpointsScope), base},
	})
	return command
}

func endpointsScope(cmd *cobra.Command) (resources.ResourceContext, error) {
	workspaceID, err := cmd.Flags().GetString("workspace-id")
	if err != nil {
		return resources.ResourceContext{}, err
	}
	workspaceID = strings.TrimSpace(workspaceID)
	if workspaceID == "" {
		if err := loadOrPromptBytePlusProjectRef(cmd.Context(), afero.NewOsFs(), "Which workspace do you want to list endpoints for?"); err != nil {
			return resources.ResourceContext{}, err
		}
		workspaceID = strings.TrimSpace(flags.Target.WorkspaceID)
	} else if err := byteplus.RequireAccessKeysEnv(); err != nil {
		return resources.ResourceContext{}, err
	}
	if workspaceID == "" {
		return resources.ResourceContext{}, utils.NewValidationError("missing required flag: --workspace-id")
	}
	return resources.ResourceContext{
		ProjectID:   strings.TrimSpace(volcProjectName),
		WorkspaceID: workspaceID,
	}, nil
}

func newEndpointsListCmd(resolve workspaceResolver) *cobra.Command {
	var branchID string
	var limit, offset int
	command := &cobra.Command{
		Use:   "list",
		Short: "List workspace endpoints and connection addresses",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := validateBytePlusPageFlags(limit, offset, false); err != nil {
				return err
			}
			target, err := resolve(cmd)
			if err != nil {
				return err
			}
			return endpointlist.RunBytePlus(cmd.Context(), endpointlist.RunBytePlusParams{
				WorkspaceID: target.WorkspaceID,
				BranchID:    branchID,
				Limit:       normalizeBytePlusPageLimit(limit),
				Offset:      offset,
			})
		},
	}
	command.Flags().StringVar(&flags.Target.WorkspaceID, "workspace-id", "", "Workspace ID. Prompts for one when omitted.")
	markFlagTelemetrySafe(command.Flags().Lookup("workspace-id"))
	command.Flags().StringVar(&branchID, "branch-id", "", "Branch ID to query. Defaults to the workspace default branch.")
	command.Flags().IntVar(&limit, "limit", byteplusDefaultListLimit, "Maximum number of endpoints to return.")
	command.Flags().IntVar(&offset, "offset", 0, "Number of endpoints to skip.")
	return command
}
