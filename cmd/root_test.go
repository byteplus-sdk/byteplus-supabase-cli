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
	"context"
	"strings"
	"testing"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/telemetry"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils"
	"github.com/spf13/afero"
	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func clearTelemetryEnv(t *testing.T) {
	for _, key := range telemetry.EnvSignalPresenceKeys {
		t.Setenv(key, "")
	}
	for _, key := range telemetry.EnvSignalValueKeys {
		t.Setenv(key, "")
	}
}

func TestCommandAnalyticsContext(t *testing.T) {
	root := &cobra.Command{Use: "supabase"}
	var password string
	var debug bool
	output := utils.EnumFlag{
		Allowed: []string{"json", "table"},
		Value:   "table",
	}
	child := &cobra.Command{
		Use: "link",
		RunE: func(cmd *cobra.Command, args []string) error {
			return nil
		},
	}
	root.PersistentFlags().BoolVar(&debug, "debug", false, "")
	child.Flags().String("workspace-id", "", "")
	child.Flags().StringVar(&password, "password", "", "")
	child.Flags().Var(&output, "output", "")
	child.Flags().AddFlag(root.PersistentFlags().Lookup("debug"))
	root.AddCommand(child)

	require.NoError(t, root.PersistentFlags().Set("debug", "true"))
	require.NoError(t, child.Flags().Set("workspace-id", "proj_123"))
	require.NoError(t, child.Flags().Set("password", "hunter2"))
	require.NoError(t, child.Flags().Set("output", "json"))

	ctx := commandAnalyticsContext(child)

	assert.Equal(t, "link", ctx.Command)
	assert.Equal(t, map[string]any{
		"debug":        true,
		"output":       "json",
		"password":     redactedTelemetryValue,
		"workspace-id": redactedTelemetryValue,
	}, ctx.Flags)
	assert.NotContains(t, ctx.Flags, "linked")
	assert.NotEmpty(t, ctx.RunID)
}

func TestCommandName(t *testing.T) {
	root := &cobra.Command{Use: "supabase"}
	parent := &cobra.Command{Use: "db"}
	child := &cobra.Command{Use: "push"}
	root.AddCommand(parent)
	parent.AddCommand(child)

	assert.Equal(t, "db push", commandName(child))
	assert.Equal(t, "supabase", commandName(root))
}

func TestDatabaseCommandsAreGroupedWithSupabaseServices(t *testing.T) {
	assert.Equal(t, groupManagementAPI, newDBCmd(ResolveRuntimeContext()).GroupID)
	for _, group := range rootCmd.Groups() {
		assert.NotEqual(t, "Database Access:", group.Title)
	}
}

func TestPagesCommandsAreBytePlusManagementCommands(t *testing.T) {
	root := &cobra.Command{Use: "byteplus-supabase-cli"}
	pagesCommand := newPagesCmd(ResolveRuntimeContext())
	root.AddCommand(pagesCommand)
	for _, path := range [][]string{
		{"get"}, {"list"}, {"upload"}, {"create"}, {"deploy"}, {"publish"},
		{"bind"}, {"unbind"}, {"sync"}, {"deployments", "list"},
	} {
		command := commandByPath(pagesCommand, path...)
		require.NotNil(t, command, path)
		assert.True(t, isBytePlusManagementCommand(command), command.CommandPath())
	}
}

func TestPagesCommandsSkipGenericDatabaseConfig(t *testing.T) {
	root := &cobra.Command{Use: "byteplus-supabase-cli"}
	pagesCommand := newPagesCmd(ResolveRuntimeContext())
	root.AddCommand(pagesCommand)

	get := commandByPath(pagesCommand, "get")
	assert.False(t, shouldParseDatabaseConfig(get))

	ordinary := &cobra.Command{Use: "ordinary"}
	root.AddCommand(ordinary)
	assert.True(t, shouldParseDatabaseConfig(ordinary))

	projects := &cobra.Command{Use: "projects"}
	list := &cobra.Command{Use: "list"}
	root.AddCommand(projects)
	projects.AddCommand(list)
	assert.False(t, isBytePlusManagementCommand(list))
	assert.True(t, isBytePlusProjectCommand(list))
	assert.True(t, shouldParseDatabaseConfig(list))
}

