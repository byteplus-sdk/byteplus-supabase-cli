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
	"os"
	"strings"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/byteplus"
	computedescribe "github.com/byteplus-sdk/byteplus-supabase-cli/internal/computes/describe"
	computemanage "github.com/byteplus-sdk/byteplus-supabase-cli/internal/computes/manage"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/resources"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils/flags"
	"github.com/spf13/afero"
	"github.com/spf13/cobra"
	"golang.org/x/term"
)

func newComputesCmd(ctx RuntimeContext) *cobra.Command {
	_ = ctx
	command := &cobra.Command{
		GroupID: groupManagementAPI,
		Use:     "computes",
		Short:   "Manage computes in a Supabase workspace",
		Args:    cobra.NoArgs,
		RunE:    func(cmd *cobra.Command, args []string) error { return cmd.Help() },
	}
	base := CommandSpec{Plane: PlaneControl, Resources: resources.ResourceRequirement{
		Project: resources.Required, Workspace: resources.Required, Branch: resources.Optional,
	}}
	ApplyCommandSpec(command, base.withMutation(MutationReadOnly))
	addSpecCommands(command, []specCommand{
		{newComputesListCmd(computesScope), base.withMutation(MutationReadOnly)},
		{newComputesGetCmd(computesScope), base.withMutation(MutationReadOnly)},
		{newComputesUpdateCmd(computesScope), base.withMutation(MutationWriteCapable).withConfirmation()},
	})
	return command
}

func computesScope(cmd *cobra.Command) (resources.ResourceContext, error) {
	workspaceID, err := cmd.Flags().GetString("workspace-id")
	if err != nil {
		return resources.ResourceContext{}, err
	}
	workspaceID = strings.TrimSpace(workspaceID)
	if workspaceID == "" {
		if err := loadOrPromptBytePlusProjectRef(cmd.Context(), afero.NewOsFs(), "Which workspace do you want to select?"); err != nil {
			return resources.ResourceContext{}, err
		}
		workspaceID = strings.TrimSpace(flags.Target.WorkspaceID)
	} else if err := byteplus.RequireAccessKeysEnv(); err != nil {
		return resources.ResourceContext{}, err
	}
	if workspaceID == "" {
		return resources.ResourceContext{}, utils.NewValidationError("missing required flag: --workspace-id")
	}
	return resources.ResourceContext{ProjectID: strings.TrimSpace(volcProjectName), WorkspaceID: workspaceID}, nil
}

func newComputesListCmd(resolve workspaceResolver) *cobra.Command {
	var branchID, serviceType string
	var limit, offset int
	command := &cobra.Command{Use: "list", Short: "List computes for a branch", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, args []string) error {
		if err := validateBytePlusPageFlags(limit, offset, false); err != nil {
			return err
		}
		target, err := resolve(cmd)
		if err != nil {
			return err
		}
		service, err := normalizeComputeServiceType(serviceType)
		if err != nil {
			return err
		}
		return computedescribe.RunList(cmd.Context(), computedescribe.ListParams{
			WorkspaceID: target.WorkspaceID, BranchID: branchID, ServiceType: service,
			Limit: normalizeBytePlusPageLimit(limit), Offset: offset,
		})
	}}
	command.Flags().StringVar(&flags.Target.WorkspaceID, "workspace-id", "", "Workspace ID. Prompts for one when omitted.")
	markFlagTelemetrySafe(command.Flags().Lookup("workspace-id"))
	command.Flags().StringVar(&branchID, "branch-id", "", "Branch ID to query. Defaults to the workspace default branch.")
	command.Flags().StringVar(&serviceType, "service-type", "", "Optional compute service type filter: Supabase or Database.")
	command.Flags().IntVar(&limit, "limit", byteplusDefaultListLimit, "Maximum number of computes to return.")
	command.Flags().IntVar(&offset, "offset", 0, "Number of computes to skip.")
	return command
}

func newComputesGetCmd(resolve workspaceResolver) *cobra.Command {
	var branchID string
	command := &cobra.Command{Use: "get [compute-id]", Short: "Retrieve details of a compute", Args: cobra.MaximumNArgs(1), RunE: func(cmd *cobra.Command, args []string) error {
		target, err := resolve(cmd)
		if err != nil {
			return err
		}
		computeID := ""
		if len(args) > 0 {
			computeID = strings.TrimSpace(args[0])
		} else {
			if !term.IsTerminal(int(os.Stdin.Fd())) {
				return utils.NewValidationError("missing compute id. Supply computes get [compute-id].")
			}
			computeID, err = computedescribe.PromptComputeID(cmd.Context(), computedescribe.ListParams{WorkspaceID: target.WorkspaceID, BranchID: branchID})
			if err != nil {
				return err
			}
		}
		return computedescribe.RunGet(cmd.Context(), computedescribe.GetParams{WorkspaceID: target.WorkspaceID, BranchID: branchID, ComputeID: computeID})
	}}
	command.Flags().StringVar(&flags.Target.WorkspaceID, "workspace-id", "", "Workspace ID. Prompts for one when omitted.")
	markFlagTelemetrySafe(command.Flags().Lookup("workspace-id"))
	command.Flags().StringVar(&branchID, "branch-id", "", "Branch ID to query. Defaults to the workspace default branch.")
	return command
}

