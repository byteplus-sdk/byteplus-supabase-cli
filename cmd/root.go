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
	"net"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"strings"
	"sync"
	"time"

	"github.com/byteplus-sdk/byteplus-go-sdk-v2/byteplus/bytepluserr"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/byteplus"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/debug"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/release"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/telemetry"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/update"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils/flags"
	"github.com/getsentry/sentry-go"
	"github.com/go-errors/errors"
	"github.com/spf13/afero"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

const (
	groupLocalDev      = "local-dev"
	groupManagementAPI = "management-api"
)

func IsManagementAPI(cmd *cobra.Command) bool {
	if isBytePlusRemoteDataPlaneCommand(cmd) {
		return true
	}
	for cmd != cmd.Root() {
		if cmd.GroupID == groupManagementAPI {
			return true
		}
		// Find the last assigned group
		if len(cmd.GroupID) > 0 {
			break
		}
		cmd = cmd.Parent()
	}
	return false
}

func promptLogin(ctx context.Context, cmd *cobra.Command, fsys afero.Fs) error {
	if isComputesParentCommand(cmd) {
		return nil
	}
	if isBytePlusProjectCommand(cmd) {
		_, err := byteplus.ResolveConfig(ctx)
		return err
	}
	// Direct PostgreSQL connections carry their own credentials and do not
	// depend on the BytePlus Console/AIDAP control-plane credential.
	if isDirectDBURLConnection(cmd) {
		return nil
	}
	if isBytePlusManagementCommand(cmd) || isBytePlusRemoteDataPlaneCommand(cmd) {
		if _, err := byteplus.ResolveConfig(ctx); err == nil {
			return nil
		} else if _, legacyErr := byteplus.LoadConfigFromEnv(); legacyErr != nil {
			return fmt.Errorf("%w: %v", byteplusCredentialUnavailableError(), err)
		}
		return nil
	}
	if requiresBytePlusSession(cmd) {
		// Every BytePlus command lands here before it runs, so this is where a
		// user who has not logged in yet is told so — in one line, with the
		// command to fix it, rather than through whatever the auth SDK says
		// about its credential store.
		return byteplusLoginError(byteplus.RequireSession(fsys))
	}
	if _, err := utils.LoadAccessTokenFS(fsys); err == utils.ErrMissingToken {
		utils.CmdSuggestion = fmt.Sprintf(
			"Run %s login first.",
			utils.Aqua(cliDisplayName),
		)
		return errors.New("You need to be logged-in in order to use Management API commands.")
	} else {
		return err
	}
}

func byteplusCredentialUnavailableError() error {
	return errors.New("BytePlus AIDAP credentials are not configured; open https://console.byteplus.com/auth/login and use the official BytePlus AIDAP authentication contract")
}

func requiresBytePlusSession(cmd *cobra.Command) bool {
	if isComputesParentCommand(cmd) {
		// The computes parent command only renders help or reports an unknown
		// subcommand. It must not require a BytePlus session when logged out.
		return false
	}
	if isBytePlusRemoteDataPlaneCommand(cmd) {
		// The remote data plane runs on the BytePlus session, except when the
		// caller points at an explicit --db-url and connects directly.
		return !isDirectDBURLConnection(cmd)
	}
	return isBytePlusManagementCommand(cmd)
}

func isComputesParentCommand(cmd *cobra.Command) bool {
	return cmd != nil && cmd.Name() == "computes" && commandDepth(cmd) == 1
}

// isDirectDBURLConnection reports whether cmd is a remote data-plane command
// pointed at an explicit --db-url. Such a connection authenticates through the
// URL itself, bypassing both the BytePlus gateway and the workspace resolver.
// Commands without a --db-url flag never qualify, so they keep requiring a
// BytePlus session.
func isDirectDBURLConnection(cmd *cobra.Command) bool {
	return isBytePlusRemoteDataPlaneCommand(cmd) && cmd.Flags().Changed("db-url")
}

// shouldParseDatabaseConfig keeps the upstream PostgreSQL connection parser
// away from Pages, where --linked selects a BytePlus workspace. Remote
// data-plane commands retain their existing direct --db-url exception.
func shouldParseDatabaseConfig(cmd *cobra.Command) bool {
	return (!isBytePlusRemoteDataPlaneCommand(cmd) && !hasCommandAncestor(cmd, "pages")) || isDirectDBURLConnection(cmd)
}

// byteplusLoginError turns "there is no session" into the one instruction
// that fixes it. Anything else — a locked keychain, a network failure — is
// passed through with its own detail, which is what makes those diagnosable.
func byteplusLoginError(err error) error {
	if !errors.Is(err, byteplus.ErrNotLoggedIn) {
		return err
	}
	utils.CmdSuggestion = fmt.Sprintf("Run:\n  %s login", cliDisplayName)
	return &byteplusAuthError{
		kind:    byteplus.ErrNotLoggedIn,
		message: "Your BytePlus session has expired or is missing.",
	}
}

