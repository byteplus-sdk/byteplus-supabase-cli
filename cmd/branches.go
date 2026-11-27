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
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/byteplus"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/pagination"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils"
	"github.com/go-errors/errors"
	"golang.org/x/term"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/branches/create"
	branchdelete "github.com/byteplus-sdk/byteplus-supabase-cli/internal/branches/delete"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/branches/get"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/branches/list"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/branches/manage"
	branchupdate "github.com/byteplus-sdk/byteplus-supabase-cli/internal/branches/update"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/resources"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils/flags"
	"github.com/spf13/afero"
	"github.com/spf13/cobra"
)

func newBranchesCmd(ctx RuntimeContext) *cobra.Command {
	_ = ctx
	command := &cobra.Command{
		GroupID: groupManagementAPI,
		Use:     "branches",
		Aliases: []string{"branch"},
		Short:   "Manage Supabase preview branches",
	}
	base := CommandSpec{
		Plane: PlaneControl,
		Resources: resources.ResourceRequirement{
			Project:   resources.Optional,
			Workspace: resources.Required,
		},
	}
	addSpecCommands(command, []specCommand{
		{newBranchesListCmd(branchesScope), base.withMutation(MutationReadOnly)},
		{newBranchesGetCmd(branchesScope), base.withMutation(MutationReadOnly)},
		{newBranchesDefaultCmd(branchesScope), base.withMutation(MutationReadOnly)},
		{newBranchesChildrenCmd(branchesScope), base.withMutation(MutationReadOnly)},
		{newBranchesCreateCmd(branchesScope), base.withMutation(MutationWriteCapable)},
		{newBranchesUpdateCmd(branchesScope), base.withMutation(MutationWriteCapable)},
		{newBranchesDeleteCmd(branchesScope), base.withMutation(MutationDestructive).withConfirmation()},
		{newBranchesRestartCmd(branchesScope), base.withMutation(MutationWriteCapable)},
		{newBranchesSetDefaultCmd(branchesScope), base.withMutation(MutationWriteCapable)},
		{newBranchesRestoreWindowCmd(branchesScope), base.withMutation(MutationReadOnly)},
		{newBranchesRestorableCmd(branchesScope), base.withMutation(MutationReadOnly)},
		{newBranchesRestoreCmd(branchesScope), base.withMutation(MutationWriteCapable)},
		{newBranchesStudioLoginCmd(branchesScope), base.withMutation(MutationWriteCapable)},
	})
	return command
}

type workspaceResolver func(*cobra.Command) (resources.ResourceContext, error)

func branchesScope(cmd *cobra.Command) (resources.ResourceContext, error) {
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

func resolveBranchID(cmd *cobra.Command, workspaceID string, value *string) error {
	if strings.TrimSpace(*value) != "" {
		*value = strings.TrimSpace(*value)
		return nil
	}
	selected, err := promptBytePlusBranchID(cmd.Context(), workspaceID)
	if err != nil {
		return err
	}
	*value = selected
	return nil
}

func newBranchesCreateCmd(resolve workspaceResolver) *cobra.Command {
	var name, parentID, parentTime string
	command := &cobra.Command{
		Use:   "create [name]",
		Short: "Create a preview branch",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			target, err := resolve(cmd)
			if err != nil {
				return err
			}
			if len(args) > 0 {
				name = strings.TrimSpace(args[0])
			} else {
				var err error
				name, err = promptBytePlusBranchName(cmd.Context())
				if err != nil {
					return err
				}
			}
			if name == "" {
				return utils.NewValidationError("branch name cannot be empty")
			}
			parentID = strings.TrimSpace(parentID)
			parentTime = strings.TrimSpace(parentTime)
			if parentTime != "" {
				if _, err := time.Parse(time.RFC3339, parentTime); err != nil {
					return utils.ValidationErrorf("invalid --parent-time %q, expected RFC3339 format like 2026-05-20T10:00:00Z", parentTime)
				}
			}
			return create.RunBytePlus(cmd.Context(), create.RunBytePlusParams{
				WorkspaceID: target.WorkspaceID,
				Name:        name,
				ParentID:    parentID,
				ParentTime:  parentTime,
			})
		},
	}
	command.Flags().StringVar(&parentID, "parent-id", "", "Parent branch ID to create from. Defaults to the workspace default branch.")
	command.Flags().StringVar(&parentTime, "parent-time", "", "Parent branch restore time in RFC3339 format.")
	return command
}

