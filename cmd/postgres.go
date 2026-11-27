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
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/postgresConfig/delete"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/postgresConfig/get"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/postgresConfig/update"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils/flags"
	"github.com/spf13/afero"
	"github.com/spf13/cobra"
)

func newPostgresConfigCmd(ctx RuntimeContext) *cobra.Command {
	_ = ctx
	var (
		postgresConfigValues            []string
		postgresConfigUpdateReplaceMode bool
		postgresConfigKeysToDelete      []string
		noRestart                       bool
	)
	command := &cobra.Command{
		GroupID: groupLocalDev,
		Use:     "postgres-config",
		Short:   "Manage Postgres database config",
	}

	postgresConfigGetCmd := &cobra.Command{
		Use:   "get",
		Short: "Get the current Postgres database config overrides",
		RunE: func(cmd *cobra.Command, args []string) error {
			return get.Run(cmd.Context(), flags.Target.WorkspaceID, afero.NewOsFs())
		},
	}

	postgresConfigUpdateCmd := &cobra.Command{
		Use:   "update",
		Short: "Update Postgres database config",
		Long: `Overriding the default Postgres config could result in unstable database behavior.
Custom configuration also overrides the optimizations generated based on the compute add-ons in use.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			return update.Run(cmd.Context(), flags.Target.WorkspaceID, postgresConfigValues, postgresConfigUpdateReplaceMode, noRestart, afero.NewOsFs())
		},
	}

	postgresConfigDeleteCmd := &cobra.Command{
		Use:   "delete",
		Short: "Delete specific Postgres database config overrides",
		Long:  "Delete specific config overrides, reverting them to their default values.",
		RunE: func(cmd *cobra.Command, args []string) error {
			return delete.Run(cmd.Context(), flags.Target.WorkspaceID, postgresConfigKeysToDelete, noRestart, afero.NewOsFs())
		},
	}

	updateFlags := postgresConfigUpdateCmd.Flags()
	updateFlags.StringSliceVar(&postgresConfigValues, "config", []string{}, "Config overrides specified as a 'key=value' pair")
	updateFlags.BoolVar(&postgresConfigUpdateReplaceMode, "replace-existing-overrides", false, "If true, replaces all existing overrides with the ones provided. If false (default), merges existing overrides with the ones provided.")
	updateFlags.BoolVar(&noRestart, "no-restart", false, "Do not restart the database after updating config.")

	deleteFlags := postgresConfigDeleteCmd.Flags()
	deleteFlags.StringSliceVar(&postgresConfigKeysToDelete, "config", []string{}, "Config keys to delete (comma-separated)")
	deleteFlags.BoolVar(&noRestart, "no-restart", false, "Do not restart the database after deleting config.")
	command.AddCommand(postgresConfigGetCmd, postgresConfigUpdateCmd, postgresConfigDeleteCmd)
	return command
}