func isBytePlusManagementCommand(cmd *cobra.Command) bool {
	if cmd.Name() == "computes" {
		return true
	}
	if cmd.Parent() == nil {
		return false
	}
	if hasCommandAncestor(cmd, "pages") {
		return true
	}
	// Sandbox, Sandbox templates and AI Gateway are served by the ByteAIDAP
	// gateway and the selected branch data plane, not by the Management API.
	if hasCommandAncestor(cmd, "sandbox") || hasCommandAncestor(cmd, "templates") || hasCommandAncestor(cmd, "ai-gateway") {
		return true
	}
	if hasCommandAncestor(cmd, "databases") || hasCommandAncestor(cmd, "accounts") {
		return true
	}
	// Workspace tags are read/written through the same ByteAIDAP gateway as the
	// rest of the workspaces group, but tags is a nested command group, so
	// matching on the parent name alone misses tags list/add/remove.
	if hasCommandAncestor(cmd, "workspaces") && hasCommandAncestor(cmd, "tags") {
		return true
	}
	switch cmd.Parent().Name() {
	case "projects":
		switch cmd.Name() {
		case "create":
			return true
		}
	case "workspaces":
		switch cmd.Name() {
		case "api-keys", "compute-settings", "create", "delete", "deletion-protection", "list", "operations", "overview", "rename", "start", "stop", "workspace-settings":
			return true
		}
	case "network-acl":
		// Workspace IP allow-list management is served by the BytePlus gateway.
		switch cmd.Name() {
		case "get", "set", "delete":
			return true
		}
	case "deletion-protection", "compute-settings", "workspace-settings":
		return cmd.Name() == "get"
	case "branches":
		switch cmd.Name() {
		case "children", "create", "delete", "get", "get-default", "list", "restorable", "restart", "restore", "restore-window", "set-default", "update", "update-studio-login":
			return true
		}
	case "computes":
		switch cmd.Name() {
		case "create", "get", "list", "update":
			return true
		}
	case "storage":
		// Storage object access is served by the selected BytePlus branch.
		switch cmd.Name() {
		case "ls", "cp", "rm", "mv":
			return true
		}
	case "functions":
		// Function management is served by the selected BytePlus branch gateway.
		switch cmd.Name() {
		case "list", "delete", "download", "deploy":
			return true
		}
	case "secrets":
		// Function secrets are scoped to the selected BytePlus branch gateway.
		switch cmd.Name() {
		case "list", "set", "unset":
			return true
		}
	case "config":
		// Auth config commands go through the branch Auth Admin API.
		if cmd.Parent().Parent() != nil && cmd.Parent().Parent().Name() == "auth" {
			return true
		}
	case "hooks":
		// Auth hooks commands go through the branch Auth Admin API.
		if cmd.Parent().Parent() != nil && cmd.Parent().Parent().Name() == "auth" {
			return true
		}
	case "third-party":
		// Auth third-party commands go through the branch Auth Admin API.
		if cmd.Parent().Parent() != nil && cmd.Parent().Parent().Name() == "auth" {
			return true
		}
	case "api-config":
		// DATA API config commands go through the branch PostgREST Admin API.
		if cmd.Parent().Parent() != nil && cmd.Parent().Parent().Name() == "db" {
			return true
		}
	case "buckets":
		return cmd.Parent().Parent() != nil && cmd.Parent().Parent().Name() == "storage"
	case "seed":
		// Standard bucket seeding uploads objects through the branch Storage gateway.
		return cmd.Name() == "buckets"
	case "eips":
		return cmd.Parent().Parent() != nil && cmd.Parent().Parent().Name() == "endpoints" && cmd.Name() == "list"
	case "vpcs", "subnets":
		return cmd.Parent().Parent() != nil && cmd.Parent().Parent().Name() == "endpoints" && cmd.Name() == "list"
	}
	if hasCommandAncestor(cmd, "endpoints") {
		return true
	}
	return false
}

func isBytePlusProjectCommand(cmd *cobra.Command) bool {
	if cmd == nil || cmd.Parent() == nil || cmd.Parent().Name() != "projects" {
		return false
	}
	switch cmd.Name() {
	case "list", "search":
		return true
	default:
		return false
	}
}

func hasCommandAncestor(cmd *cobra.Command, name string) bool {
	for current := cmd.Parent(); current != nil; current = current.Parent() {
		if current.Name() == name {
			return true
		}
	}
	return false
}

