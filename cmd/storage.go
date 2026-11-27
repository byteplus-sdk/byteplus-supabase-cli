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
	storagebuckets "github.com/byteplus-sdk/byteplus-supabase-cli/internal/storage/buckets"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/storage/client"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/storage/cp"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/storage/ls"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/storage/mv"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/storage/rm"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils/flags"
	"github.com/byteplus-sdk/byteplus-supabase-cli/pkg/storage"
	"github.com/spf13/afero"
	"github.com/spf13/cobra"
)

func newStorageCmd(ctx RuntimeContext) *cobra.Command {
	_ = ctx
	command := &cobra.Command{GroupID: groupManagementAPI, Use: "storage", Short: "Manage Supabase Storage objects"}
	base := CommandSpec{Plane: PlaneData, Resources: resources.ResourceRequirement{Project: resources.Required, Workspace: resources.Required, Branch: resources.Optional}}
	ApplyCommandSpec(command, base.withMutation(MutationReadOnly))
	addSpecCommands(command, []specCommand{
		{newStorageListCmd(storageScope), base.withMutation(MutationReadOnly)},
		{newStorageCopyCmd(storageScope), base.withMutation(MutationReversible).withConfirmation()},
		{newStorageMoveCmd(storageScope), base.withMutation(MutationReversible).withConfirmation()},
		{newStorageRemoveCmd(storageScope), base.withMutation(MutationWriteCapable).withConfirmation()},
		{newStorageBucketsCmd(storageScope), base.withMutation(MutationWriteCapable).withConfirmation()},
	})
	return command
}

func storageScope(cmd *cobra.Command) (resources.ResourceContext, error) {
	workspaceID, err := cmd.Flags().GetString("workspace-id")
	if err != nil {
		return resources.ResourceContext{}, err
	}
	if err := loadOrPromptBytePlusProjectRef(cmd.Context(), afero.NewOsFs(), "Which workspace do you want to select?"); err != nil {
		return resources.ResourceContext{}, err
	}
	if strings.TrimSpace(workspaceID) == "" {
		workspaceID = flags.Target.WorkspaceID
	}
	if strings.TrimSpace(workspaceID) == "" {
		return resources.ResourceContext{}, utils.NewValidationError("missing required flag: --workspace-id")
	}
	branchID, _ := cmd.Flags().GetString("branch-id")
	return resources.ResourceContext{ProjectID: strings.TrimSpace(volcProjectName), WorkspaceID: strings.TrimSpace(workspaceID), BranchID: strings.TrimSpace(branchID)}, nil
}

func storageTargetFlags(command *cobra.Command) {
	command.Flags().Bool("linked", true, "Use the linked workspace when --workspace-id is omitted.")
	command.Flags().StringVar(&flags.Target.WorkspaceID, "workspace-id", "", "Workspace ID. Prompts for one when omitted.")
	command.Flags().StringVar(&flags.Target.BranchID, "branch-id", "", "Branch ID. Defaults to the workspace default branch.")
	markFlagTelemetrySafe(command.Flags().Lookup("workspace-id"))
}

