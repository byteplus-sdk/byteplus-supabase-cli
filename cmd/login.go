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
	"fmt"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/byteplus"
	"github.com/spf13/cobra"
)

func newLoginCmd(runtime RuntimeContext) *cobra.Command {
	var (
		profile        string
		remote         bool
		noOpen         bool
		credentialFile string
		assumeYes      bool
	)
	displayCommand := runtime.DisplayCommand
	loginCmd := &cobra.Command{
		GroupID: groupLocalDev,
		Use:     "login",
		Short:   "Authenticate with BytePlus Console",
		Long: `Authenticate with BytePlus Console using OAuth 2.0 + PKCE.
The resulting temporary STS credentials are cached in ~/.byteplus and reused
by AIDAP API calls. This is the same Console Login flow used by the BytePlus
PostgreSQL CLI.`,
		Example: fmt.Sprintf(`%s login
%s login --remote
%s login --no-browser
%s login --credential-file /path/to/cache.json
Open BytePlus Console: https://console.byteplus.com/auth/login`,
			displayCommand,
			displayCommand,
			displayCommand,
			displayCommand,
		),
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return byteplus.RunConsoleLogin(cmd.Context(), byteplus.ConsoleLoginParams{
				Profile: profile,
				// Prompt for the region, but never open a browser implicitly.
				// Users can opt into browser opening explicitly by using the
				// PostgreSQL CLI flow outside this wrapper.
				Remote:         remote,
				NoOpen:         true,
				CredentialFile: credentialFile,
				AssumeYes:      assumeYes,
			}, cmd.InOrStdin(), cmd.OutOrStdout())
		},
	}
	flags := loginCmd.Flags()
	flags.StringVarP(&profile, "profile", "p", "default", "Credential profile name")
	flags.BoolVar(&remote, "remote", false, "Use cross-device login; print a URL and accept the authorization response")
	flags.BoolVar(&noOpen, "no-browser", false, "Do not open the browser automatically; print the authorization URL")
	flags.StringVar(&credentialFile, "credential-file", "", "Import an existing BytePlus Console Login cache file")
	flags.BoolVarP(&assumeYes, "yes", "y", false, "Replace an existing login session without prompting")
	return loginCmd
}