func newComputesUpdateCmd(resolve workspaceResolver) *cobra.Command {
	var branchID, name string
	var minCU, maxCU float64
	command := &cobra.Command{Use: "update [compute-id]", Short: "Update compute name or autoscaling specification", Args: cobra.MaximumNArgs(1), PreRunE: func(cmd *cobra.Command, args []string) error {
		if cmd.Flags().Changed("name") && strings.TrimSpace(name) == "" {
			return utils.NewValidationError("compute name cannot be empty")
		}
		modifySpec := cmd.Flags().Changed("min-cu") || cmd.Flags().Changed("max-cu")
		if !term.IsTerminal(int(os.Stdin.Fd())) {
			if len(args) == 0 {
				return utils.NewValidationError("missing compute id. Supply computes update [compute-id].")
			}
			if strings.TrimSpace(name) == "" && !modifySpec {
				return utils.NewValidationError("supply at least one update: --name, --min-cu, or --max-cu")
			}
			if modifySpec && !cmd.Flags().Changed("min-cu") {
				return utils.NewValidationError("missing required flag: --min-cu")
			}
			if modifySpec && !cmd.Flags().Changed("max-cu") {
				return utils.NewValidationError("missing required flag: --max-cu")
			}
		}
		return nil
	}, RunE: func(cmd *cobra.Command, args []string) error {
		target, err := resolve(cmd)
		if err != nil {
			return err
		}
		computeID := ""
		if len(args) > 0 {
			computeID = strings.TrimSpace(args[0])
		} else {
			computeID, err = computedescribe.PromptComputeID(cmd.Context(), computedescribe.ListParams{WorkspaceID: target.WorkspaceID, BranchID: branchID})
			if err != nil {
				return err
			}
		}
		modifySpec := cmd.Flags().Changed("min-cu") || cmd.Flags().Changed("max-cu") || strings.TrimSpace(name) == ""
		if modifySpec && (!cmd.Flags().Changed("min-cu") || !cmd.Flags().Changed("max-cu")) {
			current, err := computedescribe.GetCompute(cmd.Context(), computedescribe.GetParams{WorkspaceID: target.WorkspaceID, BranchID: branchID, ComputeID: computeID})
			if err != nil {
				return err
			}
			if !cmd.Flags().Changed("min-cu") {
				minCU, err = promptBytePlusFloat64(cmd.Context(), "Enter AutoScalingLimitMinCU", current.AutoScalingLimitMinCU)
				if err != nil {
					return err
				}
			}
			if !cmd.Flags().Changed("max-cu") {
				maxCU, err = promptBytePlusFloat64(cmd.Context(), "Enter AutoScalingLimitMaxCU", current.AutoScalingLimitMaxCU)
				if err != nil {
					return err
				}
			}
		}
		return computemanage.Update(cmd.Context(), computemanage.UpdateParams{WorkspaceID: target.WorkspaceID, BranchID: branchID, ComputeID: computeID, ComputeName: strings.TrimSpace(name), AutoScalingLimitMinCU: minCU, AutoScalingLimitMaxCU: maxCU, ModifySpec: modifySpec})
	}}
	command.Flags().StringVar(&flags.Target.WorkspaceID, "workspace-id", "", "Workspace ID. Prompts for one when omitted.")
	markFlagTelemetrySafe(command.Flags().Lookup("workspace-id"))
	command.Flags().StringVar(&branchID, "branch-id", "", "Branch ID to query. Defaults to the workspace default branch.")
	command.Flags().StringVar(&name, "name", "", "New compute name.")
	command.Flags().Float64Var(&minCU, "min-cu", 0, "Minimum compute CU for autoscaling.")
	command.Flags().Float64Var(&maxCU, "max-cu", 0, "Maximum compute CU for autoscaling.")
	return command
}

func normalizeComputeServiceType(value string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "":
		return "", nil
	case "supabase":
		return byteplus.ServiceTypeSupabase, nil
	case "database":
		return byteplus.ServiceTypeDatabase, nil
	default:
		return "", utils.NewValidationError("invalid --service-type. Expected Supabase or Database.")
	}
}
