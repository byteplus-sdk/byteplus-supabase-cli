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
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/stop"
	"github.com/spf13/afero"
	"github.com/spf13/cobra"
)

var (
	noBackup  bool
	projectId string
	all       bool

	stopCmd = &cobra.Command{
		GroupID: groupLocalDev,
		Use:     "stop",
		Short:   "Stop all local Supabase containers",
		RunE: func(cmd *cobra.Command, args []string) error {
			return stop.Run(cmd.Context(), !noBackup, projectId, all, afero.NewOsFs())
		},
	}
)

func registerStopCommands() {
	flags := stopCmd.Flags()
	flags.Bool("backup", true, "Backs up the current database before stopping.")
	flags.StringVar(&projectId, "project-id", "", "Local project ID to stop.")
	cobra.CheckErr(flags.MarkHidden("backup"))
	flags.BoolVar(&noBackup, "no-backup", false, "Deletes all data volumes after stopping.")
	flags.BoolVar(&all, "all", false, "Stop all local Supabase instances from all projects across the machine.")
	stopCmd.MarkFlagsMutuallyExclusive("project-id", "all")
	// BytePlus CLI does not support Supabase local stack in the current phase.
	// Keep the original command registered code here for future local development support.
	// rootCmd.AddCommand(stopCmd)
}