func newBranchesListCmd(resolve workspaceResolver) *cobra.Command {
	var search, parentID string
	var limit, offset int
	command := &cobra.Command{
		Use:   "list",
		Short: "List preview branches",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := validateBytePlusPageFlags(limit, offset, false); err != nil {
				return err
			}
			target, err := resolve(cmd)
			if err != nil {
				return err
			}
			return list.RunBytePlus(cmd.Context(), list.RunBytePlusParams{
				WorkspaceID: target.WorkspaceID,
				Search:      search,
				ParentID:    parentID,
				Limit:       normalizeBytePlusPageLimit(limit),
				Offset:      offset,
			})
		},
	}
	command.Flags().StringVar(&search, "search", "", "Search branches by keyword.")
	command.Flags().StringVar(&parentID, "parent-id", "", "List direct child branches of the specified parent branch ID.")
	command.Flags().IntVar(&limit, "limit", byteplusDefaultListLimit, "Maximum number of branches to return (0-100; 0 means 100).")
	command.Flags().IntVar(&offset, "offset", 0, "Number of branches to skip before returning results.")
	return command
}

func newBranchesChildrenCmd(resolve workspaceResolver) *cobra.Command {
	var parentID string
	var limit, offset int
	command := &cobra.Command{
		Use:   "children",
		Short: "List child branches of a parent branch",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if strings.TrimSpace(parentID) == "" {
				return utils.NewValidationError("--parent-branch-id is required")
			}
			if err := validateBytePlusPageFlags(limit, offset, false); err != nil {
				return err
			}
			target, err := resolve(cmd)
			if err != nil {
				return err
			}
			return list.RunBytePlus(cmd.Context(), list.RunBytePlusParams{
				WorkspaceID: target.WorkspaceID,
				ParentID:    strings.TrimSpace(parentID),
				Limit:       normalizeBytePlusPageLimit(limit),
				Offset:      offset,
			})
		},
	}
	command.Flags().StringVar(&parentID, "parent-branch-id", "", "Parent branch ID (required).")
	command.Flags().StringVar(&parentID, "parent-id", "", "Deprecated alias for --parent-branch-id.")
	_ = command.Flags().MarkHidden("parent-id")
	command.Flags().IntVar(&limit, "limit", byteplusDefaultListLimit, "Maximum number of branches to return.")
	command.Flags().IntVar(&offset, "offset", 0, "Number of branches to skip.")
	return command
}

func newBranchesGetCmd(resolve workspaceResolver) *cobra.Command {
	var branchID string
	command := &cobra.Command{
		Use:   "get",
		Short: "Retrieve details of a preview branch",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			target, err := resolve(cmd)
			if err != nil {
				return err
			}
			if err := resolveBranchID(cmd, target.WorkspaceID, &branchID); err != nil {
				return err
			}
			return get.RunBytePlus(cmd.Context(), get.RunBytePlusParams{
				WorkspaceID: target.WorkspaceID,
				BranchID:    branchID,
			})
		},
	}
	command.Flags().StringVar(&branchID, "branch-id", "", "Branch ID. Prompts for one when omitted.")
	return command
}

func newBranchesUpdateCmd(resolve workspaceResolver) *cobra.Command {
	var branchID, name string
	command := &cobra.Command{
		Use:   "update",
		Short: "Update a preview branch",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			target, err := resolve(cmd)
			if err != nil {
				return err
			}
			if err := resolveBranchID(cmd, target.WorkspaceID, &branchID); err != nil {
				return err
			}
			var updatedName *string
			if cmd.Flags().Changed("name") {
				name = strings.TrimSpace(name)
				if name == "" {
					return utils.NewValidationError("branch name cannot be empty")
				}
				updatedName = &name
			} else if err := promptBytePlusBranchUpdateName(cmd.Context(), &updatedName); err != nil {
				return err
			}
			return branchupdate.RunBytePlus(cmd.Context(), branchupdate.RunBytePlusParams{
				WorkspaceID: target.WorkspaceID,
				BranchID:    branchID,
				Name:        updatedName,
			})
		},
	}
	command.Flags().StringVar(&branchID, "branch-id", "", "Branch ID. Prompts for one when omitted.")
	command.Flags().StringVar(&name, "name", "", "Rename the preview branch.")
	return command
}

