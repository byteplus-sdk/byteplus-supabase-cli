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
	dbtest "github.com/byteplus-sdk/byteplus-supabase-cli/internal/db/test"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/test/new"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils/flags"
	"github.com/spf13/afero"
	"github.com/spf13/cobra"
)

var (
	testCmd = &cobra.Command{
		GroupID: groupLocalDev,
		Use:     "test",
		Short:   "Run tests on local Supabase containers",
	}

	testDbCmd = &cobra.Command{
		Use:   "db [path] ...",
		Short: "Tests local database with pgTAP",
		RunE: func(cmd *cobra.Command, args []string) error {
			return dbtest.Run(cmd.Context(), args, flags.DbConfig, afero.NewOsFs())
		},
	}

	template = utils.EnumFlag{
		Allowed: []string{new.TemplatePgTAP},
		Value:   new.TemplatePgTAP,
	}

	testNewCmd = &cobra.Command{
		Use:   "new <name>",
		Short: "Create a new test file",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return new.Run(cmd.Context(), args[0], template.Value, afero.NewOsFs())
		},
	}
)

func registerTestCommands() {
	// Build db command
	dbFlags := testDbCmd.Flags()
	dbFlags.String("db-url", "", "Tests the database specified by the connection string (must be percent-encoded).")
	dbFlags.Bool("linked", false, "Runs pgTAP tests on the linked project.")
	dbFlags.Bool("local", true, "Runs pgTAP tests on the local database.")
	testDbCmd.MarkFlagsMutuallyExclusive("db-url", "linked", "local")
	testCmd.AddCommand(testDbCmd)
	// Build new command
	newFlags := testNewCmd.Flags()
	newFlags.VarP(&template, "template", "t", "Template framework to generate.")
	testCmd.AddCommand(testNewCmd)
	// Build test command
	// BytePlus CLI does not support Supabase local stack tests in the current phase.
	// Keep the original command registered code here for future local development support.
	// rootCmd.AddCommand(testCmd)
}