func TestProjectManagementCommandsUseBytePlusSession(t *testing.T) {
	root := &cobra.Command{Use: "byteplus-supabase-cli"}
	projects := &cobra.Command{Use: "projects"}
	create := &cobra.Command{Use: "create"}
	list := &cobra.Command{Use: "list"}
	search := &cobra.Command{Use: "search"}
	root.AddCommand(projects)
	projects.AddCommand(create)
	projects.AddCommand(list)
	projects.AddCommand(search)

	assert.True(t, isBytePlusManagementCommand(create))
	assert.False(t, isBytePlusManagementCommand(list))
	assert.False(t, isBytePlusManagementCommand(search))
	assert.True(t, isBytePlusProjectCommand(list))
	assert.True(t, isBytePlusProjectCommand(search))
}

func TestComputeCommandsUseBytePlusSession(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	computesCmd := commandByPath(rootCmd, "computes")
	assert.True(t, isBytePlusManagementCommand(computesCmd), computesCmd.CommandPath())
	assert.False(t, requiresBytePlusSession(computesCmd), "computes help must render while logged out")
	assert.NoError(t, promptLogin(context.Background(), computesCmd, afero.NewMemMapFs()))

	for _, cmd := range []*cobra.Command{
		commandByPath(computesCmd, "get"),
		commandByPath(computesCmd, "list"),
		commandByPath(computesCmd, "update"),
	} {
		assert.True(t, isBytePlusManagementCommand(cmd), cmd.CommandPath())
		assert.True(t, requiresBytePlusSession(cmd), cmd.CommandPath())
		assert.ErrorContains(t, promptLogin(context.Background(), cmd, afero.NewMemMapFs()), "BytePlus AIDAP credentials", cmd.CommandPath())
	}
}

func TestBytePlusRemoteDataPlaneCommands(t *testing.T) {
	for _, cmd := range []*cobra.Command{
		commandByPath(rootCmd, "db", "query"),
		commandByPath(rootCmd, "db", "advisors"),
		commandByPath(rootCmd, "db", "connection-string"),
		commandByPath(rootCmd, "gen", "types"),
	} {
		assert.True(t, isBytePlusRemoteDataPlaneCommand(cmd), cmd.Name())
	}
}

func TestRemoteDataPlaneSessionRequirement(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	dbQueryCmd := commandByPath(rootCmd, "db", "query")
	assert.True(t, requiresBytePlusSession(dbQueryCmd))
	assert.False(t, isDirectDBURLConnection(dbQueryCmd))
	assert.False(t, shouldParseDatabaseConfig(dbQueryCmd))
	assert.ErrorContains(t, promptLogin(context.Background(), dbQueryCmd, afero.NewMemMapFs()), "BytePlus AIDAP credentials")

	require.NoError(t, dbQueryCmd.Flags().Set("db-url", "postgresql://user:pass@example.com/db"))
	t.Cleanup(func() {
		require.NoError(t, dbQueryCmd.Flags().Set("db-url", ""))
		dbQueryCmd.Flags().Lookup("db-url").Changed = false
	})
	assert.True(t, isDirectDBURLConnection(dbQueryCmd))
	assert.True(t, shouldParseDatabaseConfig(dbQueryCmd))
	assert.False(t, requiresBytePlusSession(dbQueryCmd))
	assert.NoError(t, promptLogin(context.Background(), dbQueryCmd, afero.NewMemMapFs()))
}

// Remote data-plane commands without a --db-url flag (storage, functions,
// secrets, auth) can never be a direct connection, so they always require a
// BytePlus session.
func TestRemoteDataPlaneWithoutDBURLRequiresSession(t *testing.T) {
	secretsListCmd := commandByPath(rootCmd, "secrets", "list")
	assert.Nil(t, secretsListCmd.Flags().Lookup("db-url"))
	assert.False(t, isDirectDBURLConnection(secretsListCmd))
	assert.True(t, requiresBytePlusSession(secretsListCmd))
}

