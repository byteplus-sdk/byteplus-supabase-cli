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
	"fmt"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/byteplus"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/db/advisors"
	dbapiconfig "github.com/byteplus-sdk/byteplus-supabase-cli/internal/db/api_config"
	dbconnection "github.com/byteplus-sdk/byteplus-supabase-cli/internal/db/connection"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/db/query"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/pagination"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/resources"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils/flags"
	"github.com/spf13/afero"
	"github.com/spf13/cobra"
	"os"
	"strings"
)

func newDBCmd(ctx RuntimeContext) *cobra.Command {
	_ = ctx
	c := &cobra.Command{GroupID: groupManagementAPI, Use: "db", Short: "Manage Supabase databases"}
	b := CommandSpec{Plane: PlaneData, Resources: resources.ResourceRequirement{Project: resources.Required, Workspace: resources.Required, Branch: resources.Optional}}
	ApplyCommandSpec(c, b.withMutation(MutationReadOnly))
	addSpecCommands(c, []specCommand{{newDBAccountsCmd(), b.withMutation(MutationWriteCapable)}, {newDBDatabasesCmd(), b.withMutation(MutationWriteCapable)}, {newDBAPIConfigCmd(dbScope), b.withMutation(MutationWriteCapable).withConfirmation()}, {newDBQueryCmd(dbScope), b.withMutation(MutationWriteCapable)}, {newDBAdvisorsCmd(dbScope), b.withMutation(MutationReadOnly)}, {newDBConnectionStringCmd(dbScope), b.withMutation(MutationReadOnly)}})
	return c
}
func dbScope(cmd *cobra.Command) (resources.ResourceContext, error) {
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

func configureDBResourceFlags(command *cobra.Command) {
	command.PersistentFlags().StringVar(&flags.Target.WorkspaceID, "workspace-id", "", "Workspace ID.")
	command.PersistentFlags().StringVar(&dbResourceBranchID, "branch-id", "", "Branch ID. Defaults to the workspace default branch.")
	command.PersistentFlags().StringVar(&dbResourceSearch, "search", "", "Filter resources by name.")
	command.PersistentFlags().IntVar(&dbResourceLimit, "limit", pagination.DefaultLimit, "Maximum number of resources to return.")
	command.PersistentFlags().IntVar(&dbResourceOffset, "offset", 0, "Number of resources to skip.")
}

func newDBAccountsCmd() *cobra.Command {
	set := newDBResourceCommandSet()
	command := set.accounts
	configureDBResourceFlags(command)
	base := CommandSpec{Plane: PlaneData, Resources: resources.ResourceRequirement{Project: resources.Required, Workspace: resources.Required, Branch: resources.Optional}}
	ApplyCommandSpec(command, base.withMutation(MutationWriteCapable))
	addSpecCommands(command, []specCommand{
		{set.accountList, base.withMutation(MutationReadOnly)},
		{set.accountCreate, base.withMutation(MutationReversible).withConfirmation()},
		{set.accountDelete, base.withMutation(MutationDestructive).withConfirmation()},
		{set.accountResetPassword, base.withMutation(MutationDestructive).withConfirmation()},
	})
	set.accountCreate.Flags().StringVar(&dbResourcePassword, "password", "", "Database account password.")
	set.accountCreate.Flags().StringVar(&dbResourceDescription, "description", "", "Account description.")
	set.accountResetPassword.Flags().StringVar(&dbResourcePassword, "password", "", "New database account password.")
	return command
}

func newDBDatabasesCmd() *cobra.Command {
	set := newDBResourceCommandSet()
	command := set.databases
	configureDBResourceFlags(command)
	base := CommandSpec{Plane: PlaneData, Resources: resources.ResourceRequirement{Project: resources.Required, Workspace: resources.Required, Branch: resources.Optional}}
	ApplyCommandSpec(command, base.withMutation(MutationWriteCapable))
	addSpecCommands(command, []specCommand{
		{set.databaseList, base.withMutation(MutationReadOnly)},
		{set.databaseCreate, base.withMutation(MutationReversible).withConfirmation()},
		{set.databaseDelete, base.withMutation(MutationDestructive).withConfirmation()},
	})
	set.databaseCreate.Flags().StringVar(&dbResourceOwner, "owner", "", "Database owner account.")
	set.databaseCreate.Flags().StringVar(&dbResourceDescription, "description", "", "Database description.")
	return command
}
func dbFlags(c *cobra.Command) {
	c.Flags().Bool("linked", true, "Use the linked workspace when --workspace-id is omitted.")
	c.Flags().StringVar(&flags.Target.WorkspaceID, "workspace-id", "", "Workspace ID. Prompts for one when omitted.")
	c.Flags().StringVar(&flags.Target.BranchID, "branch-id", "", "Branch ID. Defaults to the workspace default branch.")
	markFlagTelemetrySafe(c.Flags().Lookup("workspace-id"))
}
func newDBAPIConfigCmd(r workspaceResolver) *cobra.Command {
	c := &cobra.Command{Use: "api-config", Short: "Manage DATA API (PostgREST) configuration"}
	b := CommandSpec{Plane: PlaneData, Resources: resources.ResourceRequirement{Project: resources.Required, Workspace: resources.Required, Branch: resources.Optional}}
	ApplyCommandSpec(c, b.withMutation(MutationWriteCapable).withConfirmation())
	addSpecCommands(c, []specCommand{{newDBAPIConfigGetCmd(r), b.withMutation(MutationReadOnly)}, {newDBAPIConfigSetCmd(r), b.withMutation(MutationReversible).withConfirmation()}})
	return c
}
func newDBAPIConfigGetCmd(r workspaceResolver) *cobra.Command {
	var keys []string
	c := &cobra.Command{Use: "get", Short: "Get DATA API configuration", RunE: func(cmd *cobra.Command, args []string) error {
		t, e := r(cmd)
		if e != nil {
			return e
		}
		branch, _ := cmd.Flags().GetString("branch-id")
		cfg, e := byteplus.LoadConfigFromEnv()
		if e != nil {
			return e
		}
		return dbapiconfig.RunBytePlusGet(cmd.Context(), byteplus.NewClient(cfg), t.WorkspaceID, branch, keys)
	}}
	dbFlags(c)
	c.Flags().StringSliceVar(&keys, "key", nil, "Only output specified config key(s).")
	return c
}
func newDBAPIConfigSetCmd(r workspaceResolver) *cobra.Command {
	var file string
	c := &cobra.Command{Use: "set [KEY=VALUE ...]", Short: "Set DATA API configuration", Example: "  byteplus-supabase-cli db api-config set db_schema=public,storage\n  byteplus-supabase-cli db api-config set --from-json config.json", RunE: func(cmd *cobra.Command, args []string) error {
		t, e := r(cmd)
		if e != nil {
			return e
		}
		branch, _ := cmd.Flags().GetString("branch-id")
		cfg, e := byteplus.LoadConfigFromEnv()
		if e != nil {
			return e
		}
		return dbapiconfig.RunBytePlusSet(cmd.Context(), byteplus.NewClient(cfg), t.WorkspaceID, branch, args, file, afero.NewOsFs())
	}}
	dbFlags(c)
	c.Flags().StringVar(&file, "from-json", "", "Read config patch from JSON.")
	return c
}
func newDBConnectionStringCmd(r workspaceResolver) *cobra.Command {
	var reveal bool
	c := &cobra.Command{Use: "connection-string", Short: "Retrieve the remote Postgres connection string", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, args []string) error {
		t, e := r(cmd)
		if e != nil {
			return e
		}
		branch, _ := cmd.Flags().GetString("branch-id")
		cfg, e := byteplus.LoadConfigFromEnv()
		if e != nil {
			return e
		}
		u, e := dbconnection.GetBytePlusURL(cmd.Context(), byteplus.NewClient(cfg), dbconnection.BytePlusParams{WorkspaceID: t.WorkspaceID, BranchID: branch})
		if e != nil {
			return e
		}
		if utils.OutputFormat.Value == utils.OutputPretty {
			fmt.Fprintln(os.Stdout, dbconnection.MaskConnectionString(u, reveal))
			return nil
		}
		return utils.EncodeOutput(utils.OutputFormat.Value, os.Stdout, map[string]any{"workspace_id": t.WorkspaceID, "branch_id": branch, "connection_string": dbconnection.MaskConnectionString(u, reveal), "masked": !reveal})
	}}
	dbFlags(c)
	c.Flags().BoolVar(&reveal, "reveal", false, "Print the full connection string including the password.")
	return c
}
func newDBQueryCmd(r workspaceResolver) *cobra.Command {
	var sqlFile string
	var resultFormat utils.EnumFlag
	var dbURL string
	resultFormat.Allowed = []string{"table", "csv"}
	c := &cobra.Command{Use: "query [sql]", Short: "Execute a SQL query against the database", Args: cobra.MaximumNArgs(1), RunE: func(cmd *cobra.Command, args []string) error {
		t, e := r(cmd)
		if e != nil {
			return e
		}
		_ = dbURL
		sql, e := query.ResolveSQL(args, sqlFile, os.Stdin)
		if e != nil {
			return e
		}
		branch, _ := cmd.Flags().GetString("branch-id")
		format := utils.OutputFormat.Value
		if cmd.Flags().Changed("result-format") {
			format = resultFormat.Value
		}
		cfg, e := byteplus.LoadConfigFromEnv()
		if e != nil {
			return e
		}
		return query.RunBytePlus(cmd.Context(), byteplus.NewClient(cfg), query.BytePlusParams{Target: resources.ResourceContext{WorkspaceID: t.WorkspaceID, BranchID: branch}, SQL: sql, Format: format, AgentMode: utils.IsAgentMode()}, os.Stdout)
	}}
	dbFlags(c)
	c.Flags().StringVar(&dbURL, "db-url", "", "Queries the database specified by the connection string.")
	c.Flags().StringVarP(&sqlFile, "file", "f", "", "Path to a SQL file.")
	c.Flags().Var(&resultFormat, "result-format", "Query result format: table or csv. Overrides the global --output format.")
	return c
}
func newDBAdvisorsCmd(r workspaceResolver) *cobra.Command {
	var typ, level, fail utils.EnumFlag
	typ.Allowed = advisors.AllowedTypes
	level.Allowed = advisors.AllowedLevels
	fail.Allowed = append([]string{"none"}, advisors.AllowedLevels...)
	c := &cobra.Command{Use: "advisors", Short: "Checks database for security and performance issues", RunE: func(cmd *cobra.Command, args []string) error {
		t, e := r(cmd)
		if e != nil {
			return e
		}
		branch, _ := cmd.Flags().GetString("branch-id")
		cfg, e := byteplus.LoadConfigFromEnv()
		if e != nil {
			return e
		}
		return advisors.RunBytePlus(cmd.Context(), byteplus.NewClient(cfg), t.WorkspaceID, branch, typ.Value, level.Value, fail.Value)
	}}
	dbFlags(c)
	c.Flags().Var(&typ, "type", "Advisor type.")
	c.Flags().Var(&level, "level", "Minimum issue level.")
	c.Flags().Var(&fail, "fail-on", "Fail level.")
	return c
}
