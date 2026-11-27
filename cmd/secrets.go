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

package cmd

import (
	"strings"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/byteplus"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/resources"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/secrets/list"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/secrets/set"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/secrets/unset"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils/flags"
	"github.com/spf13/afero"
	"github.com/spf13/cobra"
)

func newSecretsCmd(ctx RuntimeContext) *cobra.Command {
	_ = ctx
	command := &cobra.Command{GroupID: groupManagementAPI, Use: "secrets", Short: "Manage Supabase secrets"}
	base := CommandSpec{Plane: PlaneData, Resources: resources.ResourceRequirement{Project: resources.Required, Workspace: resources.Required, Branch: resources.Optional}}
	ApplyCommandSpec(command, base.withMutation(MutationReadOnly))
	addSpecCommands(command, []specCommand{
		{newSecretsListCmd(secretsScope), base.withMutation(MutationReadOnly)},
		{newSecretsSetCmd(secretsScope), base.withMutation(MutationReversible).withConfirmation()},
		{newSecretsUnsetCmd(secretsScope), base.withMutation(MutationWriteCapable).withConfirmation()},
	})
	return command
}

func secretsScope(cmd *cobra.Command) (resources.ResourceContext, error) {
	linked := cmd.Flags().Changed("linked")
	workspaceChanged := cmd.Flags().Changed("workspace-id")
	if linked && workspaceChanged {
		return resources.ResourceContext{}, utils.NewValidationError("--linked cannot be combined with --workspace-id")
	}
	workspaceID, err := cmd.Flags().GetString("workspace-id")
	if err != nil {
		return resources.ResourceContext{}, err
	}
	workspaceID = strings.TrimSpace(workspaceID)
	if err := loadOrPromptBytePlusProjectRef(cmd.Context(), afero.NewOsFs(), "Which workspace do you want to select?"); err != nil {
		return resources.ResourceContext{}, err
	}
	if workspaceID == "" {
		workspaceID = strings.TrimSpace(flags.Target.WorkspaceID)
	}
	if workspaceID == "" {
		return resources.ResourceContext{}, utils.NewValidationError("missing required flag: --workspace-id")
	}
	return resources.ResourceContext{ProjectID: strings.TrimSpace(volcProjectName), WorkspaceID: workspaceID}, nil
}

func newSecretsListCmd(resolve workspaceResolver) *cobra.Command {
	var branchID string
	var limit, offset int
	command := &cobra.Command{Use: "list", Short: "List secrets on Supabase", Long: "List secrets in the selected workspace.", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, args []string) error {
		if err := validateBytePlusPageFlags(limit, offset, false); err != nil {
			return err
		}
		target, err := resolve(cmd)
		if err != nil {
			return err
		}
		cfg, err := byteplus.LoadConfigFromEnv()
		if err != nil {
			return err
		}
		return list.RunBytePlus(cmd.Context(), byteplus.NewClient(cfg), target.WorkspaceID, branchID, normalizeBytePlusPageLimit(limit), offset)
	}}
	addSecretsTargetFlags(command)
	command.Flags().StringVar(&branchID, "branch-id", "", "Branch ID. Defaults to the workspace default branch.")
	command.Flags().IntVar(&limit, "limit", byteplusDefaultListLimit, "Maximum number of secrets to return.")
	command.Flags().IntVar(&offset, "offset", 0, "Number of secrets to skip.")
	return command
}

func newSecretsSetCmd(resolve workspaceResolver) *cobra.Command {
	var branchID, envFilePath string
	command := &cobra.Command{Use: "set <NAME=VALUE> ...", Short: "Set a secret(s) on Supabase", Long: "Set a secret(s) to the linked workspace.", Args: cobra.MinimumNArgs(1), RunE: func(cmd *cobra.Command, args []string) error {
		target, err := resolve(cmd)
		if err != nil {
			return err
		}
		cfg, err := byteplus.LoadConfigFromEnv()
		if err != nil {
			return err
		}
		return set.RunBytePlus(cmd.Context(), byteplus.NewClient(cfg), target.WorkspaceID, branchID, envFilePath, args, afero.NewOsFs())
	}}
	addSecretsTargetFlags(command)
	command.Flags().StringVar(&branchID, "branch-id", "", "Branch ID. Defaults to the workspace default branch.")
	command.Flags().StringVar(&envFilePath, "env-file", "", "Read secrets from a .env file.")
	return command
}

func newSecretsUnsetCmd(resolve workspaceResolver) *cobra.Command {
	var branchID string
	command := &cobra.Command{Use: "unset [NAME] ...", Short: "Unset a secret(s) on Supabase", Long: "Unset a secret(s) from the linked workspace.", Args: cobra.MinimumNArgs(1), RunE: func(cmd *cobra.Command, args []string) error {
		target, err := resolve(cmd)
		if err != nil {
			return err
		}
		cfg, err := byteplus.LoadConfigFromEnv()
		if err != nil {
			return err
		}
		return unset.RunBytePlus(cmd.Context(), byteplus.NewClient(cfg), target.WorkspaceID, branchID, args)
	}}
	addSecretsTargetFlags(command)
	command.Flags().StringVar(&branchID, "branch-id", "", "Branch ID. Defaults to the workspace default branch.")
	return command
}

func addSecretsTargetFlags(command *cobra.Command) {
	command.Flags().Bool("linked", true, "Use the linked workspace when --workspace-id is omitted.")
	command.Flags().StringVar(&flags.Target.WorkspaceID, "workspace-id", "", "Workspace ID. Prompts for one when omitted.")
	markFlagTelemetrySafe(command.Flags().Lookup("workspace-id"))
}