func newBranchesDeleteCmd(resolve workspaceResolver) *cobra.Command {
	var branchID string
	command := &cobra.Command{
		Use:   "delete",
		Short: "Delete a preview branch",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			target, err := resolve(cmd)
			if err != nil {
				return err
			}
			if err := resolveBranchID(cmd, target.WorkspaceID, &branchID); err != nil {
				return err
			}
			return branchdelete.RunBytePlus(cmd.Context(), branchdelete.RunBytePlusParams{
				WorkspaceID: target.WorkspaceID,
				BranchID:    branchID,
			})
		},
	}
	command.Flags().StringVar(&branchID, "branch-id", "", "Branch ID. Prompts for one when omitted.")
	return command
}

func newBranchesDefaultCmd(resolve workspaceResolver) *cobra.Command {
	return &cobra.Command{
		Use:   "get-default",
		Short: "Retrieve the default preview branch",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			target, err := resolve(cmd)
			if err != nil {
				return err
			}
			return manage.RunGetDefault(cmd.Context(), manage.GetDefaultParams{WorkspaceID: target.WorkspaceID})
		},
	}
}

func newBranchesSetDefaultCmd(resolve workspaceResolver) *cobra.Command {
	var branchID string
	command := &cobra.Command{
		Use:   "set-default",
		Short: "Set a workspace's remote default branch",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			target, err := resolve(cmd)
			if err != nil {
				return err
			}
			if err := resolveBranchID(cmd, target.WorkspaceID, &branchID); err != nil {
				return err
			}
			return manage.RunSetDefault(cmd.Context(), manage.BranchActionParams{WorkspaceID: target.WorkspaceID, BranchID: branchID})
		},
	}
	command.Flags().StringVar(&branchID, "branch-id", "", "Branch ID. Prompts for one when omitted.")
	return command
}

func newBranchesRestartCmd(resolve workspaceResolver) *cobra.Command {
	var branchID string
	command := &cobra.Command{
		Use:   "restart",
		Short: "Restart a preview branch",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			target, err := resolve(cmd)
			if err != nil {
				return err
			}
			if err := resolveBranchID(cmd, target.WorkspaceID, &branchID); err != nil {
				return err
			}
			return manage.RunRestart(cmd.Context(), manage.BranchActionParams{WorkspaceID: target.WorkspaceID, BranchID: branchID})
		},
	}
	command.Flags().StringVar(&branchID, "branch-id", "", "Branch ID. Prompts for one when omitted.")
	return command
}

func newBranchesRestoreWindowCmd(resolve workspaceResolver) *cobra.Command {
	var branchID string
	command := &cobra.Command{
		Use:   "restore-window",
		Short: "Retrieve the restore window of a preview branch",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			target, err := resolve(cmd)
			if err != nil {
				return err
			}
			if err := resolveBranchID(cmd, target.WorkspaceID, &branchID); err != nil {
				return err
			}
			return manage.RunRestoreWindow(cmd.Context(), manage.BranchActionParams{WorkspaceID: target.WorkspaceID, BranchID: branchID})
		},
	}
	command.Flags().StringVar(&branchID, "branch-id", "", "Branch ID. Prompts for one when omitted.")
	return command
}