func isBytePlusRemoteDataPlaneCommand(cmd *cobra.Command) bool {
	if cmd == nil {
		return false
	}
	if isBytePlusInspectCommand(cmd) {
		return true
	}
	switch commandPathKey(cmd) {
	case "db query",
		"db advisors",
		"db connection-string",
		"db api-config get",
		"db api-config set",
		"gen types",
		"storage ls",
		"storage cp",
		"storage rm",
		"storage mv",
		"storage buckets list",
		"storage buckets get",
		"storage buckets create",
		"storage buckets update",
		"storage buckets delete",
		"seed buckets",
		"functions list",
		"functions delete",
		"functions download",
		"functions deploy",
		"secrets list",
		"secrets set",
		"secrets unset",
		"auth config get",
		"auth config set",
		"auth hooks get",
		"auth hooks set",
		"auth third-party list",
		"auth third-party add",
		"auth third-party remove",
		"auth third-party sync":
		return true
	default:
		return false
	}
}

func commandPathKey(cmd *cobra.Command) string {
	var parts []string
	for current := cmd; current != nil; current = current.Parent() {
		parts = append(parts, current.Name())
	}
	for left, right := 0, len(parts)-1; left < right; left, right = left+1, right-1 {
		parts[left], parts[right] = parts[right], parts[left]
	}
	if len(parts) > 1 && !isKnownCommandPathRoot(parts[0]) {
		parts = parts[1:]
	}
	return strings.Join(parts, " ")
}

func isKnownCommandPathRoot(name string) bool {
	switch name {
	case "auth", "db", "functions", "gen", "secrets", "storage":
		return true
	default:
		return false
	}
}

func commandDepth(cmd *cobra.Command) int {
	depth := 0
	for current := cmd; current != nil && current.HasParent(); current = current.Parent() {
		depth++
	}
	return depth
}

func printBytePlusDebugProfile() {
	region := byteplus.RegionSetting()
	session := "no session"
	if byteplus.HasCredentialsEnv() {
		session = "authenticated"
	}
	fmt.Fprintf(os.Stderr, "Using region %s (%s)\n", region, session)
}

var experimental = []*cobra.Command{
	// BytePlus currently has no equivalent API for Supabase network bans.
	// Keep the original command implementation for reference, but do not register
	// or gate it as an experimental command in the BytePlus CLI.
	// bansCmd,
	sslEnforcementCmd,
	genKeysCmd,
	dbDeclarativeCmd,
}

func IsExperimental(cmd *cobra.Command) bool {
	for _, exp := range experimental {
		if cmd == exp || cmd.Parent() == exp {
			return true
		}
	}
	return false
}

var (
	sentryOpts = sentry.ClientOptions{
		Dsn:        utils.SentryDsn,
		Release:    utils.Version,
		ServerName: "<redacted>",
		// Set TracesSampleRate to 1.0 to capture 100%
		// of transactions for performance monitoring.
		// We recommend adjusting this value in production,
		TracesSampleRate: 1.0,
	}

	createTicket bool
	rootProfile  string

	rootCmd = newRootCommand()
)

