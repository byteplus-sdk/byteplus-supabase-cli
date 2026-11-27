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
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/byteplus"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/functions/delete"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/functions/deploy"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/functions/download"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/functions/list"
	new_ "github.com/byteplus-sdk/byteplus-supabase-cli/internal/functions/new"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/resources"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils/flags"
	"github.com/spf13/afero"
	"github.com/spf13/cobra"
	"strings"
)

func newFunctionsCmd(ctx RuntimeContext) *cobra.Command {
	_ = ctx
	c := &cobra.Command{GroupID: groupManagementAPI, Use: "functions", Short: "Manage Supabase Edge functions"}
	b := CommandSpec{Plane: PlaneData, Resources: resources.ResourceRequirement{Project: resources.Required, Workspace: resources.Required, Branch: resources.Optional}}
	ApplyCommandSpec(c, b.withMutation(MutationReadOnly))
	addSpecCommands(c, []specCommand{{newFunctionsListCmd(functionsScope), b.withMutation(MutationReadOnly)}, {newFunctionsDeleteCmd(functionsScope), b.withMutation(MutationDestructive).withConfirmation()}, {newFunctionsDeployCmd(functionsScope), b.withMutation(MutationReversible).withConfirmation()}, {newFunctionsDownloadCmd(functionsScope), b.withMutation(MutationReadOnly)}, {newFunctionsNewCmd(), CommandSpec{Plane: PlaneLocal, Mutation: MutationWriteCapable}}})
	return c
}
func functionsScope(cmd *cobra.Command) (resources.ResourceContext, error) {
	if cmd.Flags().Changed("linked") && cmd.Flags().Changed("workspace-id") {
		return resources.ResourceContext{}, utils.NewValidationError("--linked cannot be combined with --workspace-id")
	}
	id, e := cmd.Flags().GetString("workspace-id")
	if e != nil {
		return resources.ResourceContext{}, e
	}
	if strings.TrimSpace(id) == "" {
		if e = loadOrPromptBytePlusProjectRef(cmd.Context(), afero.NewOsFs(), "Which workspace do you want to select?"); e != nil {
			return resources.ResourceContext{}, e
		}
		id = flags.Target.WorkspaceID
	}
	return resources.ResourceContext{ProjectID: strings.TrimSpace(volcProjectName), WorkspaceID: strings.TrimSpace(id)}, nil
}
func functionFlags(c *cobra.Command) {
	c.Flags().Bool("linked", true, "Use the linked workspace when --workspace-id is omitted.")
	c.Flags().StringVar(&flags.Target.WorkspaceID, "workspace-id", "", "Workspace ID. Prompts for one when omitted.")
	c.Flags().StringVar(&flags.Target.BranchID, "branch-id", "", "Branch ID. Defaults to the workspace default branch.")
	markFlagTelemetrySafe(c.Flags().Lookup("workspace-id"))
}
func newFunctionsListCmd(r workspaceResolver) *cobra.Command {
	var limit, offset int
	c := &cobra.Command{Use: "list", Short: "List Functions in Supabase", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, args []string) error {
		if err := validateBytePlusPageFlags(limit, offset, false); err != nil {
			return err
		}
		t, e := r(cmd)
		if e != nil {
			return e
		}
		cfg, e := byteplus.LoadConfigFromEnv()
		if e != nil {
			return e
		}
		b, _ := cmd.Flags().GetString("branch-id")
		return list.RunBytePlus(cmd.Context(), byteplus.NewClient(cfg), resources.ResourceContext{ProjectID: t.ProjectID, WorkspaceID: t.WorkspaceID, BranchID: b}, normalizeBytePlusPageLimit(limit), offset)
	}}
	functionFlags(c)
	c.Flags().IntVar(&limit, "limit", byteplusDefaultListLimit, "Maximum number of Functions to return.")
	c.Flags().IntVar(&offset, "offset", 0, "Number of Functions to skip.")
	return c
}
func newFunctionsDeleteCmd(r workspaceResolver) *cobra.Command {
	c := &cobra.Command{Use: "delete <Function name>", Short: "Delete a Function from Supabase", Args: cobra.ExactArgs(1), RunE: func(cmd *cobra.Command, args []string) error {
		t, e := r(cmd)
		if e != nil {
			return e
		}
		cfg, e := byteplus.LoadConfigFromEnv()
		if e != nil {
			return e
		}
		b, _ := cmd.Flags().GetString("branch-id")
		return delete.RunBytePlus(cmd.Context(), byteplus.NewClient(cfg), resources.ResourceContext{ProjectID: t.ProjectID, WorkspaceID: t.WorkspaceID, BranchID: b}, args[0])
	}}
	functionFlags(c)
	return c
}
func newFunctionsDeployCmd(r workspaceResolver) *cobra.Command {
	var runtime string
	var noJWT bool
	var importMap string
	c := &cobra.Command{Use: "deploy [Function name]", Short: "Deploy a Function to Supabase", RunE: func(cmd *cobra.Command, args []string) error {
		t, e := r(cmd)
		if e != nil {
			return e
		}
		cfg, e := byteplus.LoadConfigFromEnv()
		if e != nil {
			return e
		}
		b, _ := cmd.Flags().GetString("branch-id")
		var jwt *bool
		if cmd.Flags().Changed("no-verify-jwt") {
			jwt = &noJWT
		}
		return deploy.RunBytePlus(cmd.Context(), byteplus.NewClient(cfg), resources.ResourceContext{ProjectID: t.ProjectID, WorkspaceID: t.WorkspaceID, BranchID: b}, args, runtime, jwt, importMap, afero.NewOsFs())
	}}
	functionFlags(c)
	c.Flags().StringVar(&runtime, "runtime", deploy.RuntimeAuto, "Function runtime.")
	c.Flags().BoolVar(&noJWT, "no-verify-jwt", false, "Disable JWT verification.")
	c.Flags().StringVar(&importMap, "import-map", "", "Path to Deno import map file.")
	return c
}
func newFunctionsDownloadCmd(r workspaceResolver) *cobra.Command {
	c := &cobra.Command{Use: "download [Function name]", Short: "Download a Function from Supabase", Args: cobra.MaximumNArgs(1), RunE: func(cmd *cobra.Command, args []string) error {
		t, e := r(cmd)
		if e != nil {
			return e
		}
		cfg, e := byteplus.LoadConfigFromEnv()
		if e != nil {
			return e
		}
		b, _ := cmd.Flags().GetString("branch-id")
		slug := ""
		if len(args) > 0 {
			slug = args[0]
		}
		return download.RunBytePlus(cmd.Context(), byteplus.NewClient(cfg), resources.ResourceContext{ProjectID: t.ProjectID, WorkspaceID: t.WorkspaceID, BranchID: b}, slug, afero.NewOsFs())
	}}
	functionFlags(c)
	return c
}
func newFunctionsNewCmd() *cobra.Command {
	var runtime string
	return &cobra.Command{Use: "new <Function name>", Short: "Create a new Function locally", Args: cobra.ExactArgs(1), PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		cmd.GroupID = groupLocalDev
		return cmd.Root().PersistentPreRunE(cmd, args)
	}, RunE: func(cmd *cobra.Command, args []string) error {
		return new_.Run(cmd.Context(), args[0], runtime, afero.NewOsFs())
	}}
}
