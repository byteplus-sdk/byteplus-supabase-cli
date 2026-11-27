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
	authconfig "github.com/byteplus-sdk/byteplus-supabase-cli/internal/auth/config"
	authhooks "github.com/byteplus-sdk/byteplus-supabase-cli/internal/auth/hooks"
	authtp "github.com/byteplus-sdk/byteplus-supabase-cli/internal/auth/thirdparty"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/byteplus"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/resources"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils/flags"
	"github.com/spf13/afero"
	"github.com/spf13/cobra"
	"strings"
)

func newAuthCmd(ctx RuntimeContext) *cobra.Command {
	_ = ctx
	cmd := &cobra.Command{GroupID: groupManagementAPI, Use: "auth", Short: "Manage Supabase Auth configuration"}
	base := CommandSpec{Plane: PlaneData, Resources: resources.ResourceRequirement{Project: resources.Required, Workspace: resources.Required, Branch: resources.Optional}}
	ApplyCommandSpec(cmd, base.withMutation(MutationReadOnly))
	addSpecCommands(cmd, []specCommand{{newAuthConfigCmd(authScope), base.withMutation(MutationWriteCapable).withConfirmation()}, {newAuthHooksCmd(authScope), base.withMutation(MutationWriteCapable).withConfirmation()}, {newAuthThirdPartyCmd(authScope), base.withMutation(MutationWriteCapable).withConfirmation()}})
	return cmd
}
func authScope(cmd *cobra.Command) (resources.ResourceContext, error) {
	if cmd.Flags().Changed("linked") && cmd.Flags().Changed("workspace-id") {
		return resources.ResourceContext{}, utils.NewValidationError("--linked cannot be combined with --workspace-id")
	}
	id, err := cmd.Flags().GetString("workspace-id")
	if err != nil {
		return resources.ResourceContext{}, err
	}
	if strings.TrimSpace(id) == "" {
		if err := loadOrPromptBytePlusProjectRef(cmd.Context(), afero.NewOsFs(), "Which workspace do you want to select?"); err != nil {
			return resources.ResourceContext{}, err
		}
		id = flags.Target.WorkspaceID
	} else if err := byteplus.RequireAccessKeysEnv(); err != nil {
		return resources.ResourceContext{}, err
	}
	return resources.ResourceContext{ProjectID: strings.TrimSpace(volcProjectName), WorkspaceID: strings.TrimSpace(id)}, nil
}
func authFlags(c *cobra.Command) {
	c.Flags().Bool("linked", true, "Use the linked workspace when --workspace-id is omitted.")
	c.Flags().StringVar(&flags.Target.WorkspaceID, "workspace-id", "", "Workspace ID. Prompts for one when omitted.")
	markFlagTelemetrySafe(c.Flags().Lookup("workspace-id"))
}
func authBranch(c *cobra.Command, p *string) {
	c.Flags().StringVar(p, "branch-id", "", "Branch ID. Defaults to the workspace default branch.")
}
func newAuthConfigCmd(r workspaceResolver) *cobra.Command {
	c := &cobra.Command{Use: "config", Short: "Manage Auth general configuration"}
	b := CommandSpec{Plane: PlaneData, Resources: resources.ResourceRequirement{Project: resources.Required, Workspace: resources.Required, Branch: resources.Optional}}
	ApplyCommandSpec(c, b.withMutation(MutationWriteCapable).withConfirmation())
	addSpecCommands(c, []specCommand{{newAuthConfigGetCmd(r), b.withMutation(MutationReadOnly)}, {newAuthConfigSetCmd(r), b.withMutation(MutationReversible).withConfirmation()}})
	return c
}
func newAuthConfigGetCmd(r workspaceResolver) *cobra.Command {
	var branch string
	var keys []string
	c := &cobra.Command{Use: "get", Short: "Get Auth configuration", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, args []string) error {
		t, e := r(cmd)
		if e != nil {
			return e
		}
		cfg, e := byteplus.LoadConfigFromEnv()
		if e != nil {
			return e
		}
		return authconfig.RunBytePlusGet(cmd.Context(), byteplus.NewClient(cfg), t.WorkspaceID, branch, keys)
	}}
	authFlags(c)
	authBranch(c, &branch)
	c.Flags().StringSliceVar(&keys, "key", nil, "Only output specified config key(s).")
	return c
}
func newAuthConfigSetCmd(r workspaceResolver) *cobra.Command {
	var branch, file string
	c := &cobra.Command{Use: "set [KEY=VALUE ...]", Short: "Set Auth configuration", RunE: func(cmd *cobra.Command, args []string) error {
		t, e := r(cmd)
		if e != nil {
			return e
		}
		cfg, e := byteplus.LoadConfigFromEnv()
		if e != nil {
			return e
		}
		return authconfig.RunBytePlusSet(cmd.Context(), byteplus.NewClient(cfg), t.WorkspaceID, branch, args, file, afero.NewOsFs())
	}}
	authFlags(c)
	authBranch(c, &branch)
	c.Flags().StringVar(&file, "from-json", "", "Read config patch from a JSON file.")
	return c
}
func newAuthHooksCmd(r workspaceResolver) *cobra.Command {
	c := &cobra.Command{Use: "hooks", Short: "Manage Auth Hooks configuration"}
	b := CommandSpec{Plane: PlaneData, Resources: resources.ResourceRequirement{Project: resources.Required, Workspace: resources.Required, Branch: resources.Optional}}
	ApplyCommandSpec(c, b.withMutation(MutationWriteCapable).withConfirmation())
	addSpecCommands(c, []specCommand{{newAuthHooksGetCmd(r), b.withMutation(MutationReadOnly)}, {newAuthHooksSetCmd(r), b.withMutation(MutationReversible).withConfirmation()}})
	return c
}
func newAuthHooksGetCmd(r workspaceResolver) *cobra.Command {
	var branch string
	var keys []string
	c := &cobra.Command{Use: "get", Short: "Get Auth Hooks configuration", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, args []string) error {
		t, e := r(cmd)
		if e != nil {
			return e
		}
		cfg, e := byteplus.LoadConfigFromEnv()
		if e != nil {
			return e
		}
		return authhooks.RunBytePlusGet(cmd.Context(), byteplus.NewClient(cfg), t.WorkspaceID, branch, keys)
	}}
	authFlags(c)
	authBranch(c, &branch)
	c.Flags().StringSliceVar(&keys, "key", nil, "Only output specified hooks config key(s).")
	return c
}
func newAuthHooksSetCmd(r workspaceResolver) *cobra.Command {
	var branch, file string
	c := &cobra.Command{Use: "set [KEY=VALUE ...]", Short: "Set Auth Hooks configuration", RunE: func(cmd *cobra.Command, args []string) error {
		t, e := r(cmd)
		if e != nil {
			return e
		}
		cfg, e := byteplus.LoadConfigFromEnv()
		if e != nil {
			return e
		}
		return authhooks.RunBytePlusSet(cmd.Context(), byteplus.NewClient(cfg), t.WorkspaceID, branch, args, file, afero.NewOsFs())
	}}
	authFlags(c)
	authBranch(c, &branch)
	c.Flags().StringVar(&file, "from-json", "", "Read hooks config patch from a JSON file.")
	return c
}
func newAuthThirdPartyCmd(r workspaceResolver) *cobra.Command {
	c := &cobra.Command{Use: "third-party", Aliases: []string{"tp"}, Short: "Manage Third-Party Auth providers"}
	b := CommandSpec{Plane: PlaneData, Resources: resources.ResourceRequirement{Project: resources.Required, Workspace: resources.Required, Branch: resources.Optional}}
	ApplyCommandSpec(c, b.withMutation(MutationWriteCapable).withConfirmation())
	addSpecCommands(c, []specCommand{{newAuthTPListCmd(r), b.withMutation(MutationReadOnly)}, {newAuthTPAddCmd(r), b.withMutation(MutationWriteCapable).withConfirmation()}, {newAuthTPRemoveCmd(r), b.withMutation(MutationDestructive).withConfirmation()}, {newAuthTPSyncCmd(r), b.withMutation(MutationReversible).withConfirmation()}})
	return c
}
func newAuthTPListCmd(r workspaceResolver) *cobra.Command {
	var branch string
	var limit, offset int
	c := &cobra.Command{Use: "list", Short: "List Third-Party Auth providers", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, args []string) error {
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
		return authtp.RunBytePlusList(cmd.Context(), byteplus.NewClient(cfg), t.WorkspaceID, branch, normalizeBytePlusPageLimit(limit), offset)
	}}
	authFlags(c)
	authBranch(c, &branch)
	c.Flags().IntVar(&limit, "limit", byteplusDefaultListLimit, "Maximum number of providers to return.")
	c.Flags().IntVar(&offset, "offset", 0, "Number of providers to skip.")
	return c
}
func newAuthTPAddCmd(r workspaceResolver) *cobra.Command {
	var branch, issuer, kid, algo, key string
	c := &cobra.Command{Use: "add", Short: "Add a Third-Party Auth provider", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, args []string) error {
		t, e := r(cmd)
		if e != nil {
			return e
		}
		cfg, e := byteplus.LoadConfigFromEnv()
		if e != nil {
			return e
		}
		return authtp.RunBytePlusAdd(cmd.Context(), byteplus.NewClient(cfg), t.WorkspaceID, branch, authtp.AddProviderParams{OIDCIssuerURL: issuer, CustomJWKSKid: kid, CustomJWKSAlgorithm: algo, CustomJWKSPublicKey: key})
	}}
	authFlags(c)
	authBranch(c, &branch)
	c.Flags().StringVar(&issuer, "oidc-issuer-url", "", "OIDC Issuer URL.")
	c.Flags().StringVar(&kid, "jwks-kid", "", "Custom JWKS Key ID.")
	c.Flags().StringVar(&algo, "jwks-algorithm", "", "Custom JWKS algorithm.")
	c.Flags().StringVar(&key, "jwks-public-key", "", "Custom JWKS public key.")
	c.MarkFlagsMutuallyExclusive("oidc-issuer-url", "jwks-kid")
	return c
}
func newAuthTPRemoveCmd(r workspaceResolver) *cobra.Command {
	var branch string
	c := &cobra.Command{Use: "remove <provider-id>", Short: "Remove a Third-Party Auth provider", Args: cobra.ExactArgs(1), RunE: func(cmd *cobra.Command, args []string) error {
		t, e := r(cmd)
		if e != nil {
			return e
		}
		cfg, e := byteplus.LoadConfigFromEnv()
		if e != nil {
			return e
		}
		return authtp.RunBytePlusRemove(cmd.Context(), byteplus.NewClient(cfg), t.WorkspaceID, branch, args[0])
	}}
	authFlags(c)
	authBranch(c, &branch)
	return c
}
func newAuthTPSyncCmd(r workspaceResolver) *cobra.Command {
	var branch string
	c := &cobra.Command{Use: "sync", Short: "Sync Third-Party Auth provider JWKS keys", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, args []string) error {
		t, e := r(cmd)
		if e != nil {
			return e
		}
		cfg, e := byteplus.LoadConfigFromEnv()
		if e != nil {
			return e
		}
		return authtp.RunBytePlusSync(cmd.Context(), byteplus.NewClient(cfg), t.WorkspaceID, branch)
	}}
	authFlags(c)
	authBranch(c, &branch)
	return c
}
