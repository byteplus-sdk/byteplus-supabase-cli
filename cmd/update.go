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
	"os"

	"github.com/spf13/cobra"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/update"
)

func newUpdateCmd(runtime RuntimeContext) *cobra.Command {
	var (
		updateCheckOnly bool
		updateForce     bool
		updateJSON      bool
	)
	displayCommand := runtime.DisplayCommand
	updateCmd := &cobra.Command{
		Use:   "update",
		Short: fmt.Sprintf("Update %s to the latest version", displayCommand),
		Long: fmt.Sprintf(`Update %s to the latest version published on npm.

Detects the installation method automatically:
  - npm install: runs npm install -g @byteplus-supabase/cli@<version> --registry https://registry.npmjs.org
  - manual/other: prints the command to run manually

The install is pinned to the location recorded when the CLI was set up, which is
not always npm's default global prefix, so the update lands on the binary you
actually run. Installs made before that was recorded are located from PATH and
recorded on the first successful update.

Use --check to only check for updates without installing.
Use --json for structured output (for scripts and AI agents).`, displayCommand),
		Example: fmt.Sprintf(`  %s update
  %s update --check
  %s update --json`, displayCommand, displayCommand, displayCommand),
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return update.Run(cmd.Context(), update.Params{
				CheckOnly: updateCheckOnly,
				Force:     updateForce,
				JSON:      updateJSON,
			}, os.Stdout, os.Stderr)
		},
	}
	flags := updateCmd.Flags()
	flags.BoolVar(&updateCheckOnly, "check", false, "Only check for updates, do not install.")
	flags.BoolVar(&updateForce, "force", false, "Reinstall even if already up to date.")
	flags.BoolVar(&updateJSON, "json", false, "Output structured JSON (for scripts and AI agents).")
	return updateCmd
}