func newBranchesRestorableCmd(resolve workspaceResolver) *cobra.Command {
	var restoreTime, search string
	var limit, offset int
	command := &cobra.Command{
		Use:   "restorable",
		Short: "List branches restorable at a target time",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := validateBytePlusPageFlags(limit, offset, false); err != nil {
				return err
			}
			target, err := resolve(cmd)
			if err != nil {
				return err
			}
			if err := ensureBytePlusRestoreTime(cmd.Context(), &restoreTime); err != nil {
				return err
			}
			return manage.RunRestorable(cmd.Context(), manage.BranchActionParams{
				WorkspaceID: target.WorkspaceID,
				RestoreTime: restoreTime,
				Search:      search,
				Limit:       normalizeBytePlusPageLimit(limit),
				Offset:      offset,
			})
		},
	}
	command.Flags().StringVar(&restoreTime, "restore-time", "", "Target restore time in RFC3339 format.")
	command.Flags().StringVar(&search, "search", "", "Search restorable branches by branch ID or name prefix.")
	command.Flags().IntVar(&limit, "limit", byteplusDefaultListLimit, "Maximum number of restorable branches to return.")
	command.Flags().IntVar(&offset, "offset", 0, "Number of restorable branches to skip.")
	return command
}

func newBranchesRestoreCmd(resolve workspaceResolver) *cobra.Command {
	var branchID, restoreTime, sourceBranchID string
	command := &cobra.Command{
		Use:   "restore",
		Short: "Restore a preview branch to a target time",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			target, err := resolve(cmd)
			if err != nil {
				return err
			}
			if err := resolveBranchID(cmd, target.WorkspaceID, &branchID); err != nil {
				return err
			}
			if err := ensureBytePlusRestoreTime(cmd.Context(), &restoreTime); err != nil {
				return err
			}
			return manage.RunRestore(cmd.Context(), manage.BranchActionParams{
				WorkspaceID:    target.WorkspaceID,
				BranchID:       branchID,
				RestoreTime:    restoreTime,
				SourceBranchID: strings.TrimSpace(sourceBranchID),
			})
		},
	}
	command.Flags().StringVar(&branchID, "branch-id", "", "Branch ID. Prompts for one when omitted.")
	command.Flags().StringVar(&restoreTime, "restore-time", "", "Target restore time in RFC3339 format.")
	command.Flags().StringVar(&sourceBranchID, "source-branch-id", "", "Source branch ID to restore from. Defaults to the target branch.")
	return command
}

func newBranchesStudioLoginCmd(resolve workspaceResolver) *cobra.Command {
	var branchID, username, password string
	command := &cobra.Command{
		Use:   "update-studio-login",
		Short: "Update Studio login credentials for a branch",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			target, err := resolve(cmd)
			if err != nil {
				return err
			}
			if err := resolveBranchID(cmd, target.WorkspaceID, &branchID); err != nil {
				return err
			}
			username, err := ensureStudioUsername(cmd.Context(), username)
			if err != nil {
				return err
			}
			password, err := ensureStudioPassword(password)
			if err != nil {
				return err
			}
			return manage.RunUpdateStudioLogin(cmd.Context(), manage.UpdateStudioLoginParams{
				WorkspaceID: target.WorkspaceID,
				BranchID:    branchID,
				Username:    username,
				Password:    password,
			})
		},
	}
	command.Flags().StringVar(&branchID, "branch-id", "", "Branch ID. Prompts for one when omitted.")
	command.Flags().StringVar(&username, "username", "", "Studio login username.")
	command.Flags().StringVar(&password, "password", "", "Studio login password.")
	return command
}

// Copyright (c) 2021 Supabase, Inc. and contributors//
// This file has been modified by BytePlus Pte. Ltd.
//
// Original file was released under MIT License, with the full license text
// available at https://github.com/supabase/cli/blob/main/LICENSE.
//
// This modified file is released under the same license.

func promptBytePlusBranchName(ctx context.Context) (string, error) {
	console := utils.NewConsole()
	if !console.IsTTY {
		return "", errors.New("missing branch name. Supply branches create [name].")
	}
	name, err := console.PromptText(ctx, "Enter branch name: ")
	if err != nil {
		return "", err
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return "", utils.NewValidationError("branch name cannot be empty")
	}
	return name, nil
}