func newStorageListCmd(resolve workspaceResolver) *cobra.Command {
	var recursive bool
	var limit, offset int
	command := &cobra.Command{Use: "ls [path]", Short: "List objects by path prefix", Args: cobra.MaximumNArgs(1), RunE: func(cmd *cobra.Command, args []string) error {
		if recursive {
			return utils.NewValidationError("--recursive is not supported by bounded list output; list one page at a time with --limit and --offset")
		}
		if err := validateBytePlusPageFlags(limit, offset, false); err != nil {
			return err
		}
		target, err := resolve(cmd)
		if err != nil {
			return err
		}
		path := client.STORAGE_SCHEME + ":///"
		if len(args) > 0 {
			path = args[0]
		}
		cfg, err := byteplus.LoadConfigFromEnv()
		if err != nil {
			return err
		}
		return ls.RunBytePlus(cmd.Context(), byteplus.NewClient(cfg), target.WorkspaceID, target.BranchID, path, false, afero.NewOsFs(), normalizeBytePlusPageLimit(limit), offset)
	}}
	storageTargetFlags(command)
	command.Flags().BoolVarP(&recursive, "recursive", "r", false, "Recursively list a directory.")
	command.Flags().IntVar(&limit, "limit", byteplusDefaultListLimit, "Maximum number of objects to return.")
	command.Flags().IntVar(&offset, "offset", 0, "Number of objects to skip.")
	return command
}
func newStorageCopyCmd(resolve workspaceResolver) *cobra.Command {
	var recursive bool
	var options storage.FileOptions
	var maxJobs uint
	command := &cobra.Command{Use: "cp <src> <dst>", Short: "Copy objects from src to dst path", Args: cobra.ExactArgs(2), RunE: func(cmd *cobra.Command, args []string) error {
		target, err := resolve(cmd)
		if err != nil {
			return err
		}
		cfg, err := byteplus.LoadConfigFromEnv()
		if err != nil {
			return err
		}
		opts := func(fo *storage.FileOptions) {
			fo.CacheControl = options.CacheControl
			fo.ContentType = options.ContentType
		}
		return cp.RunBytePlus(cmd.Context(), byteplus.NewClient(cfg), target.WorkspaceID, target.BranchID, args[0], args[1], recursive, maxJobs, afero.NewOsFs(), opts)
	}}
	storageTargetFlags(command)
	command.Flags().BoolVarP(&recursive, "recursive", "r", false, "Recursively copy a directory.")
	command.Flags().StringVar(&options.CacheControl, "cache-control", "max-age=3600", "Custom Cache-Control header for HTTP upload.")
	command.Flags().StringVar(&options.ContentType, "content-type", "", "Custom Content-Type header for HTTP upload.")
	command.Flags().UintVarP(&maxJobs, "jobs", "j", 1, "Maximum number of parallel jobs.")
	return command
}
func newStorageMoveCmd(resolve workspaceResolver) *cobra.Command {
	var recursive bool
	command := &cobra.Command{Use: "mv <src> <dst>", Short: "Move objects from src to dst path", Args: cobra.ExactArgs(2), RunE: func(cmd *cobra.Command, args []string) error {
		target, err := resolve(cmd)
		if err != nil {
			return err
		}
		cfg, err := byteplus.LoadConfigFromEnv()
		if err != nil {
			return err
		}
		return mv.RunBytePlus(cmd.Context(), byteplus.NewClient(cfg), target.WorkspaceID, target.BranchID, args[0], args[1], recursive, afero.NewOsFs())
	}}
	storageTargetFlags(command)
	command.Flags().BoolVarP(&recursive, "recursive", "r", false, "Recursively move a directory.")
	return command
}
func newStorageRemoveCmd(resolve workspaceResolver) *cobra.Command {
	var recursive bool
	command := &cobra.Command{Use: "rm <file> ...", Short: "Remove objects by file path", RunE: func(cmd *cobra.Command, args []string) error {
		target, err := resolve(cmd)
		if err != nil {
			return err
		}
		cfg, err := byteplus.LoadConfigFromEnv()
		if err != nil {
			return err
		}
		return rm.RunBytePlus(cmd.Context(), byteplus.NewClient(cfg), target.WorkspaceID, target.BranchID, args, recursive, afero.NewOsFs())
	}}
	storageTargetFlags(command)
	command.Flags().BoolVarP(&recursive, "recursive", "r", false, "Recursively remove a directory.")
	return command
}
func newStorageBucketsCmd(resolve workspaceResolver) *cobra.Command {
	command := &cobra.Command{Use: "buckets", Short: "Manage Storage buckets"}
	base := CommandSpec{Plane: PlaneData, Resources: resources.ResourceRequirement{Project: resources.Required, Workspace: resources.Required, Branch: resources.Optional}}
	ApplyCommandSpec(command, base.withMutation(MutationWriteCapable).withConfirmation())
	addSpecCommands(command, []specCommand{{newStorageBucketsListCmd(resolve), base.withMutation(MutationReadOnly)}, {newStorageBucketsGetCmd(resolve), base.withMutation(MutationReadOnly)}, {newStorageBucketsCreateCmd(resolve), base.withMutation(MutationReversible).withConfirmation()}, {newStorageBucketsUpdateCmd(resolve), base.withMutation(MutationReversible).withConfirmation()}, {newStorageBucketsDeleteCmd(resolve), base.withMutation(MutationDestructive).withConfirmation()}})
	return command
}
func newStorageBucketsListCmd(resolve workspaceResolver) *cobra.Command {
	var limit, offset int
	command := newStorageBucketLeaf("list", "List Storage buckets", cobra.NoArgs, resolve, func(cmd *cobra.Command, args []string, target resources.ResourceContext, api *byteplus.Client) error {
		if err := validateBytePlusPageFlags(limit, offset, false); err != nil {
			return err
		}
		return storagebuckets.List(cmd.Context(), api, target.WorkspaceID, target.BranchID, normalizeBytePlusPageLimit(limit), offset)
	})
	command.Flags().IntVar(&limit, "limit", byteplusDefaultListLimit, "Maximum number of buckets to return.")
	command.Flags().IntVar(&offset, "offset", 0, "Number of buckets to skip.")
	return command
}
func newStorageBucketsGetCmd(resolve workspaceResolver) *cobra.Command {
	return newStorageBucketLeaf("get <bucket-id>", "Retrieve Storage bucket details", cobra.ExactArgs(1), resolve, func(cmd *cobra.Command, args []string, target resources.ResourceContext, api *byteplus.Client) error {
		return storagebuckets.Get(cmd.Context(), api, target.WorkspaceID, target.BranchID, args[0])
	})
}
func newStorageBucketsCreateCmd(resolve workspaceResolver) *cobra.Command {
	var public bool
	var limit int64
	var mime []string
	c := newStorageBucketLeaf("create <bucket-id>", "Create a Storage bucket", cobra.ExactArgs(1), resolve, func(cmd *cobra.Command, args []string, target resources.ResourceContext, api *byteplus.Client) error {
		return storagebuckets.Create(cmd.Context(), api, target.WorkspaceID, target.BranchID, storagebuckets.WriteParams{BucketID: args[0], Public: public, PublicSet: cmd.Flags().Changed("public"), FileSizeLimit: limit, FileSizeLimitSet: cmd.Flags().Changed("file-size-limit"), AllowedMimeTypes: mime, AllowedMimeSet: cmd.Flags().Changed("allowed-mime-type")})
	})
	c.Flags().BoolVar(&public, "public", false, "Make the bucket publicly readable.")
	c.Flags().Int64Var(&limit, "file-size-limit", 0, "Maximum object file size in bytes.")
	c.Flags().StringSliceVar(&mime, "allowed-mime-type", nil, "Allowed MIME type.")
	return c
}
func newStorageBucketsUpdateCmd(resolve workspaceResolver) *cobra.Command {
	var public, private bool
	var limit int64
	var mime []string
	c := newStorageBucketLeaf("update <bucket-id>", "Update a Storage bucket", cobra.ExactArgs(1), resolve, func(cmd *cobra.Command, args []string, target resources.ResourceContext, api *byteplus.Client) error {
		return storagebuckets.Update(cmd.Context(), api, target.WorkspaceID, target.BranchID, storagebuckets.WriteParams{BucketID: args[0], Public: public, Private: private, PublicSet: cmd.Flags().Changed("public"), PrivateSet: cmd.Flags().Changed("private"), FileSizeLimit: limit, FileSizeLimitSet: cmd.Flags().Changed("file-size-limit"), AllowedMimeTypes: mime, AllowedMimeSet: cmd.Flags().Changed("allowed-mime-type")})
	})
	c.Flags().BoolVar(&public, "public", false, "Make the bucket publicly readable.")
	c.Flags().BoolVar(&private, "private", false, "Make the bucket private.")
	c.Flags().Int64Var(&limit, "file-size-limit", 0, "Maximum object file size in bytes.")
	c.Flags().StringSliceVar(&mime, "allowed-mime-type", nil, "Allowed MIME type.")
	c.MarkFlagsMutuallyExclusive("public", "private")
	return c
}
func newStorageBucketsDeleteCmd(resolve workspaceResolver) *cobra.Command {
	return newStorageBucketLeaf("delete <bucket-id>", "Delete a Storage bucket", cobra.ExactArgs(1), resolve, func(cmd *cobra.Command, args []string, target resources.ResourceContext, api *byteplus.Client) error {
		return storagebuckets.Delete(cmd.Context(), api, target.WorkspaceID, target.BranchID, args[0])
	})
}
func newStorageBucketLeaf(use, short string, args cobra.PositionalArgs, resolve workspaceResolver, run func(*cobra.Command, []string, resources.ResourceContext, *byteplus.Client) error) *cobra.Command {
	c := &cobra.Command{Use: use, Short: short, Args: args, RunE: func(cmd *cobra.Command, a []string) error {
		target, err := resolve(cmd)
		if err != nil {
			return err
		}
		api, err := newBytePlusStorageClient()
		if err != nil {
			return err
		}
		return run(cmd, a, target, api)
	}}
	storageTargetFlags(c)
	return c
}

func newBytePlusStorageClient() (*byteplus.Client, error) {
	cfg, err := byteplus.LoadConfigFromEnv()
	if err != nil {
		return nil, err
	}
	return byteplus.NewClient(cfg), nil
}

func preRunBytePlusStorage(cmd *cobra.Command, prompt string) error {
	commandFlags := cmd.Flags()
	linked := commandFlags.Changed("linked")
	workspace := commandFlags.Changed("workspace-id")
	if linked && workspace {
		return utils.NewValidationError("--linked cannot be combined with --workspace-id")
	}
	return loadOrPromptBytePlusProjectRef(cmd.Context(), afero.NewOsFs(), prompt)
}
