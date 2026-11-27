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
	"os"
	"strings"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/mcp/local"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/mcp/tools"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

func newMCPCommand(runtime RuntimeContext) *cobra.Command {
	var (
		mcpReadOnly      bool
		mcpFeatures      []string
		mcpDisabledTools []string
		mcpWorkspaceRef  string
		mcpRegion        string
	)

	mcpCmd := &cobra.Command{
		GroupID: groupLocalDev,
		Use:     "mcp",
		Short:   "Model Context Protocol server",
	}
	base := CommandSpec{Plane: PlaneLocal, Mutation: MutationReadOnly}
	ApplyCommandSpec(mcpCmd, base)
	mcpServeCmd := &cobra.Command{
		Use:   "serve",
		Short: "Start the MCP server over stdio",
		Long: `Start a Model Context Protocol server that exposes BytePlus Supabase CLI
capabilities as MCP tools over stdio.

An MCP client (Claude, Cursor, Trae, ...) spawns this command and communicates
over stdin/stdout. stdout carries the JSON-RPC stream only; logs go to stderr.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			// Do not require login while starting the server. MCP
			// clients launch this command during setup and expect the stdio
			// handshake to complete even before the user has authenticated.
			// Auth errors are returned when an individual tool needs
			// to access the BytePlus API.
			// Flags take precedence; fall back to env vars when not explicitly set (mirrors the legacy Python server).
			f := cmd.Flags()
			return local.Serve(cmd.Context(), tools.Options{
				ReadOnly:      resolveBoolFlag(f.Changed("read-only"), mcpReadOnly, os.Getenv("READ_ONLY")),
				Features:      resolveSliceFlag(f.Changed("features"), mcpFeatures, os.Getenv("FEATURES")),
				DisabledTools: resolveSliceFlag(f.Changed("disabled-tools"), mcpDisabledTools, os.Getenv("DISABLED_TOOLS")),
				WorkspaceRef:  resolveStringFlag(f.Changed("workspace-ref"), mcpWorkspaceRef, os.Getenv("WORKSPACE_REF")),
				Region:        resolveStringFlag(f.Changed("region"), mcpRegion, os.Getenv("REGION")),
				Debug:         viper.GetBool("DEBUG"),
			})
		},
	}
	serveFlags := mcpServeCmd.Flags()
	serveFlags.BoolVar(&mcpReadOnly, "read-only", false, "expose only read-only tools (env READ_ONLY)")
	serveFlags.StringSliceVar(&mcpFeatures, "features", nil, "comma-separated feature groups to enable; replaces (not extends) the default (default: all groups; env FEATURES)")
	serveFlags.StringSliceVar(&mcpDisabledTools, "disabled-tools", nil, "comma-separated tool names to disable (env DISABLED_TOOLS)")
	serveFlags.StringVar(&mcpWorkspaceRef, "workspace-ref", "", "hard-scope the server to a single workspace (env WORKSPACE_REF)")
	serveFlags.StringVar(&mcpRegion, "region", "", "hard-scope the server to a single BytePlus region (env REGION)")
	addSpecCommands(mcpCmd, []specCommand{{mcpServeCmd, base}})
	return mcpCmd
}

// resolveBoolFlag returns the flag value when explicitly set, otherwise parses the env var.
func resolveBoolFlag(changed, flagVal bool, envVal string) bool {
	if changed {
		return flagVal
	}
	return parseBoolEnv(envVal)
}

// resolveStringFlag returns the flag value when explicitly set, otherwise returns the env var.
func resolveStringFlag(changed bool, flagVal, envVal string) string {
	if changed {
		return flagVal
	}
	return strings.TrimSpace(envVal)
}

// resolveSliceFlag returns the flag value when explicitly set, otherwise splits the env var on commas.
func resolveSliceFlag(changed bool, flagVal []string, envVal string) []string {
	if changed {
		return flagVal
	}
	return splitCSV(envVal)
}

// parseBoolEnv parses an env var as a boolean: 1/true/yes/on is true, anything else is false.
func parseBoolEnv(v string) bool {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "1", "true", "yes", "on":
		return true
	}
	return false
}

// splitCSV splits a string on commas; returns nil for empty input (trimming and deduplication are handled by the policy).
func splitCSV(s string) []string {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	return strings.Split(s, ",")
}
