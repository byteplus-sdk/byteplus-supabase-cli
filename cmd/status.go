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
	"context"
	"fmt"
	"io"
	"strings"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/byteplus"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils"
	"github.com/spf13/cobra"
)

var (
	// override is retained for the local development generator command, which
	// shares the upstream environment override flag implementation.
	override []string
)

func newStatusCmd(runtime RuntimeContext) *cobra.Command {
	displayCommand := runtime.DisplayCommand
	return &cobra.Command{
		GroupID: groupLocalDev,
		Use:     "status",
		Aliases: []string{"me"},
		Short:   "Show the current BytePlus login status",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runAuthStatus(cmd.Context(), cmd.OutOrStdout(), utils.OutputFormat.Value)
		},
		Example: fmt.Sprintf(`  %s status
  %s me
  %s status -o json`, displayCommand, displayCommand, displayCommand),
	}
}

func runAuthStatus(ctx context.Context, out io.Writer, format string) error {
	_ = ctx
	profile, err := byteplus.LoadCurrentProfile()
	if err != nil {
		return err
	}
	if profile == nil {
		return renderAuthUnavailable(out, format)
	}
	result := authStatusResult{
		Region:     profile.Region,
		AuthSource: "profile",
		AuthType:   profile.Mode,
		Authenticated: profile.Mode == byteplus.ModeConsoleLogin ||
			(profile.AccessKey != "" && profile.SecretKey != ""),
	}
	if !result.Authenticated {
		return renderAuthUnavailable(out, format)
	}
	return renderAuthStatusResult(out, format, result)
}

func renderAuthStatusResult(out io.Writer, format string, result authStatusResult) error {
	if format != utils.OutputPretty {
		return utils.EncodeOutput(format, out, result)
	}
	renderAuthStatus(out, result)
	return nil
}

func renderAuthUnavailable(out io.Writer, format string) error {
	result := authStatusResult{Authenticated: false, AuthType: "unconfigured", AuthSource: "byteplus-console"}
	if profile, err := byteplus.LoadCurrentProfile(); err == nil && profile != nil {
		result.Region = profile.Region
		result.AuthSource = "profile"
		result.AuthType = profile.Mode
		result.Authenticated = profile.Mode == byteplus.ModeConsoleLogin || profile.AccessKey != ""
		if profile.LoginSession != "" {
			result.Identity = profile.LoginSession
		}
	}
	if format != utils.OutputPretty {
		return utils.EncodeOutput(format, out, result)
	}
	fmt.Fprintln(out, "BytePlus Console/AIDAP authentication is not configured.")
	fmt.Fprintln(out, "Open https://console.byteplus.com/auth/login.")
	fmt.Fprintln(out, "The official BytePlus AIDAP credential contract is required before using remote commands.")
	return nil
}

func renderNotLoggedIn(out io.Writer, format string) error {
	result := authStatusResult{}
	if format != utils.OutputPretty {
		return utils.EncodeOutput(format, out, result)
	}
	fmt.Fprintln(out, "Not logged in to BytePlus.")
	fmt.Fprintf(out, "Run `%s login` to authenticate.\n", cliDisplayName)
	return nil
}

func renderAuthStatus(out io.Writer, result authStatusResult) {
	fmt.Fprintf(out, "Logged in to BytePlus (region %s)", result.Region)
	if result.Identity != "" {
		fmt.Fprintf(out, " as %s", result.Identity)
	}
	if result.ExpiresAt != "" {
		fmt.Fprintf(out, " (expires at %s)", result.ExpiresAt)
	}
	fmt.Fprintln(out, ".")
}

type authStatusResult struct {
	Authenticated bool   `json:"authenticated"`
	Region        string `json:"region,omitempty"`
	Identity      string `json:"identity,omitempty"`
	AuthType      string `json:"auth_type,omitempty"`
	AuthSource    string `json:"auth_source,omitempty"`
	ExpiresAt     string `json:"expires_at,omitempty"`
}

func authStatusOutput(status *byteplus.AuthStatus) authStatusResult {
	result := authStatusResult{}
	if status == nil {
		return result
	}
	result.Authenticated = status.Authenticated
	result.Region = strings.TrimSpace(status.Region)
	result.AuthType = status.AuthType
	result.Identity = strings.TrimSpace(status.Identity)
	result.ExpiresAt = strings.TrimSpace(status.ExpiresAt)
	return result
}