func promptBytePlusBranchID(ctx context.Context, workspaceID string) (string, error) {
	if !term.IsTerminal(int(os.Stdin.Fd())) {
		return "", utils.NewValidationError("missing branch id. Supply the branch ID argument.")
	}
	cfgSet, err := byteplus.LoadConfigSetFromEnv()
	if err != nil {
		return "", err
	}
	// A workspace lives in exactly one place, so its branches come from one
	// site-wide call. Listing them once per region offered every branch as many
	// times as the site has regions, since those regions share a gateway.
	client := byteplus.NewClient(cfgSet.SiteConfig())
	choice, err := utils.PromptPaged(
		ctx,
		func(offset int) (utils.PagedPage, error) {
			result, err := client.DescribeBranches(ctx, byteplus.DescribeBranchesParams{
				Limit:       pagination.InteractiveLimit,
				Offset:      offset,
				WorkspaceID: workspaceID,
			})
			if err != nil {
				return utils.PagedPage{}, errors.Errorf("failed to list branches for workspace %s: %w", workspaceID, err)
			}
			items := make([]utils.PromptItem, 0, len(result.Branches))
			for _, branch := range result.Branches {
				items = append(items, utils.PromptItem{
					Summary: branch.BranchID,
					Details: "name: " + branch.BranchName + ", status: " + branch.BranchStatus,
				})
			}
			if len(items) == 0 && offset == 0 {
				return utils.PagedPage{}, errors.New("no branches found")
			}
			return utils.PagedPage{Items: items, Count: len(result.Branches), Total: result.Total}, nil
		},
		func(offset, pageEnd, total int) string {
			return fmt.Sprintf("Select a branch (showing %d-%d of %d):", offset+1, pageEnd, total)
		},
	)
	if err != nil {
		return "", err
	}
	fmt.Fprintln(os.Stderr, "Selected branch ID:", choice.Summary)
	return choice.Summary, nil
}

func promptBytePlusBranchUpdateName(ctx context.Context, name **string) error {
	console := utils.NewConsole()
	if !console.IsTTY {
		return utils.NewValidationError("nothing to update. Supply --name.")
	}
	input, err := console.PromptText(ctx, "Enter new branch name: ")
	if err != nil {
		return err
	}
	if input = strings.TrimSpace(input); input != "" {
		*name = &input
		return nil
	}
	return utils.NewValidationError("branch name cannot be empty")
}

func ensureBytePlusRestoreTime(ctx context.Context, value *string) error {
	*value = strings.TrimSpace(*value)
	if *value == "" {
		console := utils.NewConsole()
		if !console.IsTTY {
			return utils.NewValidationError("missing restore time. Supply --restore-time in RFC3339 format.")
		}
		input, err := console.PromptText(ctx, "Enter restore time in RFC3339 format: ")
		if err != nil {
			return err
		}
		*value = strings.TrimSpace(input)
	}
	if *value == "" {
		return utils.NewValidationError("restore time cannot be empty")
	}
	if _, err := time.Parse(time.RFC3339, *value); err != nil {
		return utils.ValidationErrorf("invalid --restore-time %q, expected RFC3339 format like 2026-05-20T10:00:00Z", *value)
	}
	return nil
}

func ensureStudioUsername(ctx context.Context, value string) (string, error) {
	value = strings.TrimSpace(value)
	if value != "" {
		return value, nil
	}
	console := utils.NewConsole()
	if !console.IsTTY {
		return "", errors.New("missing required flag: --username")
	}
	value, err := console.PromptText(ctx, "Enter Studio username: ")
	if err != nil {
		return "", err
	}
	value = strings.TrimSpace(value)
	if value == "" {
		return "", errors.New("Studio username cannot be empty")
	}
	return value, nil
}

func ensureStudioPassword(value string) (string, error) {
	if value != "" {
		return value, nil
	}
	if !term.IsTerminal(int(os.Stdin.Fd())) {
		return "", errors.New("missing required flag: --password")
	}
	fmt.Fprint(os.Stderr, "Enter new Studio password: ")
	password, err := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Fprintln(os.Stderr)
	if err != nil {
		return "", errors.Errorf("failed to read Studio password: %w", err)
	}
	fmt.Fprint(os.Stderr, "Confirm new Studio password: ")
	confirmation, err := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Fprintln(os.Stderr)
	if err != nil {
		return "", errors.Errorf("failed to read Studio password confirmation: %w", err)
	}
	if len(password) == 0 {
		return "", errors.New("Studio password cannot be empty")
	}
	if string(password) != string(confirmation) {
		return "", errors.New("Studio passwords do not match")
	}
	return string(password), nil
}