func newRootCommand() *cobra.Command {
	root := &cobra.Command{
		Use:     cliDisplayName,
		Short:   "BytePlus Supabase CLI " + utils.Version,
		Version: utils.Version,
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			if IsExperimental(cmd) && !viper.GetBool("EXPERIMENTAL") {
				return utils.NewValidationError("must set the --experimental flag to run this command")
			}
			cmd.SilenceUsage = true
			// Load profile before changing workdir
			ctx, _ := signal.NotifyContext(cmd.Context(), os.Interrupt)
			fsys := afero.NewOsFs()
			isBytePlusRemoteDataPlane := isBytePlusRemoteDataPlaneCommand(cmd)
			isBytePlusCommand := isBytePlusManagementCommand(cmd) || isBytePlusRemoteDataPlane
			if !isBytePlusCommand {
				if err := utils.LoadProfile(ctx, fsys); err != nil {
					return err
				}
			}
			if err := utils.ChangeWorkDir(fsys); err != nil {
				return err
			}
			// Add common flags
			if IsManagementAPI(cmd) {
				if err := promptLogin(ctx, cmd, fsys); err != nil {
					return err
				}
				if cmd.Flags().Lookup("workspace-id") != nil && !isBytePlusCommand {
					if err := flags.ParseProjectRef(ctx, fsys); err != nil {
						return err
					}
				}
			}
			// Pages and remote data-plane commands resolve linked targets with
			// AIDAP. Explicit DB URLs retain the original PostgreSQL parser.
			if shouldParseDatabaseConfig(cmd) {
				if err := flags.ParseDatabaseConfig(ctx, cmd.Flags(), fsys); err != nil {
					return err
				}
			}
			// Prepare context
			if viper.GetBool("DEBUG") {
				http.DefaultTransport = debug.NewTransport()
				fmt.Fprintln(os.Stderr, cmd.Root().Short)
				// Only BytePlus/BytePlus commands have a meaningful remote
				// profile to report. Local-dev commands (functions new, gen,
				// docker-backed db) always resolve to the hardcoded upstream
				// default profile, so printing its host only leaks the upstream
				// "supabase.co" brand without adding diagnostic value.
				if isBytePlusCommand {
					printBytePlusDebugProfile()
				}
			}
			isTTY := telemetryIsTTY()
			isCI := telemetryIsCI()
			isAgent := telemetryIsAgent()
			envSignals := telemetryEnvSignals()
			var service *telemetry.Service
			{
				telemetryService, telemetryErr := telemetry.NewService(fsys, telemetry.Options{
					Now:        time.Now,
					IsTTY:      isTTY,
					IsCI:       isCI,
					IsAgent:    isAgent,
					EnvSignals: envSignals,
					CLIName:    utils.Version,
				})
				service = telemetryService
				if telemetryErr != nil {
					fmt.Fprintln(utils.GetDebugLogger(), telemetryErr)
				} else {
					ctx = telemetry.WithService(ctx, service)
				}
			}
			if service != nil {
				var stitchOnce sync.Once
				utils.OnGotrueID = func(gotrueID string) {
					if service.NeedsIdentityStitch() {
						stitchOnce.Do(func() {
							if err := service.StitchLogin(gotrueID); err != nil {
								fmt.Fprintln(utils.GetDebugLogger(), err)
							}
						})
					}
				}
			}
			ctx = telemetry.WithCommandContext(ctx, commandAnalyticsContext(cmd))
			cmd.SetContext(ctx)
			// Setup sentry last to ignore errors from parsing cli flags
			apiHost, err := url.Parse(utils.GetSupabaseAPIHost())
			if err != nil {
				return err
			}
			sentryOpts.Environment = apiHost.Host
			return sentry.Init(sentryOpts)
		},
		SilenceErrors: true,
	}
	configureRootCommand(root)
	return root
}
func Execute() {
	defer recoverAndExit()
	if err := validateCompletionArgs(os.Args[1:]); err != nil {
		panic(err)
	}
	if structuredOutputRequested() {
		rootCmd.SilenceUsage = true
	}
	startedAt := time.Now()
	executedCmd, err := rootCmd.ExecuteC()
	if executedCmd != nil {
		if service := telemetry.FromContext(executedCmd.Context()); service != nil {
			ensureProjectGroupsCached(executedCmd.Context(), service)
			_ = service.Capture(executedCmd.Context(), telemetry.EventCommandExecuted, map[string]any{
				telemetry.PropExitCode:   exitCode(err),
				telemetry.PropDurationMs: time.Since(startedAt).Milliseconds(),
			}, nil)
			_ = service.Close()
		}
	}
	if err != nil {
		panic(err)
	}
	// Check upgrade last because --version flag is initialised after execute.
	var version string
	{
		ctx := rootCmd.Context()
		if executedCmd != nil {
			ctx = executedCmd.Context()
		}
		if version, err = checkUpgrade(ctx, afero.NewOsFs()); err != nil {
			fmt.Fprintln(utils.GetDebugLogger(), err)
		}
	}
	// Only nag real release builds. A dev/local build has no stamped version
	// (utils.Version == ""); IsNewer treats that as "outdated", so without this
	// guard a local build ahead of the published release would be told to
	// "update" to an older version. `update --check` still works explicitly.
	if utils.Version != "" && (executedCmd == nil || executedCmd.Name() != "update") && update.IsNewer(version, utils.Version) {
		fmt.Fprintln(os.Stderr, suggestUpgrade(version))
	}
	if len(utils.CmdSuggestion) > 0 {
		fmt.Fprintln(os.Stderr, utils.CmdSuggestion)
	}
}

func validateCompletionArgs(args []string) error {
	for index, arg := range args {
		if arg != "completion" {
			continue
		}
		for _, candidate := range args[index+1:] {
			if strings.HasPrefix(candidate, "-") {
				continue
			}
			switch candidate {
			case "bash", "fish", "powershell", "zsh", "help":
				return nil
			default:
				return errors.Errorf("invalid argument %q for \"completion\"; expected bash, fish, powershell, or zsh", candidate)
			}
		}
		return nil
	}
	return nil
}

// ensureProjectGroupsCached populates the telemetry linked-project cache when
// a project ref is available but no cache exists. This ensures org/project
// PostHog groups are attached to all CLI events, not just those after `byteplus-supabase-cli link`.
//
// Does not overwrite an existing cache — `byteplus-supabase-cli link` is the authoritative source.
// Checks auth before calling the API to avoid the log.Fatalln in GetSupabase().
func ensureProjectGroupsCached(ctx context.Context, service *telemetry.Service) {
	ref := flags.Target.ProjectID
	if ref == "" {
		return
	}
	fsys := afero.NewOsFs()
	if telemetry.HasLinkedProject(fsys) {
		return
	}
	if _, err := utils.LoadAccessTokenFS(fsys); err != nil {
		return
	}
	resp, err := utils.GetSupabase().V1GetProjectWithResponse(ctx, ref)
	if err != nil {
		fmt.Fprintln(utils.GetDebugLogger(), err)
		return
	}
	if resp.JSON200 == nil {
		return
	}
	telemetry.CacheProjectAndIdentifyGroups(*resp.JSON200, service, fsys)
}

