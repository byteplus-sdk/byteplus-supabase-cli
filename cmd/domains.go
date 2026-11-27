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
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/hostnames/activate"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/hostnames/create"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/hostnames/delete"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/hostnames/get"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/hostnames/reverify"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils/flags"
	"github.com/spf13/afero"
	"github.com/spf13/cobra"
)

var (
	customHostnamesCmd = &cobra.Command{
		GroupID: groupManagementAPI,
		Use:     "domains",
		Short:   "Manage custom domain names for workspaces",
		Long: `Manage custom domain names for workspaces.

Use of custom domains and vanity subdomains is mutually exclusive.
`,
	}

	rawOutput      bool
	customHostname string

	customHostnamesCreateCmd = &cobra.Command{
		Use:   "create",
		Short: "Create a custom hostname",
		Long: `Create a custom hostname for your workspace.

Expects your custom hostname to have a CNAME record to your workspace's subdomain.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			if rawOutput && utils.OutputFormat.Value == utils.OutputPretty {
				utils.OutputFormat.Value = utils.OutputJson
			}
			return create.Run(cmd.Context(), flags.Target.WorkspaceID, customHostname, afero.NewOsFs())
		},
	}

	customHostnamesGetCmd = &cobra.Command{
		Use:   "get",
		Short: "Get the current custom hostname config",
		Long:  "Retrieve the custom hostname config for your workspace.",
		RunE: func(cmd *cobra.Command, args []string) error {
			if rawOutput && utils.OutputFormat.Value == utils.OutputPretty {
				utils.OutputFormat.Value = utils.OutputJson
			}
			return get.Run(cmd.Context(), flags.Target.WorkspaceID, afero.NewOsFs())
		},
	}

	customHostnamesReverifyCmd = &cobra.Command{
		Use:   "reverify",
		Short: "Re-verify the custom hostname config for your workspace",
		RunE: func(cmd *cobra.Command, args []string) error {
			if rawOutput && utils.OutputFormat.Value == utils.OutputPretty {
				utils.OutputFormat.Value = utils.OutputJson
			}
			return reverify.Run(cmd.Context(), flags.Target.WorkspaceID, afero.NewOsFs())
		},
	}

	customHostnamesActivateCmd = &cobra.Command{
		Use:   "activate",
		Short: "Activate the custom hostname for a workspace",
		Long: `Activates the custom hostname configuration for a workspace.

This reconfigures your workspace to respond to requests on your custom hostname.
After the custom hostname is activated, your workspace's auth services will no longer function on the Supabase-provisioned subdomain.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			if rawOutput && utils.OutputFormat.Value == utils.OutputPretty {
				utils.OutputFormat.Value = utils.OutputJson
			}
			return activate.Run(cmd.Context(), flags.Target.WorkspaceID, afero.NewOsFs())
		},
	}

	customHostnamesDeleteCmd = &cobra.Command{
		Use:   "delete",
		Short: "Delete the custom hostname config for your workspace",
		RunE: func(cmd *cobra.Command, args []string) error {
			if rawOutput && utils.OutputFormat.Value == utils.OutputPretty {
				utils.OutputFormat.Value = utils.OutputJson
			}
			return delete.Run(cmd.Context(), flags.Target.WorkspaceID, afero.NewOsFs())
		},
	}
)

func registerDomainCommands() {
	persistentFlags := customHostnamesCmd.PersistentFlags()
	persistentFlags.BoolVar(&rawOutput, "include-raw-output", false, "Include raw output (useful for debugging).")
	cobra.CheckErr(persistentFlags.MarkDeprecated("include-raw-output", "use -o json instead"))
	createFlags := customHostnamesCreateCmd.Flags()
	createFlags.StringVar(&customHostname, "custom-hostname", "", "The custom hostname to use for your workspace.")
	cobra.CheckErr(customHostnamesCreateCmd.MarkFlagRequired("custom-hostname"))
	customHostnamesCmd.AddCommand(customHostnamesGetCmd)
	customHostnamesCmd.AddCommand(customHostnamesCreateCmd)
	customHostnamesCmd.AddCommand(customHostnamesReverifyCmd)
	customHostnamesCmd.AddCommand(customHostnamesActivateCmd)
	customHostnamesCmd.AddCommand(customHostnamesDeleteCmd)
	// BytePlus: domains manages Supabase custom hostnames, not endpoint public addresses.
	// Keep the original command code, but do not register it in the first phase.
	// rootCmd.AddCommand(customHostnamesCmd)
}