func TestConnectionStringUsesBytePlusSession(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	dbConnectionStringCmd := commandByPath(rootCmd, "db", "connection-string")
	assert.True(t, isBytePlusRemoteDataPlaneCommand(dbConnectionStringCmd))
	assert.False(t, isDirectDBURLConnection(dbConnectionStringCmd))
	assert.True(t, requiresBytePlusSession(dbConnectionStringCmd))
	assert.ErrorContains(t, promptLogin(context.Background(), dbConnectionStringCmd, afero.NewMemMapFs()), "BytePlus AIDAP credentials")
}

func TestAllExposedDatabaseCommandsUseBytePlusSession(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	for _, cmd := range []*cobra.Command{
		commandByPath(rootCmd, "db", "accounts", "list"),
		commandByPath(rootCmd, "db", "accounts", "create"),
		commandByPath(rootCmd, "db", "accounts", "delete"),
		commandByPath(rootCmd, "db", "accounts", "reset-password"),
		commandByPath(rootCmd, "db", "databases", "list"),
		commandByPath(rootCmd, "db", "databases", "create"),
		commandByPath(rootCmd, "db", "databases", "delete"),
		commandByPath(rootCmd, "db", "advisors"),
		commandByPath(rootCmd, "db", "api-config", "get"),
		commandByPath(rootCmd, "db", "api-config", "set"),
		commandByPath(rootCmd, "db", "connection-string"),
		commandByPath(rootCmd, "db", "query"),
	} {
		assert.True(t, requiresBytePlusSession(cmd), cmd.CommandPath())
		assert.ErrorContains(t, promptLogin(context.Background(), cmd, afero.NewMemMapFs()), "BytePlus AIDAP credentials", cmd.CommandPath())
	}
}

func TestDBQueryUsesGlobalOutputAndResultFormat(t *testing.T) {
	dbQueryCmd := commandByPath(rootCmd, "db", "query")
	assert.Nil(t, dbQueryCmd.Flags().Lookup("output"))
	resultFormat := dbQueryCmd.Flags().Lookup("result-format")
	require.NotNil(t, resultFormat)
	assert.Equal(t, "[ table | csv ]", resultFormat.Value.Type())
}

func TestTelemetryIsAgent(t *testing.T) {
	t.Run("returns true for agent env", func(t *testing.T) {
		clearTelemetryEnv(t)
		t.Setenv("CLAUDE_CODE", "1")
		utils.AgentMode.Value = "auto"
		t.Cleanup(func() {
			utils.AgentMode.Value = "auto"
		})

		assert.True(t, telemetryIsAgent())
	})

	t.Run("returns false with no agent env", func(t *testing.T) {
		clearTelemetryEnv(t)
		utils.AgentMode.Value = "auto"
		t.Cleanup(func() {
			utils.AgentMode.Value = "auto"
		})

		assert.False(t, telemetryIsAgent())
	})
}

func TestTelemetryEnvSignals(t *testing.T) {
	clearTelemetryEnv(t)
	t.Setenv("CURSOR_AGENT", "1")
	t.Setenv("TERM_PROGRAM", "  iTerm.app  ")

	signals := telemetryEnvSignals()

	assert.Equal(t, true, signals["CURSOR_AGENT"])
	assert.Equal(t, "iTerm.app", signals["TERM_PROGRAM"])
	assert.NotContains(t, signals, "AI_AGENT")
}

func TestEnvSignals(t *testing.T) {
	clearTelemetryEnv(t)
	t.Setenv("AI_AGENT", "  ")
	t.Setenv("TERM_PROGRAM", "  iTerm.app  ")
	t.Setenv("TERM", strings.Repeat("x", 100))

	signals := envSignals([]string{"AI_AGENT"}, []string{"TERM_PROGRAM", "TERM"})

	assert.Equal(t, "iTerm.app", signals["TERM_PROGRAM"])
	assert.Equal(t, strings.Repeat("x", 80), signals["TERM"])
	assert.NotContains(t, signals, "AI_AGENT")
}