func exitCode(err error) int {
	if err != nil {
		return 1
	}
	return 0
}

func checkUpgrade(ctx context.Context, fsys afero.Fs) (string, error) {
	if shouldFetchRelease(fsys) {
		version, err := release.DefaultClient().GetLatestVersion(ctx)
		if exists, _ := afero.DirExists(fsys, utils.SupabaseDirPath); exists {
			// If user is offline, write an empty file to skip subsequent checks
			err = utils.WriteFile(utils.CliVersionPath, []byte(version), fsys)
		}
		return version, err
	}
	version, err := afero.ReadFile(fsys, utils.CliVersionPath)
	if err != nil {
		return "", errors.Errorf("failed to read cli version: %w", err)
	}
	return string(version), nil
}

func shouldFetchRelease(fsys afero.Fs) bool {
	// Always fetch latest release when using --version flag
	if vf := rootCmd.Flag("version"); vf != nil && vf.Changed {
		return true
	}
	if fi, err := fsys.Stat(utils.CliVersionPath); err == nil {
		expiry := fi.ModTime().Add(time.Hour * 10)
		// Skip if last checked is less than 10 hours ago
		return time.Now().After(expiry)
	}
	return true
}

func suggestUpgrade(version string) string {
	command := cliDisplayName + " update"
	installed := utils.Version
	if installed == "" {
		installed = "dev"
	}
	return fmt.Sprintf(`A new version of BytePlus Supabase CLI is available: %s (currently installed v%s)
Update with: %s`, utils.Yellow(version), installed, utils.Bold(command))
}

func recoverAndExit() {
	err := recover()
	if err == nil {
		return
	}
	var msg string
	switch err := err.(type) {
	case string:
		msg = err
	case error:
		msg = err.Error()
		setInputErrorSuggestion(msg)
		applyAuthSDKErrorPresentation(err)
		if authDetail, ok := classifyAuthSDKError(err); ok {
			msg = authDetail.Message
		}
		if e, ok := err.(*errors.Error); ok && viper.GetBool("DEBUG") {
			fmt.Fprintln(os.Stderr, string(e.Stack()))
		}
		if details := byteplus.BytePlusErrorDetailsFromErr(err); !details.Empty() {
			msg = appendBytePlusErrorDetails(msg, details)
		}
	default:
		msg = fmt.Sprintf("%#v", err)
	}
	if format := requestedStructuredOutputFormat(); format != "" {
		if emitStructuredError(err, msg, format) {
			os.Exit(1)
		}
	}
	// Log error to console
	fmt.Fprintln(os.Stderr, utils.Red(msg))
	if len(utils.CmdSuggestion) > 0 {
		fmt.Fprintln(os.Stderr, utils.CmdSuggestion)
	}
	// Report error to sentry
	if createTicket && len(utils.SentryDsn) > 0 {
		sentry.ConfigureScope(addSentryScope)
		eventId := sentry.CurrentHub().Recover(err)
		if eventId != nil && sentry.Flush(2*time.Second) {
			fmt.Fprintln(os.Stderr, "Sent crash report:", *eventId)
			fmt.Fprintln(os.Stderr, "Quote the crash ID above when filing a bug report: https://github.com/byteplus-sdk/byteplus-supabase-cli/issues/new/choose")
		}
	}
	os.Exit(1)
}

func setInputErrorSuggestion(message string) {
	switch {
	case strings.HasPrefix(message, "unknown command"):
		if strings.Contains(message, "\n\nDid you mean this?\n") {
			utils.CmdSuggestion = fmt.Sprintf(
				"Use the suggested command above, or run %s --help.",
				cliDisplayName,
			)
		} else {
			utils.CmdSuggestion = fmt.Sprintf(
				"Run %s --help to see available commands.",
				cliDisplayName,
			)
		}
	case strings.HasPrefix(message, "unknown flag:"):
		if commandPath := commandPathFromArgs(os.Args[1:]); commandPath != "" {
			utils.CmdSuggestion = fmt.Sprintf(
				"Run %s %s --help.",
				cliDisplayName,
				commandPath,
			)
		} else {
			utils.CmdSuggestion = fmt.Sprintf(
				"Run %s --help to see available options.",
				cliDisplayName,
			)
		}
	case strings.HasPrefix(message, "accepts "),
		strings.HasPrefix(message, "requires "),
		strings.HasPrefix(message, "invalid argument"),
		strings.HasPrefix(message, "--output "):
		utils.CmdSuggestion = fmt.Sprintf(
			"Run %s --help to check the command arguments.",
			cliDisplayName,
		)
	case strings.HasPrefix(message, "failed to change workdir:"):
		utils.CmdSuggestion = "Create the directory with `mkdir -p`, or rerun without --workdir."
	}
}

