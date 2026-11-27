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
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strings"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/byteplus"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/pagination"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/resources"
	sandboxclient "github.com/byteplus-sdk/byteplus-supabase-cli/internal/sandbox"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils/flags"
	"github.com/go-errors/errors"
	"github.com/spf13/afero"
	"github.com/spf13/cobra"
)

const (
	groupSandboxLifecycle     = "sandbox-lifecycle"
	groupSandboxExecution     = "sandbox-execution"
	groupSandboxFiles         = "sandbox-files"
	groupSandboxObservability = "sandbox-observability"
	groupSandboxQuota         = "sandbox-quota"
)

func newSandboxCmd(ctx RuntimeContext) *cobra.Command {
	_ = ctx
	command := &cobra.Command{
		GroupID: groupManagementAPI,
		Use:     "sandbox",
		Short:   "Manage Supabase Sandboxes",
		Long: `Manage Supabase Sandboxes in a workspace branch.

Lifecycle, list and quota operations go through the ByteAIDAP management API.
Exec, file, code and port operations run against the branch data-plane proxy.`,
	}
	base := CommandSpec{
		Plane:     PlaneControl,
		Resources: resources.ResourceRequirement{Project: resources.Required, Workspace: resources.Required, Branch: resources.Optional},
	}
	ApplyCommandSpec(command, base.withMutation(MutationWriteCapable))
	command.AddGroup(
		&cobra.Group{ID: groupSandboxLifecycle, Title: "Lifecycle:"},
		&cobra.Group{ID: groupSandboxExecution, Title: "Execution:"},
		&cobra.Group{ID: groupSandboxFiles, Title: "Files and Code:"},
		&cobra.Group{ID: groupSandboxObservability, Title: "Observability and Networking:"},
		&cobra.Group{ID: groupSandboxQuota, Title: "Quota:"},
	)
	addSpecCommands(command, []specCommand{
		{newSandboxListCmd(), base.withMutation(MutationReadOnly)},
		{newSandboxInfoCmd(), base.withMutation(MutationReadOnly)},
		{newSandboxCreateCmd(), base.withMutation(MutationReversible).withConfirmation()},
		{newSandboxKillCmd(), base.withMutation(MutationDestructive).withConfirmation()},
		{newSandboxTimeoutCmd(), base.withMutation(MutationReversible)},
		{newSandboxConnectCmd(), base.withMutation(MutationWriteCapable)},
		{newSandboxExecCmd(), base.withMutation(MutationWriteCapable)},
		{newSandboxCodeCmd(), base.withMutation(MutationWriteCapable)},
		{newSandboxFilesCmd(), base.withMutation(MutationWriteCapable)},
		{newSandboxPortCmd(), base.withMutation(MutationReadOnly)},
		{newSandboxProcessCmd(), base.withMutation(MutationWriteCapable)},
		{newSandboxHealthCmd(), base.withMutation(MutationReadOnly)},
		{newSandboxLogsCmd(), base.withMutation(MutationReadOnly)},
		{newSandboxMetricsCmd(), base.withMutation(MutationReadOnly)},
		{newSandboxQuotaCmd(), base.withMutation(MutationWriteCapable)},
	})
	return command
}

func sandboxTargetFlags(command *cobra.Command) {
	command.Flags().StringVar(&flags.Target.WorkspaceID, "workspace-id", "", "Workspace ID. Prompts for one when omitted.")
	command.Flags().StringVar(&flags.Target.BranchID, "branch-id", "", "Branch ID. Defaults to the workspace default branch.")
	command.Flags().String("sandbox-access-token", "", "Sandbox envd access token; defaults to SANDBOX_ACCESS_TOKEN.")
}

// sandboxTarget is the resolved workspace/branch scope for a sandbox command.
type sandboxTarget struct {
	WorkspaceID string
	BranchID    string
}

// resolveSandboxTarget resolves the workspace and branch that scope a sandbox
// command. The default branch is resolved eagerly because the management API
// requires a BranchId and the data plane is branch-scoped.
func resolveSandboxTarget(cmd *cobra.Command) (sandboxTarget, error) {
	workspaceID, err := cmd.Flags().GetString("workspace-id")
	if err != nil {
		return sandboxTarget{}, err
	}
	workspaceID = strings.TrimSpace(workspaceID)
	if workspaceID == "" {
		if err := loadOrPromptBytePlusProjectRef(cmd.Context(), afero.NewOsFs(), "Which workspace do you want to use?"); err != nil {
			return sandboxTarget{}, err
		}
		workspaceID = strings.TrimSpace(flags.Target.WorkspaceID)
	}
	if workspaceID == "" {
		return sandboxTarget{}, utils.NewValidationError("missing required flag: --workspace-id")
	}
	branchID, err := cmd.Flags().GetString("branch-id")
	if err != nil {
		return sandboxTarget{}, err
	}
	client, err := newSandboxManagementClient()
	if err != nil {
		return sandboxTarget{}, err
	}
	resolvedBranch, err := client.ResolveDefaultBranchID(cmd.Context(), workspaceID, strings.TrimSpace(branchID))
	if err != nil {
		return sandboxTarget{}, err
	}
	return sandboxTarget{WorkspaceID: workspaceID, BranchID: resolvedBranch}, nil
}

func newSandboxManagementClient() (*byteplus.Client, error) {
	cfg, err := byteplus.LoadConfigFromEnv()
	if err != nil {
		return nil, err
	}
	return byteplus.NewClient(cfg), nil
}

