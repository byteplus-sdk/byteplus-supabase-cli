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
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/byteplus"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/resources"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/seed/buckets"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils/flags"
	"github.com/spf13/afero"
	"github.com/spf13/cobra"
)

func newSeedCmd(ctx RuntimeContext) *cobra.Command {
	_ = ctx
	var (
		seedWorkspaceID     string
		seedBucketsBranchID string
	)
	seedCmd := &cobra.Command{
		GroupID: groupManagementAPI,
		Use:     "seed",
		Short:   "Seed a workspace from " + utils.ConfigPath,
	}

	bucketsCmd := &cobra.Command{
		Use:   "buckets",
		Short: "Seed buckets declared in [storage.buckets]",
		Args:  cobra.NoArgs,
		PreRunE: func(cmd *cobra.Command, args []string) error {
			if seedWorkspaceID != "" {
				return nil
			}
			return preRunBytePlusStorage(cmd, "Which workspace do you want to seed Storage buckets for?")
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			fsys := afero.NewOsFs()
			workspaceID := seedWorkspaceID
			if workspaceID == "" {
				workspaceID = flags.Target.WorkspaceID
			}
			target := resources.ResourceContext{
				WorkspaceID: workspaceID,
				BranchID:    seedBucketsBranchID,
			}
			if err := target.Validate(resources.ResourceRequirement{
				Workspace: resources.Required,
				Branch:    resources.Optional,
			}); err != nil {
				return err
			}
			if err := flags.LoadConfigForWorkspace(fsys, workspaceID); err != nil {
				return err
			}
			cfg, err := byteplus.LoadConfigFromEnv()
			if err != nil {
				return err
			}
			return buckets.RunBytePlus(cmd.Context(), byteplus.NewClient(cfg), workspaceID, seedBucketsBranchID, true, fsys)
		},
	}
	seedFlags := seedCmd.PersistentFlags()
	seedFlags.Bool("linked", true, "Use the linked workspace when --workspace-id is omitted.")
	// BytePlus seed buckets targets remote Storage endpoints only:
	// seedFlags.Bool("local", true, "Seeds the local database.")
	// seedCmd.MarkFlagsMutuallyExclusive("local", "linked")
	seedFlags.StringVar(&seedWorkspaceID, "workspace-id", "", "Workspace ID. Prompts for one when omitted.")
	seedFlags.StringVar(&seedBucketsBranchID, "branch-id", "", "Branch ID. Defaults to the workspace default branch.")
	base := CommandSpec{
		Plane: PlaneData,
		Resources: resources.ResourceRequirement{
			Project:   resources.Required,
			Workspace: resources.Required,
			Branch:    resources.Optional,
		},
	}
	ApplyCommandSpec(seedCmd, base.withMutation(MutationReadOnly))
	ApplyCommandSpec(bucketsCmd, base.withMutation(MutationWriteCapable))
	addSpecCommands(seedCmd, []specCommand{{bucketsCmd, base.withMutation(MutationWriteCapable)}})
	return seedCmd
}