func commandPathFromArgs(args []string) string {
	var path []string
	command := rootCmd
	for index := 0; index < len(args); index++ {
		arg := args[index]
		if strings.HasPrefix(arg, "-") {
			if !strings.Contains(arg, "=") && flagTakesValue(arg) {
				index++
			}
			continue
		}
		next := findSubcommand(command, arg)
		if next == nil {
			break
		}
		path = append(path, next.Name())
		command = next
	}
	return strings.Join(path, " ")
}

func flagTakesValue(arg string) bool {
	switch arg {
	case "--output", "-o", "--profile", "--project-id", "--workdir", "--agent":
		return true
	default:
		return false
	}
}

func findSubcommand(parent *cobra.Command, name string) *cobra.Command {
	for _, child := range parent.Commands() {
		if child.Name() == name {
			return child
		}
		for _, alias := range child.Aliases {
			if alias == name {
				return child
			}
		}
	}
	return nil
}

func structuredOutputRequested() bool {
	return requestedStructuredOutputFormat() != ""
}

func requestedStructuredOutputFormat() string {
	if format := utils.OutputFormat.Value; format == utils.OutputJson ||
		format == utils.OutputYaml || format == utils.OutputToml || format == utils.OutputEnv ||
		format == utils.OutputCsv || format == utils.OutputTsv {
		return format
	}
	args := os.Args[1:]
	for index, arg := range args {
		format := ""
		switch {
		case strings.HasPrefix(arg, "--output="):
			format = strings.TrimPrefix(arg, "--output=")
		case strings.HasPrefix(arg, "-o="):
			format = strings.TrimPrefix(arg, "-o=")
		case (arg == "--output" || arg == "-o") && index+1 < len(args):
			format = args[index+1]
		}
		switch format {
		case utils.OutputJson, utils.OutputYaml, utils.OutputToml, utils.OutputEnv, utils.OutputCsv, utils.OutputTsv:
			return format
		}
	}
	return ""
}

type cliErrorEnvelope struct {
	OK    bool           `json:"ok"`
	Error cliErrorDetail `json:"error"`
}

type cliErrorDetail struct {
	Type       string `json:"type"`
	Message    string `json:"message"`
	Suggestion string `json:"suggestion,omitempty"`
	Retryable  bool   `json:"retryable,omitempty"`
	RequestID  string `json:"request_id,omitempty"`
	StatusCode string `json:"status_code,omitempty"`
	ErrorCode  string `json:"error_code,omitempty"`
}

type byteplusAuthError struct {
	kind    error
	message string
}

func (e *byteplusAuthError) Error() string {
	return e.message
}

func (e *byteplusAuthError) Unwrap() error {
	return e.kind
}

func emitStructuredError(recovered any, message, format string) bool {
	detail := classifyCLIError(recovered, message)
	payload := cliErrorEnvelope{Error: detail}
	if err := utils.EncodeOutput(format, os.Stdout, payload); err != nil {
		return false
	}
	return true
}