// sandboxDataPlaneClient resolves the branch data-plane proxy and the service
// role key the sandbox proxy authenticates with.
func sandboxDataPlaneClient(cmd *cobra.Command) (sandboxclient.Client, error) {
	target, err := resolveSandboxTarget(cmd)
	if err != nil {
		return sandboxclient.Client{}, err
	}
	management, err := newSandboxManagementClient()
	if err != nil {
		return sandboxclient.Client{}, err
	}
	access, err := management.ResolvePgMetaAccess(cmd.Context(), target.WorkspaceID, target.BranchID)
	if err != nil {
		return sandboxclient.Client{}, err
	}
	accessToken, _ := cmd.Flags().GetString("sandbox-access-token")
	if strings.TrimSpace(accessToken) == "" {
		accessToken = strings.TrimSpace(os.Getenv("SANDBOX_ACCESS_TOKEN"))
	}
	return sandboxclient.Client{
		BaseURL:     access.BaseURL,
		Token:       access.ServiceRoleKey,
		AccessToken: strings.TrimSpace(accessToken),
		Attribution: byteplus.AttributionConfig(),
	}, nil
}

func sandboxControlClient(cmd *cobra.Command) (sandboxclient.ControlClient, sandboxTarget, error) {
	target, err := resolveSandboxTarget(cmd)
	if err != nil {
		return sandboxclient.ControlClient{}, sandboxTarget{}, err
	}
	management, err := newSandboxManagementClient()
	if err != nil {
		return sandboxclient.ControlClient{}, sandboxTarget{}, err
	}
	return sandboxclient.NewControlClient(management), target, nil
}

func writeSandboxOutput(cmd *cobra.Command, value any) error {
	return utils.EncodeOutput(utils.OutputFormat.Value, cmd.OutOrStdout(), value)
}

func newSandboxListCmd() *cobra.Command {
	var limit, offset int
	var states []string
	var metadata []string
	command := &cobra.Command{
		GroupID: groupSandboxLifecycle,
		Use:     "list",
		Short:   "List Sandboxes in a workspace branch",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := sandboxDataPlaneClient(cmd)
			if err != nil {
				return err
			}
			result, err := client.ListSandboxes(cmd.Context(), sandboxclient.SandboxListOptions{Limit: limit, Offset: offset})
			if err != nil {
				return err
			}
			var resultMap map[string]interface{}
			if err := json.Unmarshal(result, &resultMap); err != nil {
				return err
			}
			if len(states) == 0 && len(metadata) == 0 {
				return writeMapListPage(cmd, resultMap, "Sandboxes", offset, limit, "Sandboxes", "sandboxes", "Items", "items")
			}
			filtered := filterSandboxRows(resultMap, states, metadata)
			return writeMapListPage(cmd, filtered, "Sandboxes", offset, limit, "Sandboxes", "sandboxes", "Items", "items")
		},
	}
	sandboxTargetFlags(command)
	command.Flags().IntVar(&limit, "limit", 10, "Maximum number of Sandboxes to return.")
	command.Flags().IntVar(&offset, "offset", 0, "Number of Sandboxes to skip.")
	command.Flags().StringSliceVar(&states, "state", nil, "Only show Sandboxes in these states.")
	command.Flags().StringArrayVar(&metadata, "metadata", nil, "Only show Sandboxes with this metadata, in key=value format; repeatable.")
	return command
}

// filterSandboxRows applies the client-side filters the management API does not
// accept, keeping the response envelope shape intact.
func filterSandboxRows(result map[string]interface{}, states, metadata []string) map[string]interface{} {
	rows, ok := result["Sandboxes"].([]interface{})
	if !ok {
		return result
	}
	wantedStates := map[string]bool{}
	for _, state := range states {
		if trimmed := strings.TrimSpace(state); trimmed != "" {
			wantedStates[strings.ToLower(trimmed)] = true
		}
	}
	wantedMetadata, _ := parseSandboxKeyValues(metadata, "--metadata")
	kept := make([]interface{}, 0, len(rows))
	for _, row := range rows {
		item, ok := row.(map[string]interface{})
		if !ok {
			continue
		}
		if len(wantedStates) > 0 {
			state, _ := item["State"].(string)
			if !wantedStates[strings.ToLower(strings.TrimSpace(state))] {
				continue
			}
		}
		if len(wantedMetadata) > 0 {
			actual, _ := item["Metadata"].(map[string]interface{})
			matched := true
			for key, value := range wantedMetadata {
				if current, ok := actual[key]; !ok || fmt.Sprint(current) != value {
					matched = false
					break
				}
			}
			if !matched {
				continue
			}
		}
		kept = append(kept, item)
	}
	out := make(map[string]interface{}, len(result))
	for key, value := range result {
		out[key] = value
	}
	out["Sandboxes"] = kept
	out["Total"] = len(kept)
	return out
}

func newSandboxInfoCmd() *cobra.Command {
	var sandboxID string
	command := &cobra.Command{
		GroupID: groupSandboxLifecycle,
		Use:     "info",
		Short:   "Show Sandbox information",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := sandboxDataPlaneClient(cmd)
			if err != nil {
				return err
			}
			result, err := client.ListSandboxes(cmd.Context(), sandboxclient.SandboxListOptions{SandboxID: strings.TrimSpace(sandboxID), Limit: 1})
			if err != nil {
				return err
			}
			return writeSandboxOutput(cmd, result)
		},
	}
	sandboxTargetFlags(command)
	command.Flags().StringVar(&sandboxID, "sandbox-id", "", "Sandbox ID.")
	_ = command.MarkFlagRequired("sandbox-id")
	return command
}

