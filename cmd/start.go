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
	"slices"
	"sort"
	"strings"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/start"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils"
	"github.com/spf13/afero"
	"github.com/spf13/cobra"
)

func validateExcludedContainers(excludedContainers []string) {
	// Validate excluded containers
	validContainers := start.ExcludableContainers()
	var invalidContainers []string

	for _, e := range excludedContainers {
		if !slices.Contains(validContainers, e) {
			invalidContainers = append(invalidContainers, e)
		}
	}

	if len(invalidContainers) > 0 {
		// Sort the names list so it's easier to visually spot the one you looking for
		sort.Strings(validContainers)
		warning := fmt.Sprintf("%s The following container names are not valid to exclude: %s\nValid containers to exclude are: %s\n",
			utils.Yellow("WARNING:"),
			utils.Aqua(strings.Join(invalidContainers, ", ")),
			utils.Aqua(strings.Join(validContainers, ", ")))
		fmt.Fprint(os.Stderr, warning)
	}
}

var (
	allowedContainers  = start.ExcludableContainers()
	excludedContainers []string
	ignoreHealthCheck  bool
	preview            bool

	startCmd = &cobra.Command{
		GroupID: groupLocalDev,
		Use:     "start",
		Short:   "Start containers for Supabase local development",
		RunE: func(cmd *cobra.Command, args []string) error {
			validateExcludedContainers(excludedContainers)
			return start.Run(cmd.Context(), afero.NewOsFs(), excludedContainers, ignoreHealthCheck)
		},
	}
)

func registerStartCommands() {
	flags := startCmd.Flags()
	names := strings.Join(allowedContainers, ",")
	flags.StringSliceVarP(&excludedContainers, "exclude", "x", []string{}, "Names of containers to not start. ["+names+"]")
	flags.BoolVar(&ignoreHealthCheck, "ignore-health-check", false, "Ignore unhealthy services and exit 0")
	flags.BoolVar(&preview, "preview", false, "Connect to feature preview branch")
	cobra.CheckErr(flags.MarkHidden("preview"))
	// BytePlus CLI does not support Supabase local stack in the current phase.
	// Keep the original command registered code here for future local development support.
	// rootCmd.AddCommand(startCmd)
}