func classifyCLIError(recovered any, message string) cliErrorDetail {
	detail := cliErrorDetail{
		Type:    "error",
		Message: message,
	}
	if strings.HasPrefix(message, "unknown flag:") ||
		strings.HasPrefix(message, "unknown command") ||
		strings.HasPrefix(message, "accepts ") ||
		strings.HasPrefix(message, "requires ") ||
		strings.HasPrefix(message, "--output ") {
		detail.Type = "invalid_argument"
		detail.Suggestion = utils.CmdSuggestion
	}
	if err, ok := recovered.(error); ok {
		// Pure client-side validation failures (bad flag values, missing
		// arguments, mutually exclusive options) are invalid input, not request
		// failures. Classify them as such and never attach the --debug hint.
		if errors.Is(err, utils.ErrValidation) {
			detail.Type = "invalid_argument"
			detail.Suggestion = utils.CmdSuggestion
			return detail
		}
		if errors.Is(err, utils.ErrEnvNotSupported) {
			detail.Type = "invalid_argument"
			detail.Suggestion = "Use --output json, --output yaml, or --output toml for structured command output."
			return detail
		}
		// A Pages project that stayed in a transition state is a retryable
		// condition, not an upstream failure: report it as its own category so
		// callers do not mistake the readiness timeout for a gateway error.
		if byteplus.IsPagesResourceBusy(err) {
			detail.Type = "pages_resource_busy"
			detail.Retryable = true
			detail.Suggestion = "Wait for the Pages project to finish provisioning, then re-run the command."
			return detail
		}
		var statusErr *byteplus.StatusError
		if errors.As(err, &statusErr) {
			detail.Type = "upstream_error"
		}
		if authDetail, ok := classifyAuthSDKError(err); ok {
			authDetail.RequestID = ""
			authDetail.StatusCode = ""
			var sdkErr bytepluserr.RequestFailure
			if errors.As(err, &sdkErr) {
				authDetail.ErrorCode = sdkErr.Code()
				if sdkErr.StatusCode() != 0 {
					authDetail.StatusCode = fmt.Sprintf("%d", sdkErr.StatusCode())
				}
			}
			details := byteplus.BytePlusErrorDetailsFromErr(err)
			if details.RequestID != "" {
				authDetail.RequestID = details.RequestID
			}
			return authDetail
		}
		if errors.Is(err, byteplus.ErrNotLoggedIn) {
			detail.Type = "session_expired"
			detail.Message = "Your BytePlus session has expired or is missing."
			detail.Suggestion = "Run:\n  byteplus-supabase-cli login"
			if authErr, ok := err.(*byteplusAuthError); ok {
				detail.Message = authErr.message
			}
		}
		details := byteplus.BytePlusErrorDetailsFromErr(err)
		detail.RequestID = details.RequestID
		detail.StatusCode = details.StatusCode
		detail.ErrorCode = details.ErrorCode
	}
	return detail
}

func classifyAuthSDKError(err error) (cliErrorDetail, bool) {
	var sdkErr bytepluserr.Error
	if !errors.As(err, &sdkErr) {
		return cliErrorDetail{}, false
	}
	detail := cliErrorDetail{
		Type:      "auth_error",
		Message:   err.Error(),
		Retryable: true,
	}
	switch sdkErr.Code() {
	case "RequestCanceled", "RequestTimeout", "Timeout":
		detail.Type = "timeout"
		detail.Message = "BytePlus authentication timed out while contacting the service."
		detail.Suggestion = "Retry the command if the problem persists."
		detail.Retryable = true
	case "Canceled", "Abort":
		detail.Type = "cancelled"
		detail.Message = "BytePlus authentication was cancelled."
		detail.Retryable = false
	case "Unauthenticated", "Unauthorized", "InvalidCredential":
		detail.Type = "session_expired"
		detail.Message = "Your BytePlus session has expired or is missing."
		detail.Suggestion = "Run:\n  byteplus-supabase-cli login"
	case "UnsupportedRegion", "UnsupportedSite":
		detail.Type = "unsupported_site"
		detail.Message = "The selected BytePlus site is not supported."
		detail.Suggestion = "Use the official BytePlus Console/AIDAP credential flow."
	case "AuthSiteMismatch":
		detail.Type = "auth_site_mismatch"
		detail.Message = "The stored BytePlus session does not belong to the selected site."
		detail.Suggestion = "Clear the configured BytePlus AIDAP credential and follow the official Console flow."
	case "HTTPError", "RequestFailure":
		detail.Type = "auth_http_error"
		detail.Message = "BytePlus authentication returned an HTTP error."
		detail.Suggestion = "Retry the command if the problem persists."
	case "RuntimeError":
		detail.Type = "auth_runtime_error"
		detail.Message = "BytePlus authentication could not complete the operation."
		detail.Suggestion = "Retry the command if the problem persists."
	default:
		return cliErrorDetail{}, false
	}
	return detail, true
}

func applyAuthSDKErrorPresentation(err error) {
	detail, ok := classifyAuthSDKError(err)
	if !ok {
		return
	}
	if detail.Type == "cancelled" {
		utils.CmdSuggestion = ""
		return
	}
	if detail.Suggestion != "" {
		utils.CmdSuggestion = detail.Suggestion
	}
}

func appendBytePlusErrorDetails(msg string, details byteplus.ErrorDetails) string {
	var b strings.Builder
	b.WriteString(msg)
	if details.RequestID != "" {
		fmt.Fprintf(&b, "\nRequest ID: %s", details.RequestID)
	}
	if details.StatusCode != "" {
		fmt.Fprintf(&b, "\nStatus Code: %s", details.StatusCode)
	}
	if details.ErrorCode != "" {
		fmt.Fprintf(&b, "\nError Code: %s", details.ErrorCode)
	}
	if details.Message != "" {
		fmt.Fprintf(&b, "\nMessage: %s", details.Message)
	}
	return b.String()
}