func newSandboxCreateCmd() *cobra.Command {
	var templateID, templateName string
	var timeout int
	var secure, allowInternet bool
	var metadata, envVars []string
	command := &cobra.Command{
		GroupID: groupSandboxLifecycle,
		Use:     "create",
		Short:   "Create a Sandbox from a template",
		Args:    cobra.NoArgs,
		PreRunE: func(cmd *cobra.Command, args []string) error {
			if strings.TrimSpace(templateID) == "" && strings.TrimSpace(templateName) == "" {
				return utils.NewValidationError("one of --template-id or --template-name is required")
			}
			if strings.TrimSpace(templateID) != "" && strings.TrimSpace(templateName) != "" {
				return utils.NewValidationError("--template-id and --template-name cannot be combined")
			}
			if timeout < 0 {
				return utils.NewValidationError("--timeout must be non-negative")
			}
			if _, err := parseSandboxKeyValues(metadata, "--metadata"); err != nil {
				return err
			}
			if _, err := parseSandboxKeyValues(envVars, "--env"); err != nil {
				return err
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			template, err := resolveSandboxTemplate(cmd, templateID, templateName)
			if err != nil {
				return err
			}
			metadataValues, _ := parseSandboxKeyValues(metadata, "--metadata")
			envValues, _ := parseSandboxKeyValues(envVars, "--env")
			client, err := sandboxDataPlaneClient(cmd)
			if err != nil {
				return err
			}
			result, err := client.Create(cmd.Context(), sandboxclient.CreateRequest{
				TemplateID:          template,
				Timeout:             timeout,
				Secure:              &secure,
				AllowInternetAccess: &allowInternet,
				Metadata:            metadataValues,
				EnvVars:             envValues,
			})
			if err != nil {
				return err
			}
			return writeSandboxOutput(cmd, result)
		},
	}
	sandboxTargetFlags(command)
	command.Flags().StringVar(&templateID, "template-id", "", "Sandbox template ID.")
	command.Flags().StringVar(&templateName, "template-name", "", "Sandbox template name; resolved by the data plane.")
	command.Flags().IntVar(&timeout, "timeout", 900, "Sandbox lifetime in seconds.")
	command.Flags().BoolVar(&secure, "secure", false, "Require the envd access token for data-plane calls.")
	command.Flags().BoolVar(&allowInternet, "allow-internet", true, "Allow outbound internet access from the Sandbox.")
	command.Flags().StringArrayVar(&metadata, "metadata", nil, "Sandbox metadata in key=value format; repeatable.")
	command.Flags().StringArrayVar(&envVars, "env", nil, "Environment variable in key=value format; repeatable.")
	return command
}

// resolveSandboxTemplate turns a template ID into the template name the data
// plane expects. A name is passed through untouched.
func resolveSandboxTemplate(cmd *cobra.Command, templateID, templateName string) (string, error) {
	templateID = strings.TrimSpace(templateID)
	templateName = strings.TrimSpace(templateName)
	if templateID == "" {
		return templateName, nil
	}
	access, err := resolveSandboxTarget(cmd)
	if err != nil {
		return "", err
	}
	client, access, err := sandboxControlClient(cmd)
	if err != nil {
		return "", err
	}
	result, err := client.DescribeTemplates(cmd.Context(), byteplus.DescribeSandboxTemplatesParams{
		WorkspaceID: access.WorkspaceID,
		BranchID:    access.BranchID,
	})
	if err != nil {
		return "", err
	}
	rawTemplates, _ := result["Templates"].([]interface{})
	for _, raw := range rawTemplates {
		template, ok := raw.(map[string]interface{})
		if !ok {
			continue
		}
		availableID, _ := template["TemplateId"].(string)
		if !strings.EqualFold(templateID, strings.TrimSpace(availableID)) {
			continue
		}
		name, _ := template["TemplateName"].(string)
		if strings.TrimSpace(name) == "" {
			return "", errors.Errorf("template ID %q has no usable template name", templateID)
		}
		return strings.TrimSpace(name), nil
	}
	return "", errors.Errorf("template ID %q was not found", templateID)
}

func newSandboxKillCmd() *cobra.Command {
	var sandboxIDs []string
	command := &cobra.Command{
		GroupID: groupSandboxLifecycle,
		Use:     "kill [sandbox-id...]",
		Short:   "Stop one or more Sandboxes",
		Args:    cobra.ArbitraryArgs,
		PreRunE: func(cmd *cobra.Command, args []string) error {
			sandboxIDs = append(sandboxIDs, args...)
			if len(sandboxIDs) == 0 {
				return utils.NewValidationError("provide at least one Sandbox ID")
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := requireSandboxConfirmation(cmd); err != nil {
				return err
			}
			client, err := sandboxDataPlaneClient(cmd)
			if err != nil {
				return err
			}
			items := make([]map[string]any, 0, len(sandboxIDs))
			failed := 0
			for _, sandboxID := range sandboxIDs {
				result, killErr := client.Delete(cmd.Context(), sandboxID)
				item := map[string]any{"sandbox_id": sandboxID, "success": killErr == nil}
				if killErr != nil {
					failed++
					item["error"] = killErr.Error()
				} else if len(bytes.TrimSpace(result)) > 0 {
					item["result"] = json.RawMessage(result)
				}
				items = append(items, item)
			}
			summary := map[string]any{
				"requested": len(sandboxIDs),
				"killed":    len(sandboxIDs) - failed,
				"failed":    failed,
				"items":     items,
			}
			if err := writeSandboxOutput(cmd, summary); err != nil {
				return err
			}
			if failed > 0 {
				return errors.Errorf("%d Sandbox kill operations failed", failed)
			}
			return nil
		},
	}
	sandboxTargetFlags(command)
	command.Flags().StringSliceVar(&sandboxIDs, "sandbox-id", nil, "Sandbox ID; repeatable. Positional IDs are also accepted.")
	return command
}

func newSandboxTimeoutCmd() *cobra.Command {
	var sandboxID string
	var timeout int
	command := &cobra.Command{
		GroupID: groupSandboxLifecycle,
		Use:     "timeout",
		Short:   "Set Sandbox timeout",
		Args:    cobra.NoArgs,
		PreRunE: func(cmd *cobra.Command, args []string) error {
			if timeout < 0 {
				return utils.NewValidationError("--timeout must be non-negative")
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := sandboxDataPlaneClient(cmd)
			if err != nil {
				return err
			}
			result, err := client.Timeout(cmd.Context(), sandboxID, timeout)
			if err != nil {
				return err
			}
			return writeSandboxOutput(cmd, result)
		},
	}
	sandboxTargetFlags(command)
	command.Flags().StringVar(&sandboxID, "sandbox-id", "", "Sandbox ID.")
	command.Flags().IntVar(&timeout, "timeout", 900, "Sandbox lifetime in seconds.")
	_ = command.MarkFlagRequired("sandbox-id")
	return command
}

func newSandboxConnectCmd() *cobra.Command {
	var sandboxID string
	command := &cobra.Command{
		GroupID: groupSandboxLifecycle,
		Use:     "connect",
		Short:   "Connect to a running or paused Sandbox",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := sandboxDataPlaneClient(cmd)
			if err != nil {
				return err
			}
			result, err := client.Connect(cmd.Context(), sandboxID)
			if err != nil {
				return err
			}
			return writeSandboxOutput(cmd, result)
		},
	}
	sandboxTargetFlags(command)
	command.Flags().StringVar(&sandboxID, "sandbox-id", "", "Sandbox ID.")
	_ = command.MarkFlagRequired("sandbox-id")
	return command
}

func newSandboxExecCmd() *cobra.Command {
	var sandboxID, command string
	var commandArgs []string
	var cwd, user string
	var envVars []string
	var background bool
	cmd := &cobra.Command{
		GroupID: groupSandboxExecution,
		Use:     "exec",
		Short:   "Execute a command in a Sandbox",
		Args:    cobra.NoArgs,
		PreRunE: func(cmd *cobra.Command, args []string) error {
			if strings.TrimSpace(command) == "" {
				return utils.NewValidationError("missing required flag: --command")
			}
			if _, err := parseSandboxKeyValues(envVars, "--env"); err != nil {
				return err
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := sandboxDataPlaneClient(cmd)
			if err != nil {
				return err
			}
			envs, _ := parseSandboxKeyValues(envVars, "--env")
			result, err := client.StartProcessWithOptions(cmd.Context(), sandboxID, command, commandArgs, cwd, user, envs, background)
			if err != nil {
				return err
			}
			return writeSandboxOutput(cmd, result)
		},
	}
	sandboxTargetFlags(cmd)
	cmd.Flags().StringVar(&sandboxID, "sandbox-id", "", "Sandbox ID.")
	cmd.Flags().StringVar(&command, "command", "", "Executable command.")
	cmd.Flags().StringSliceVar(&commandArgs, "arg", nil, "Command argument; repeat the flag for multiple arguments.")
	cmd.Flags().StringVar(&cwd, "cwd", "", "Working directory inside the Sandbox.")
	cmd.Flags().StringVar(&user, "user", "user", "User to run the command as.")
	cmd.Flags().StringArrayVar(&envVars, "env", nil, "Environment variable in key=value format; repeatable.")
	cmd.Flags().BoolVar(&background, "background", false, "Start the command in the background and return immediately.")
	_ = cmd.MarkFlagRequired("sandbox-id")
	return cmd
}

func newSandboxCodeCmd() *cobra.Command {
	command := &cobra.Command{GroupID: groupSandboxFiles, Use: "code", Short: "Run code in a code-interpreter Sandbox"}
	command.AddCommand(newSandboxCodeRunCmd())
	return command
}

func newSandboxCodeRunCmd() *cobra.Command {
	var sandboxID, code, file string
	command := &cobra.Command{
		Use:   "run",
		Short: "Execute Python code",
		Args:  cobra.NoArgs,
		PreRunE: func(cmd *cobra.Command, args []string) error {
			if strings.TrimSpace(code) == "" && strings.TrimSpace(file) == "" {
				return utils.NewValidationError("one of --code or --file is required")
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			source := code
			if strings.TrimSpace(file) != "" {
				content, err := os.ReadFile(file)
				if err != nil {
					return errors.Errorf("read code file: %w", err)
				}
				source = string(content)
			}
			client, err := sandboxDataPlaneClient(cmd)
			if err != nil {
				return err
			}
			result, err := client.ExecuteCode(cmd.Context(), sandboxID, source)
			if err != nil {
				return err
			}
			return writeSandboxOutput(cmd, result)
		},
	}
	sandboxTargetFlags(command)
	command.Flags().StringVar(&sandboxID, "sandbox-id", "", "Sandbox ID.")
	command.Flags().StringVar(&code, "code", "", "Python source code to execute.")
	command.Flags().StringVarP(&file, "file", "f", "", "Path to a Python file to execute.")
	_ = command.MarkFlagRequired("sandbox-id")
	return command
}

func newSandboxFilesCmd() *cobra.Command {
	command := &cobra.Command{GroupID: groupSandboxFiles, Use: "files", Short: "Manage files in a Sandbox"}
	command.AddCommand(
		newSandboxFilesListCmd(),
		newSandboxFilesReadCmd(),
		newSandboxFilesWriteCmd(),
		newSandboxFilesExistsCmd(),
		newSandboxFilesMkdirCmd(),
		newSandboxFilesInfoCmd(),
		newSandboxFilesRemoveCmd(),
		newSandboxFilesRenameCmd(),
	)
	return command
}

func newSandboxFilesListCmd() *cobra.Command {
	var sandboxID, path string
	var depth, limit, offset int
	command := &cobra.Command{
		Use:   "list",
		Short: "List files in a Sandbox",
		Args:  cobra.NoArgs,
		PreRunE: func(cmd *cobra.Command, args []string) error {
			if depth < 1 {
				return utils.NewValidationError("--depth must be at least 1")
			}
			if err := validateBytePlusPageFlags(limit, offset, false); err != nil {
				return err
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := sandboxDataPlaneClient(cmd)
			if err != nil {
				return err
			}
			limit = normalizeBytePlusPageLimit(limit)
			result, err := client.ListFiles(cmd.Context(), sandboxID, path, depth)
			if err != nil {
				return err
			}
			items, total, err := paginateRawCollection(result, offset, limit, "entries", "files", "items")
			if err != nil {
				return err
			}
			if utils.OutputFormat.Value == utils.OutputPretty {
				if err := utils.EncodeOutput(utils.OutputJson, cmd.OutOrStdout(), items); err != nil {
					return err
				}
				pagination.FprintFooter(cmd.ErrOrStderr(), "Sandbox files", "", offset, len(items), total, limit)
				return nil
			}
			return utils.EncodeOutput(utils.OutputFormat.Value, cmd.OutOrStdout(),
				pagination.NewListOutput(items, offset, len(items), total, limit))
		},
	}
	sandboxTargetFlags(command)
	command.Flags().StringVar(&sandboxID, "sandbox-id", "", "Sandbox ID.")
	command.Flags().StringVar(&path, "path", "/", "Directory path inside the Sandbox.")
	command.Flags().IntVar(&depth, "depth", 1, "Recursion depth.")
	command.Flags().IntVar(&limit, "limit", byteplusDefaultListLimit, "Maximum number of files to return.")
	command.Flags().IntVar(&offset, "offset", 0, "Number of files to skip.")
	_ = command.MarkFlagRequired("sandbox-id")
	return command
}

func paginateRawCollection(raw json.RawMessage, offset, limit int, keys ...string) ([]any, int, error) {
	var items []any
	if err := json.Unmarshal(raw, &items); err != nil {
		var object map[string]json.RawMessage
		if objectErr := json.Unmarshal(raw, &object); objectErr != nil {
			return nil, 0, utils.NewValidationError("Sandbox file list returned an unsupported response shape")
		}
		found := false
		for _, key := range keys {
			value, ok := object[key]
			if !ok {
				continue
			}
			if err := json.Unmarshal(value, &items); err != nil {
				return nil, 0, utils.NewValidationError("Sandbox file list collection is not an array")
			}
			found = true
			break
		}
		if !found {
			return nil, 0, utils.NewValidationError("Sandbox file list returned no recognized collection")
		}
	}
	total := len(items)
	return pagination.Slice(items, offset, limit), total, nil
}

func newSandboxFilesReadCmd() *cobra.Command {
	var sandboxID, path, output string
	command := &cobra.Command{
		Use:   "read",
		Short: "Read a file from a Sandbox",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := sandboxDataPlaneClient(cmd)
			if err != nil {
				return err
			}
			content, err := client.ReadFile(cmd.Context(), sandboxID, path)
			if err != nil {
				return err
			}
			if strings.TrimSpace(output) != "" {
				if err := os.WriteFile(output, content, 0o644); err != nil {
					return errors.Errorf("write output file: %w", err)
				}
				return nil
			}
			_, err = cmd.OutOrStdout().Write(content)
			return err
		},
	}
	sandboxTargetFlags(command)
	command.Flags().StringVar(&sandboxID, "sandbox-id", "", "Sandbox ID.")
	command.Flags().StringVar(&path, "path", "", "File path inside the Sandbox.")
	command.Flags().StringVarP(&output, "output", "o", "", "Write the file content to this local path instead of stdout.")
	_ = command.MarkFlagRequired("sandbox-id")
	_ = command.MarkFlagRequired("path")
	return command
}

func newSandboxFilesWriteCmd() *cobra.Command {
	var sandboxID, path, source string
	command := &cobra.Command{
		Use:   "write",
		Short: "Write a file to a Sandbox",
		Args:  cobra.NoArgs,
		PreRunE: func(cmd *cobra.Command, args []string) error {
			if strings.TrimSpace(path) == "" {
				return utils.NewValidationError("missing required flag: --path")
			}
			if strings.TrimSpace(source) == "" {
				return utils.NewValidationError("missing required flag: --file")
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			content, err := os.ReadFile(source)
			if err != nil {
				return errors.Errorf("read source file: %w", err)
			}
			client, err := sandboxDataPlaneClient(cmd)
			if err != nil {
				return err
			}
			result, err := client.WriteFile(cmd.Context(), sandboxID, path, content)
			if err != nil {
				return err
			}
			return writeSandboxOutput(cmd, result)
		},
	}
	sandboxTargetFlags(command)
	command.Flags().StringVar(&sandboxID, "sandbox-id", "", "Sandbox ID.")
	command.Flags().StringVar(&path, "path", "", "Destination path inside the Sandbox.")
	command.Flags().StringVarP(&source, "file", "f", "", "Local file to upload.")
	_ = command.MarkFlagRequired("sandbox-id")
	return command
}

func newSandboxFilesExistsCmd() *cobra.Command {
	var sandboxID, path string
	command := &cobra.Command{
		Use:   "exists",
		Short: "Check whether a file or directory exists",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := sandboxDataPlaneClient(cmd)
			if err != nil {
				return err
			}
			exists, err := client.FileExists(cmd.Context(), sandboxID, path)
			if err != nil {
				return err
			}
			return writeSandboxOutput(cmd, map[string]any{"path": path, "exists": exists})
		},
	}
	sandboxTargetFlags(command)
	command.Flags().StringVar(&sandboxID, "sandbox-id", "", "Sandbox ID.")
	command.Flags().StringVar(&path, "path", "", "Path inside the Sandbox.")
	_ = command.MarkFlagRequired("sandbox-id")
	_ = command.MarkFlagRequired("path")
	return command
}

func newSandboxFilesMkdirCmd() *cobra.Command {
	var sandboxID, path string
	command := &cobra.Command{
		Use:   "mkdir",
		Short: "Create a directory in a Sandbox",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := sandboxDataPlaneClient(cmd)
			if err != nil {
				return err
			}
			result, err := client.MakeDir(cmd.Context(), sandboxID, path)
			if err != nil {
				return err
			}
			return writeSandboxOutput(cmd, result)
		},
	}
	sandboxTargetFlags(command)
	command.Flags().StringVar(&sandboxID, "sandbox-id", "", "Sandbox ID.")
	command.Flags().StringVar(&path, "path", "", "Directory path inside the Sandbox.")
	_ = command.MarkFlagRequired("sandbox-id")
	_ = command.MarkFlagRequired("path")
	return command
}

func newSandboxFilesInfoCmd() *cobra.Command {
	var sandboxID, path string
	command := &cobra.Command{
		Use:   "info",
		Short: "Show file information",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := sandboxDataPlaneClient(cmd)
			if err != nil {
				return err
			}
			result, err := client.FileInfo(cmd.Context(), sandboxID, path)
			if err != nil {
				return err
			}
			return writeSandboxOutput(cmd, result)
		},
	}
	sandboxTargetFlags(command)
	command.Flags().StringVar(&sandboxID, "sandbox-id", "", "Sandbox ID.")
	command.Flags().StringVar(&path, "path", "", "Path inside the Sandbox.")
	_ = command.MarkFlagRequired("sandbox-id")
	_ = command.MarkFlagRequired("path")
	return command
}

func newSandboxFilesRemoveCmd() *cobra.Command {
	var sandboxID, path string
	command := &cobra.Command{
		Use:   "remove",
		Short: "Remove a file or directory",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := sandboxDataPlaneClient(cmd)
			if err != nil {
				return err
			}
			result, err := client.RemoveFile(cmd.Context(), sandboxID, path)
			if err != nil {
				return err
			}
			return writeSandboxOutput(cmd, result)
		},
	}
	sandboxTargetFlags(command)
	command.Flags().StringVar(&sandboxID, "sandbox-id", "", "Sandbox ID.")
	command.Flags().StringVar(&path, "path", "", "Path inside the Sandbox.")
	_ = command.MarkFlagRequired("sandbox-id")
	_ = command.MarkFlagRequired("path")
	return command
}

func newSandboxFilesRenameCmd() *cobra.Command {
	var sandboxID, source, destination string
	command := &cobra.Command{
		Use:   "rename",
		Short: "Rename a file or directory",
		Args:  cobra.NoArgs,
		PreRunE: func(cmd *cobra.Command, args []string) error {
			if strings.TrimSpace(source) == "" || strings.TrimSpace(destination) == "" {
				return utils.NewValidationError("--source and --destination are required")
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := sandboxDataPlaneClient(cmd)
			if err != nil {
				return err
			}
			result, err := client.RenameFile(cmd.Context(), sandboxID, source, destination)
			if err != nil {
				return err
			}
			return writeSandboxOutput(cmd, result)
		},
	}
	sandboxTargetFlags(command)
	command.Flags().StringVar(&sandboxID, "sandbox-id", "", "Sandbox ID.")
	command.Flags().StringVar(&source, "source", "", "Current path.")
	command.Flags().StringVar(&destination, "destination", "", "New path.")
	_ = command.MarkFlagRequired("sandbox-id")
	return command
}

func newSandboxPortCmd() *cobra.Command {
	command := &cobra.Command{GroupID: groupSandboxObservability, Use: "port", Short: "Manage Sandbox port previews"}
	command.AddCommand(newSandboxPortURLCmd())
	return command
}

func newSandboxPortURLCmd() *cobra.Command {
	var sandboxID string
	var port int
	command := &cobra.Command{
		Use:   "url",
		Short: "Print the Sandbox port preview URL",
		Args:  cobra.NoArgs,
		PreRunE: func(cmd *cobra.Command, args []string) error {
			if port <= 0 || port > 65535 {
				return utils.NewValidationError("--port must be between 1 and 65535")
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := sandboxDataPlaneClient(cmd)
			if err != nil {
				return err
			}
			preview := client.PreviewURL(sandboxID, port)
			if utils.OutputFormat.Value == utils.OutputPretty {
				_, err = fmt.Fprintln(cmd.OutOrStdout(), preview)
				return err
			}
			return writeSandboxOutput(cmd, map[string]any{"sandbox_id": sandboxID, "port": port, "url": preview})
		},
	}
	sandboxTargetFlags(command)
	command.Flags().StringVar(&sandboxID, "sandbox-id", "", "Sandbox ID.")
	command.Flags().IntVar(&port, "port", 0, "Port exposed inside the Sandbox.")
	_ = command.MarkFlagRequired("sandbox-id")
	_ = command.MarkFlagRequired("port")
	return command
}

func newSandboxProcessCmd() *cobra.Command {
	command := &cobra.Command{GroupID: groupSandboxExecution, Use: "process", Short: "Manage processes in a Sandbox"}
	command.AddCommand(newSandboxProcessStartCmd())
	return command
}

func newSandboxProcessStartCmd() *cobra.Command {
	var sandboxID, command, cwd, user string
	var commandArgs []string
	var envVars []string
	cmd := &cobra.Command{
		Use:   "start",
		Short: "Start a process in a Sandbox",
		Args:  cobra.NoArgs,
		PreRunE: func(cmd *cobra.Command, args []string) error {
			if strings.TrimSpace(command) == "" {
				return utils.NewValidationError("missing required flag: --command")
			}
			if _, err := parseSandboxKeyValues(envVars, "--env"); err != nil {
				return err
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := sandboxDataPlaneClient(cmd)
			if err != nil {
				return err
			}
			envs, _ := parseSandboxKeyValues(envVars, "--env")
			result, err := client.StartProcessWithOptions(cmd.Context(), sandboxID, command, commandArgs, cwd, user, envs, false)
			if err != nil {
				return err
			}
			return writeSandboxOutput(cmd, result)
		},
	}
	sandboxTargetFlags(cmd)
	cmd.Flags().StringVar(&sandboxID, "sandbox-id", "", "Sandbox ID.")
	cmd.Flags().StringVar(&command, "command", "", "Executable command.")
	cmd.Flags().StringSliceVar(&commandArgs, "arg", nil, "Command argument; repeat the flag for multiple arguments.")
	cmd.Flags().StringVar(&cwd, "cwd", "", "Working directory inside the Sandbox.")
	cmd.Flags().StringVar(&user, "user", "user", "User to run the process as.")
	cmd.Flags().StringArrayVar(&envVars, "env", nil, "Environment variable in key=value format; repeatable.")
	_ = cmd.MarkFlagRequired("sandbox-id")
	return cmd
}

func newSandboxHealthCmd() *cobra.Command {
	var sandboxID string
	command := &cobra.Command{
		GroupID: groupSandboxObservability,
		Use:     "health",
		Short:   "Check Sandbox health",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := sandboxDataPlaneClient(cmd)
			if err != nil {
				return err
			}
			result, err := client.Health(cmd.Context(), sandboxID)
			if err != nil {
				return err
			}
			return writeSandboxOutput(cmd, result)
		},
	}
	sandboxTargetFlags(command)
	command.Flags().StringVar(&sandboxID, "sandbox-id", "", "Sandbox ID.")
	_ = command.MarkFlagRequired("sandbox-id")
	return command
}

func newSandboxLogsCmd() *cobra.Command {
	return newSandboxDataPlaneReadCmd("logs", "Show Sandbox logs", "/sandbox/v1/v2/sandboxes/{id}/logs")
}

func newSandboxMetricsCmd() *cobra.Command {
	return newSandboxDataPlaneReadCmd("metrics", "Show Sandbox metrics", "/metrics")
}

// newSandboxDataPlaneReadCmd builds a read-only command that proxies a GET to
// the branch data plane for one sandbox. `{id}` in path is replaced with the
// sandbox ID.
func newSandboxDataPlaneReadCmd(use, short, path string) *cobra.Command {
	var sandboxID string
	command := &cobra.Command{
		GroupID: groupSandboxObservability,
		Use:     use,
		Short:   short,
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := sandboxDataPlaneClient(cmd)
			if err != nil {
				return err
			}
			var result json.RawMessage
			if path == "/sandbox/v1/v2/sandboxes/{id}/logs" {
				result, err = client.Logs(cmd.Context(), sandboxID)
			} else {
				resolved := strings.ReplaceAll(path, "{id}", url.PathEscape(sandboxID))
				result, err = client.Request(cmd.Context(), http.MethodGet, resolved, sandboxID, nil)
			}
			if err != nil {
				return err
			}
			return writeSandboxOutput(cmd, result)
		},
	}
	sandboxTargetFlags(command)
	command.Flags().StringVar(&sandboxID, "sandbox-id", "", "Sandbox ID.")
	_ = command.MarkFlagRequired("sandbox-id")
	return command
}

func newSandboxQuotaCmd() *cobra.Command {
	command := &cobra.Command{GroupID: groupSandboxQuota, Use: "quota", Short: "View Sandbox permissions and quotas"}
	command.AddCommand(newSandboxQuotaGetCmd(), newSandboxQuotaSetCmd(), newSandboxQuotaUsersCmd())
	return command
}

func newSandboxQuotaGetCmd() *cobra.Command {
	command := &cobra.Command{
		Use:   "get",
		Short: "Show the default daily Sandbox quota",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			access, err := resolveSandboxTarget(cmd)
			if err != nil {
				return err
			}
			client, access, err := sandboxControlClient(cmd)
			if err != nil {
				return err
			}
			result, err := client.DescribeGlobalQuota(cmd.Context(), access.WorkspaceID, access.BranchID)
			if err != nil {
				return err
			}
			return writeSandboxOutput(cmd, result)
		},
	}
	sandboxTargetFlags(command)
	return command
}

func newSandboxQuotaSetCmd() *cobra.Command {
	var dailyLimit int64
	command := &cobra.Command{
		Use:   "set",
		Short: "Set the default daily Sandbox quota",
		Args:  cobra.NoArgs,
		PreRunE: func(cmd *cobra.Command, args []string) error {
			if dailyLimit < 0 {
				return utils.NewValidationError("--daily-limit must be non-negative")
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			access, err := resolveSandboxTarget(cmd)
			if err != nil {
				return err
			}
			client, access, err := sandboxControlClient(cmd)
			if err != nil {
				return err
			}
			if err := client.ModifyGlobalQuota(cmd.Context(), access.WorkspaceID, access.BranchID, dailyLimit); err != nil {
				return err
			}
			return writeSandboxOutput(cmd, map[string]any{"workspace_id": access.WorkspaceID, "branch_id": access.BranchID, "daily_sandbox_limit": dailyLimit})
		},
	}
	sandboxTargetFlags(command)
	command.Flags().Int64Var(&dailyLimit, "daily-limit", 0, "Default daily Sandbox limit per user.")
	_ = command.MarkFlagRequired("daily-limit")
	return command
}

func newSandboxQuotaUsersCmd() *cobra.Command {
	var userID, userName, email string
	var limit, offset int
	command := &cobra.Command{
		Use:   "users",
		Short: "List Sandbox user permissions, quotas, and usage",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := validateBytePlusPageFlags(limit, offset, false); err != nil {
				return err
			}
			access, err := resolveSandboxTarget(cmd)
			if err != nil {
				return err
			}
			client, access, err := sandboxControlClient(cmd)
			if err != nil {
				return err
			}
			result, err := client.DescribeUserSummaries(cmd.Context(), byteplus.DescribeSandboxUserSummariesParams{
				WorkspaceID: access.WorkspaceID,
				BranchID:    access.BranchID,
				UserID:      strings.TrimSpace(userID),
				UserName:    strings.TrimSpace(userName),
				Email:       strings.TrimSpace(email),
				Limit:       normalizeBytePlusPageLimit(limit),
				Offset:      offset,
			})
			if err != nil {
				return err
			}
			return writeMapListPage(cmd, result, "Sandbox users", offset, normalizeBytePlusPageLimit(limit), "UserSummaryItems", "UserSummaries", "Users", "users", "Items", "items")
		},
	}
	sandboxTargetFlags(command)
	command.Flags().StringVar(&userID, "user-id", "", "Filter by user ID.")
	command.Flags().StringVar(&userName, "user-name", "", "Filter by user name.")
	command.Flags().StringVar(&email, "email", "", "Filter by email.")
	command.Flags().IntVar(&limit, "limit", 10, "Maximum number of users to return.")
	command.Flags().IntVar(&offset, "offset", 0, "Number of users to skip.")
	return command
}

func newTemplatesCmd(RuntimeContext) *cobra.Command {
	command := &cobra.Command{
		GroupID: groupManagementAPI,
		Use:     "templates",
		Short:   "Manage Sandbox templates",
		Aliases: []string{"template"},
	}
	base := CommandSpec{
		Plane:     PlaneControl,
		Mutation:  MutationReadOnly,
		Resources: resources.ResourceRequirement{Project: resources.Required, Workspace: resources.Required, Branch: resources.Optional},
	}
	var limit, offset int
	list := &cobra.Command{
		Use:   "list",
		Short: "List Sandbox templates",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := validateBytePlusPageFlags(limit, offset, false); err != nil {
				return err
			}
			access, err := resolveSandboxTarget(cmd)
			if err != nil {
				return err
			}
			client, access, err := sandboxControlClient(cmd)
			if err != nil {
				return err
			}
			result, err := client.DescribeTemplates(cmd.Context(), byteplus.DescribeSandboxTemplatesParams{
				WorkspaceID: access.WorkspaceID,
				BranchID:    access.BranchID,
				Limit:       normalizeBytePlusPageLimit(limit),
				Offset:      offset,
			})
			if err != nil {
				return err
			}
			return writeMapListPage(cmd, result, "Sandbox templates", offset, limit, "Templates", "templates", "Items", "items")
		},
	}
	sandboxTargetFlags(list)
	list.Flags().IntVar(&limit, "limit", byteplusDefaultListLimit, "Maximum number of templates to return.")
	list.Flags().IntVar(&offset, "offset", 0, "Number of templates to skip.")
	addSpecCommands(command, []specCommand{{list, base}})
	return command
}

// requireSandboxConfirmation asks before a destructive sandbox operation.
func requireSandboxConfirmation(cmd *cobra.Command) error {
	confirmed, err := utils.NewConsole().PromptYesNo(cmd.Context(), "Confirm Sandbox operation?", false)
	if err != nil {
		return err
	}
	if !confirmed {
		return errors.New("operation cancelled")
	}
	return nil
}

// parseSandboxKeyValues turns repeated key=value flags into a map.
func parseSandboxKeyValues(values []string, flagName string) (map[string]string, error) {
	result := make(map[string]string, len(values))
	for _, value := range values {
		key, item, found := strings.Cut(value, "=")
		if !found || strings.TrimSpace(key) == "" {
			return nil, utils.NewValidationError(fmt.Sprintf("%s expects key=value, got %q", flagName, value))
		}
		result[strings.TrimSpace(key)] = item
	}
	return result, nil
}