func configureRootCommand(root *cobra.Command) {
	cobra.OnInitialize(func() {
		viper.SetEnvPrefix("SUPABASE")
		viper.SetEnvKeyReplacer(strings.NewReplacer("-", "_"))
		viper.AutomaticEnv()
	})

	flags := root.PersistentFlags()
	flags.Bool("yes", false, "answer yes to all prompts")
	flags.Bool("debug", false, "output debug logs to stderr")
	flags.String("workdir", "", "path to a Supabase project directory")
	flags.Bool("experimental", false, "enable experimental features")
	flags.String("network-id", "", "use the specified docker network instead of a generated one")
	flags.StringVar(&rootProfile, "profile", "supabase", "use a specific profile")
	flags.Lookup("profile").DefValue = "current"
	flags.StringVar(&volcProjectName, "project-id", "", "ByteAIDAP Project ID to work in (e.g. aidap_demo). Prompts for one when omitted.")
	flags.VarP(&utils.OutputFormat, "output", "o", utils.OutputFormatDescription)
	flags.Var(&utils.DNSResolver, "dns-resolver", "lookup domain names using the specified resolver")
	// BytePlus CLI does not support public support-ticket creation yet.
	// Keep the original implementation for future integration, but do not expose the flag.
	// flags.BoolVar(&createTicket, "create-ticket", false, "create a support ticket for any CLI error")
	flags.VarP(&utils.AgentMode, "agent", "", "Override agent detection: yes, no, or auto (default auto)")
	cobra.CheckErr(viper.BindPFlags(flags))
	cobra.CheckErr(flags.MarkHidden("experimental"))
	cobra.CheckErr(flags.MarkHidden("network-id"))
	cobra.CheckErr(flags.MarkHidden("debug"))
	cobra.CheckErr(flags.MarkHidden("dns-resolver"))

	root.SetVersionTemplate("{{.Version}}\n")
	registerCommandModules(root)
	NewRuntimeCommandTree(root, ResolveRuntimeContext())
	root.SetUsageTemplate(rootUsageTemplate)
}

// rootUsageTemplate keeps the root command help grouped and concise. Detailed
// onboarding belongs in the README rather than the command listing.
const rootUsageTemplate = `Usage:{{if .Runnable}}
  {{.UseLine}}{{end}}{{if .HasAvailableSubCommands}}
  {{.CommandPath}} [command]{{end}}{{if gt (len .Aliases) 0}}

Aliases:
  {{.NameAndAliases}}{{end}}{{if .HasExample}}

Examples:
{{.Example}}{{end}}{{if .HasAvailableSubCommands}}{{$cmds := .Commands}}{{if eq (len .Groups) 0}}

Available Commands:{{range $cmds}}{{if (or .IsAvailableCommand (eq .Name "help"))}}
  {{rpad .Name .NamePadding}} {{.Short}}{{end}}{{end}}{{else}}{{range $group := .Groups}}

{{.Title}}{{range $cmds}}{{if (and (eq .GroupID $group.ID) (or .IsAvailableCommand (eq .Name "help")))}}
  {{rpad .Name .NamePadding}} {{.Short}}{{end}}{{end}}{{end}}{{if not .AllChildCommandsHaveGroup}}

Additional Commands:{{range $cmds}}{{if (and (eq .GroupID "") (or .IsAvailableCommand (eq .Name "help")))}}
  {{rpad .Name .NamePadding}} {{.Short}}{{end}}{{end}}{{end}}{{end}}{{end}}{{if .HasAvailableLocalFlags}}

Flags:
{{.LocalFlags.FlagUsages | trimTrailingWhitespaces}}{{end}}{{if .HasAvailableInheritedFlags}}

Global Flags:
{{.InheritedFlags.FlagUsages | trimTrailingWhitespaces}}{{end}}{{if .HasHelpSubCommands}}

Additional help topics:{{range .Commands}}{{if .IsAdditionalHelpTopicCommand}}
  {{rpad .CommandPath .CommandPathPadding}} {{.Short}}{{end}}{{end}}{{end}}{{if .HasAvailableSubCommands}}

Use "{{.CommandPath}} [command] --help" for more information about a command.{{end}}
`

// instantiate new rootCmd is a bit tricky with cobra, but it can be done later with the following
// approach for example: https://github.com/portworx/pxc/tree/master/cmd
func GetRootCmd() *cobra.Command {
	return rootCmd
}

func addSentryScope(scope *sentry.Scope) {
	serviceImages := utils.Config.GetServiceImages()
	imageToVersion := make(map[string]any, len(serviceImages))
	for _, image := range serviceImages {
		parts := strings.Split(image, ":")
		// Bypasses sentry's IP sanitization rule, ie. 15.1.0.147
		if net.ParseIP(parts[1]) != nil {
			imageToVersion[parts[0]] = "v" + parts[1]
		} else {
			imageToVersion[parts[0]] = parts[1]
		}
	}
	scope.SetContext("Services", imageToVersion)
	scope.SetContext("Config", map[string]any{
		"Image Registry": utils.GetRegistry(),
		"Project ID":     flags.Target.ProjectID,
	})
}
