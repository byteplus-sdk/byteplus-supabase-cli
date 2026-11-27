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
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/aigateway"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/byteplus"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/pagination"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/resources"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils/flags"
	"github.com/go-errors/errors"
	"github.com/spf13/afero"
	"github.com/spf13/cobra"
)

// aiGatewayTarget is the resolved workspace/branch scope plus the base URL the
// OpenAI-compatible data plane is reached through.
type aiGatewayTarget struct {
	WorkspaceID string
	BranchID    string
	BaseURL     string
	ServiceKey  string
}

func newAIGatewayCmd(ctx RuntimeContext) *cobra.Command {
	_ = ctx
	command := &cobra.Command{
		GroupID: groupManagementAPI,
		Use:     "ai-gateway",
		Short:   "Manage Supabase AI Gateway for a workspace branch",
		Long: `Manage the Supabase AI Gateway on a workspace branch.

Model listing, quota and user management go through the ByteAIDAP management
API. Chat and completion calls go to the branch data plane, which exposes an
OpenAI-compatible API at /v1.`,
	}
	base := CommandSpec{
		Plane:     PlaneData,
		Resources: resources.ResourceRequirement{Project: resources.Required, Workspace: resources.Required, Branch: resources.Optional},
	}
	ApplyCommandSpec(command, base.withMutation(MutationReadOnly))
	addSpecCommands(command, []specCommand{
		{newAIGatewayStatusCmd(), base.withMutation(MutationReadOnly)},
		{newAIGatewayConfigCmd(), base.withMutation(MutationReadOnly)},
		{newAIGatewayInitCmd(), base.withMutation(MutationReadOnly)},
		{newAIGatewayModelsCmd(), base.withMutation(MutationReadOnly)},
		{newAIGatewayChatCmd(), base.withMutation(MutationWriteCapable)},
		{newAIGatewayQuotaCmd(), base.withMutation(MutationWriteCapable).withConfirmation()},
		{newAIGatewayAPIKeysCmd(), base.withMutation(MutationWriteCapable).withConfirmation()},
		{newAIGatewayUsageCmd(), base.withMutation(MutationReadOnly)},
		{newAIGatewayTestCmd(), base.withMutation(MutationReadOnly)},
	})
	return command
}

func aiGatewayTargetFlags(command *cobra.Command) {
	command.Flags().StringVar(&flags.Target.WorkspaceID, "workspace-id", "", "Workspace ID. Prompts for one when omitted.")
	command.Flags().StringVar(&flags.Target.BranchID, "branch-id", "", "Branch ID. Defaults to the workspace default branch.")
	command.Flags().String("token", "", "AI Gateway token. Defaults to --token-env, AI_GATEWAY_TOKEN, or the branch service role key.")
	command.Flags().String("token-env", "", "Environment variable holding the AI Gateway token.")
}

func resolveAIGatewayTarget(cmd *cobra.Command) (aiGatewayTarget, error) {
	workspaceID, err := cmd.Flags().GetString("workspace-id")
	if err != nil {
		return aiGatewayTarget{}, err
	}
	workspaceID = strings.TrimSpace(workspaceID)
	if workspaceID == "" {
		if err := loadOrPromptBytePlusProjectRef(cmd.Context(), afero.NewOsFs(), "Which workspace do you want to use?"); err != nil {
			return aiGatewayTarget{}, err
		}
		workspaceID = strings.TrimSpace(flags.Target.WorkspaceID)
	}
	if workspaceID == "" {
		return aiGatewayTarget{}, utils.NewValidationError("missing required flag: --workspace-id")
	}
	branchID, err := cmd.Flags().GetString("branch-id")
	if err != nil {
		return aiGatewayTarget{}, err
	}
	client, err := newSandboxManagementClient()
	if err != nil {
		return aiGatewayTarget{}, err
	}
	access, err := client.ResolvePgMetaAccess(cmd.Context(), workspaceID, strings.TrimSpace(branchID))
	if err != nil {
		return aiGatewayTarget{}, err
	}
	return aiGatewayTarget{
		WorkspaceID: workspaceID,
		BranchID:    access.BranchID,
		BaseURL:     access.BaseURL,
		ServiceKey:  access.ServiceRoleKey,
	}, nil
}

// resolveAIGatewayToken picks the token in precedence order: explicit flag,
// --token-env, AI_GATEWAY_TOKEN, then the branch service role key.
func resolveAIGatewayToken(cmd *cobra.Command, target aiGatewayTarget) string {
	if value, _ := cmd.Flags().GetString("token"); strings.TrimSpace(value) != "" {
		return strings.TrimSpace(value)
	}
	if name, _ := cmd.Flags().GetString("token-env"); strings.TrimSpace(name) != "" {
		if value := strings.TrimSpace(os.Getenv(strings.TrimSpace(name))); value != "" {
			return value
		}
	}
	for _, name := range []string{"AI_GATEWAY_TOKEN", "SUPABASE_SERVICE_ROLE_KEY"} {
		if value := strings.TrimSpace(os.Getenv(name)); value != "" {
			return value
		}
	}
	return target.ServiceKey
}

func newAIGatewayClient(cmd *cobra.Command, target aiGatewayTarget) aigateway.Client {
	return aigateway.Client{
		BaseURL:     target.BaseURL,
		Token:       resolveAIGatewayToken(cmd, target),
		Attribution: byteplus.AttributionConfig(),
	}
}

func newAIGatewayStatusCmd() *cobra.Command {
	command := &cobra.Command{
		Use:   "status",
		Short: "Show AI Gateway endpoint status",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			target, err := resolveAIGatewayTarget(cmd)
			if err != nil {
				return err
			}
			latency, err := newAIGatewayClient(cmd, target).Check(cmd.Context())
			result := map[string]any{
				"workspace_id": target.WorkspaceID,
				"branch_id":    target.BranchID,
				"gateway_url":  target.BaseURL,
				"base_url":     strings.TrimRight(target.BaseURL, "/") + aigateway.DefaultPath,
			}
			if err != nil {
				result["status"] = "unavailable"
				result["error"] = err.Error()
			} else {
				result["status"] = "ready"
				result["latency_ms"] = latency.Milliseconds()
			}
			if utils.OutputFormat.Value == utils.OutputPretty && err != nil {
				return err
			}
			return utils.EncodeOutput(utils.OutputFormat.Value, cmd.OutOrStdout(), result)
		},
	}
	aiGatewayTargetFlags(command)
	return command
}

func newAIGatewayConfigCmd() *cobra.Command {
	command := &cobra.Command{
		Use:   "config",
		Short: "Show resolved AI Gateway configuration",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			target, err := resolveAIGatewayTarget(cmd)
			if err != nil {
				return err
			}
			result := map[string]any{
				"workspace_id":     target.WorkspaceID,
				"branch_id":        target.BranchID,
				"gateway_url":      target.BaseURL,
				"base_url":         strings.TrimRight(target.BaseURL, "/") + aigateway.DefaultPath,
				"default_model":    aigateway.DefaultModel,
				"token_configured": resolveAIGatewayToken(cmd, target) != "",
			}
			return utils.EncodeOutput(utils.OutputFormat.Value, cmd.OutOrStdout(), result)
		},
	}
	aiGatewayTargetFlags(command)
	return command
}

func newAIGatewayInitCmd() *cobra.Command {
	command := &cobra.Command{
		Use:   "init",
		Short: "Print AI Gateway environment configuration",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			target, err := resolveAIGatewayTarget(cmd)
			if err != nil {
				return err
			}
			base := strings.TrimRight(target.BaseURL, "/") + aigateway.DefaultPath
			_, err = fmt.Fprintf(cmd.OutOrStdout(),
				"export SUPABASE_URL=%q\nexport AI_GATEWAY_BASE_URL=%q\nexport AI_GATEWAY_TOKEN=${AI_GATEWAY_TOKEN:-}\nexport AI_GATEWAY_MODEL=%q\n",
				target.BaseURL, base, aigateway.DefaultModel)
			return err
		},
	}
	aiGatewayTargetFlags(command)
	return command
}

func newAIGatewayModelsCmd() *cobra.Command {
	command := &cobra.Command{Use: "models", Short: "Manage AI Gateway models"}
	var limit, offset int
	list := &cobra.Command{
		Use:   "list",
		Short: "List AI Gateway models",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := validateBytePlusPageFlags(limit, offset, false); err != nil {
				return err
			}
			limit = normalizeBytePlusPageLimit(limit)
			target, err := resolveAIGatewayTarget(cmd)
			if err != nil {
				return err
			}
			result, err := newAIGatewayClient(cmd, target).Models(cmd.Context())
			if err != nil {
				return err
			}
			total := len(result.Data)
			result.Data = pagination.Slice(result.Data, offset, limit)
			if utils.OutputFormat.Value == utils.OutputPretty {
				if err := utils.EncodeOutput(utils.OutputJson, cmd.OutOrStdout(), result.Data); err != nil {
					return err
				}
				pagination.FprintFooter(cmd.ErrOrStderr(), "AI Gateway models", "", offset, len(result.Data), total, limit)
				return nil
			}
			return utils.EncodeOutput(utils.OutputFormat.Value, cmd.OutOrStdout(),
				pagination.NewListOutput(result.Data, offset, len(result.Data), total, limit))
		},
	}
	aiGatewayTargetFlags(list)
	list.Flags().IntVar(&limit, "limit", byteplusDefaultListLimit, "Maximum number of models to return.")
	list.Flags().IntVar(&offset, "offset", 0, "Number of models to skip.")
	command.AddCommand(list)
	return command
}

func newAIGatewayChatCmd() *cobra.Command {
	var message, system, model string
	var temperature float64
	var maxTokens int
	var stream bool
	command := &cobra.Command{
		Use:   "chat",
		Short: "Call AI Gateway chat APIs",
		Args:  cobra.NoArgs,
		PreRunE: func(cmd *cobra.Command, args []string) error {
			if strings.TrimSpace(message) == "" {
				return utils.NewValidationError("missing required flag: --message")
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			target, err := resolveAIGatewayTarget(cmd)
			if err != nil {
				return err
			}
			messages, err := aigateway.NewMessages(system, message)
			if err != nil {
				return err
			}
			request := aigateway.ChatRequest{Model: model, Messages: messages, Stream: stream}
			if cmd.Flags().Changed("temperature") {
				request.Temperature = &temperature
			}
			if cmd.Flags().Changed("max-tokens") {
				request.MaxTokens = &maxTokens
			}
			return newAIGatewayClient(cmd, target).Chat(cmd.Context(), request, cmd.OutOrStdout())
		},
	}
	aiGatewayTargetFlags(command)
	command.Flags().StringVar(&message, "message", "", "User message.")
	command.Flags().StringVar(&system, "system", "", "Optional system prompt.")
	command.Flags().StringVar(&model, "model", aigateway.DefaultModel, "Model ID.")
	command.Flags().Float64Var(&temperature, "temperature", 0, "Sampling temperature.")
	command.Flags().IntVar(&maxTokens, "max-tokens", 0, "Maximum tokens to generate.")
	command.Flags().BoolVar(&stream, "stream", false, "Stream the response as server-sent events.")
	completions := &cobra.Command{
		Use:     "completions",
		Short:   "Call the legacy chat completions API",
		Args:    cobra.NoArgs,
		PreRunE: command.PreRunE,
		RunE:    command.RunE,
	}
	aiGatewayTargetFlags(completions)
	completions.Flags().StringVar(&message, "message", "", "User message.")
	completions.Flags().StringVar(&system, "system", "", "Optional system prompt.")
	completions.Flags().StringVar(&model, "model", aigateway.DefaultModel, "Model ID.")
	completions.Flags().Float64Var(&temperature, "temperature", 0, "Sampling temperature.")
	completions.Flags().IntVar(&maxTokens, "max-tokens", 0, "Maximum tokens to generate.")
	completions.Flags().BoolVar(&stream, "stream", false, "Stream the response as server-sent events.")
	command.AddCommand(completions)
	return command
}

func newAIGatewayQuotaCmd() *cobra.Command {
	command := &cobra.Command{Use: "quota", Short: "Manage AI Gateway token quotas"}
	command.AddCommand(newAIGatewayQuotaGetCmd(), newAIGatewayQuotaSetDefaultCmd(), newAIGatewayQuotaUsersCmd())
	return command
}

func newAIGatewayQuotaGetCmd() *cobra.Command {
	command := &cobra.Command{
		Use:   "get",
		Short: "Show the default daily AI Gateway token quota",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			target, err := resolveAIGatewayTarget(cmd)
			if err != nil {
				return err
			}
			client, err := newSandboxManagementClient()
			if err != nil {
				return err
			}
			quota, err := client.DescribeAIGlobalQuota(cmd.Context(), target.WorkspaceID, target.BranchID)
			if err != nil {
				return err
			}
			return utils.EncodeOutput(utils.OutputFormat.Value, cmd.OutOrStdout(), quota)
		},
	}
	aiGatewayTargetFlags(command)
	return command
}

func newAIGatewayQuotaSetDefaultCmd() *cobra.Command {
	var dailyTokenLimit, dailyImageLimit int64
	command := &cobra.Command{
		Use:   "set-default",
		Short: "Set the default daily AI Gateway token quota",
		Args:  cobra.NoArgs,
		PreRunE: func(cmd *cobra.Command, args []string) error {
			if !cmd.Flags().Changed("daily-token-limit") && !cmd.Flags().Changed("daily-image-limit") {
				return utils.NewValidationError("at least one of --daily-token-limit or --daily-image-limit is required")
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			target, err := resolveAIGatewayTarget(cmd)
			if err != nil {
				return err
			}
			client, err := newSandboxManagementClient()
			if err != nil {
				return err
			}
			var tokenLimit, imageLimit *int64
			if cmd.Flags().Changed("daily-token-limit") {
				tokenLimit = &dailyTokenLimit
			}
			if cmd.Flags().Changed("daily-image-limit") {
				imageLimit = &dailyImageLimit
			}
			if err := client.ModifyAIGlobalQuotaWithLimits(cmd.Context(), target.WorkspaceID, target.BranchID, tokenLimit, imageLimit); err != nil {
				return err
			}
			return utils.EncodeOutput(utils.OutputFormat.Value, cmd.OutOrStdout(), map[string]any{
				"workspace_id": target.WorkspaceID,
				"branch_id":    target.BranchID,
				"updated":      true,
			})
		},
	}
	aiGatewayTargetFlags(command)
	command.Flags().Int64Var(&dailyTokenLimit, "daily-token-limit", 0, "Default daily token limit.")
	command.Flags().Int64Var(&dailyImageLimit, "daily-image-limit", 0, "Default daily image limit.")
	return command
}

func newAIGatewayQuotaUsersCmd() *cobra.Command {
	var userID, userName, email string
	var limit, offset int
	command := &cobra.Command{
		Use:   "users",
		Short: "Manage per-user AI Gateway quotas",
		Args:  cobra.NoArgs,
	}
	list := &cobra.Command{
		Use:   "list",
		Short: "List AI Gateway users, quotas, and token usage",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := validateBytePlusPageFlags(limit, offset, false); err != nil {
				return err
			}
			target, err := resolveAIGatewayTarget(cmd)
			if err != nil {
				return err
			}
			client, err := newSandboxManagementClient()
			if err != nil {
				return err
			}
			result, err := client.DescribeAIUserSummaries(cmd.Context(), byteplus.DescribeAIUserSummariesParams{
				WorkspaceID: target.WorkspaceID,
				BranchID:    target.BranchID,
				Limit:       normalizeBytePlusPageLimit(limit),
				Offset:      offset,
			})
			if err != nil {
				return err
			}
			return writeTypedListPage(cmd, result.Users, "AI Gateway users", offset, result.Total, normalizeBytePlusPageLimit(limit))
		},
	}
	aiGatewayTargetFlags(list)
	list.Flags().StringVar(&userID, "user-id", "", "Filter by user ID.")
	list.Flags().StringVar(&userName, "user-name", "", "Filter by user name.")
	list.Flags().StringVar(&email, "email", "", "Filter by email.")
	list.Flags().IntVar(&limit, "limit", 10, "Maximum number of users to return.")
	list.Flags().IntVar(&offset, "offset", 0, "Number of users to skip.")

	var getID string
	get := &cobra.Command{
		Use:   "get",
		Short: "Show one AI Gateway user's quota and usage",
		Args:  cobra.NoArgs,
		PreRunE: func(cmd *cobra.Command, args []string) error {
			if strings.TrimSpace(getID) == "" {
				return utils.NewValidationError("missing required flag: --user-id")
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			target, err := resolveAIGatewayTarget(cmd)
			if err != nil {
				return err
			}
			client, err := newSandboxManagementClient()
			if err != nil {
				return err
			}
			result, err := client.DescribeAIUserSummaries(cmd.Context(), byteplus.DescribeAIUserSummariesParams{
				WorkspaceID: target.WorkspaceID,
				BranchID:    target.BranchID,
				Limit:       1000,
			})
			if err != nil {
				return err
			}
			for _, user := range result.Users {
				if strings.EqualFold(user.UserID, strings.TrimSpace(getID)) {
					return utils.EncodeOutput(utils.OutputFormat.Value, cmd.OutOrStdout(), user)
				}
			}
			return errors.Errorf("AI Gateway user %q was not found", getID)
		},
	}
	aiGatewayTargetFlags(get)
	get.Flags().StringVar(&getID, "user-id", "", "AI Gateway user ID.")

	var setID string
	var setTokenLimit, setImageLimit int64
	var reset bool
	set := &cobra.Command{
		Use:   "set",
		Short: "Set or reset one AI Gateway user's quota",
		Args:  cobra.NoArgs,
		PreRunE: func(cmd *cobra.Command, args []string) error {
			if strings.TrimSpace(setID) == "" {
				return utils.NewValidationError("missing required flag: --user-id")
			}
			if reset && (cmd.Flags().Changed("daily-token-limit") || cmd.Flags().Changed("daily-image-limit")) {
				return utils.NewValidationError("--reset cannot be combined with explicit limits")
			}
			if !reset && !cmd.Flags().Changed("daily-token-limit") && !cmd.Flags().Changed("daily-image-limit") {
				return utils.NewValidationError("provide --daily-token-limit, --daily-image-limit, or --reset")
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			target, err := resolveAIGatewayTarget(cmd)
			if err != nil {
				return err
			}
			client, err := newSandboxManagementClient()
			if err != nil {
				return err
			}
			params := byteplus.ModifyAIUserQuotaParams{
				WorkspaceID:     target.WorkspaceID,
				BranchID:        target.BranchID,
				UserID:          strings.TrimSpace(setID),
				QuotaCustomized: !reset,
			}
			if cmd.Flags().Changed("daily-token-limit") {
				params.DailyTokenLimit = &setTokenLimit
			}
			if cmd.Flags().Changed("daily-image-limit") {
				params.DailyImageLimit = &setImageLimit
			}
			if err := client.ModifyAIUserQuota(cmd.Context(), params); err != nil {
				return err
			}
			return utils.EncodeOutput(utils.OutputFormat.Value, cmd.OutOrStdout(), map[string]any{
				"workspace_id": target.WorkspaceID,
				"branch_id":    target.BranchID,
				"user_id":      strings.TrimSpace(setID),
				"updated":      true,
			})
		},
	}
	aiGatewayTargetFlags(set)
	set.Flags().StringVar(&setID, "user-id", "", "AI Gateway user ID.")
	set.Flags().Int64Var(&setTokenLimit, "daily-token-limit", 0, "Daily token limit for this user.")
	set.Flags().Int64Var(&setImageLimit, "daily-image-limit", 0, "Daily image limit for this user.")
	set.Flags().BoolVar(&reset, "reset", false, "Reset the user to the workspace default quota.")

	command.AddCommand(list, get, set)
	return command
}

func newAIGatewayUsageCmd() *cobra.Command {
	var userID string
	command := &cobra.Command{
		Use:   "usage",
		Short: "Show aggregated AI Gateway token usage for a branch",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			target, err := resolveAIGatewayTarget(cmd)
			if err != nil {
				return err
			}
			client, err := newSandboxManagementClient()
			if err != nil {
				return err
			}
			result, err := client.DescribeAIUserSummaries(cmd.Context(), byteplus.DescribeAIUserSummariesParams{
				WorkspaceID: target.WorkspaceID,
				BranchID:    target.BranchID,
				Limit:       1000,
			})
			if err != nil {
				return err
			}
			var totalTokens, totalImages, lastDailyTokens, lastDailyImages int64
			users := 0
			for _, user := range result.Users {
				if strings.TrimSpace(userID) != "" && !strings.EqualFold(user.UserID, strings.TrimSpace(userID)) {
					continue
				}
				users++
				totalTokens += user.TotalTokens
				totalImages += user.TotalImages
				lastDailyTokens += user.LastDailyTokens
				lastDailyImages += user.LastDailyImages
			}
			return utils.EncodeOutput(utils.OutputFormat.Value, cmd.OutOrStdout(), map[string]any{
				"workspace_id":      target.WorkspaceID,
				"branch_id":         target.BranchID,
				"users":             users,
				"total_tokens":      totalTokens,
				"total_images":      totalImages,
				"last_daily_tokens": lastDailyTokens,
				"last_daily_images": lastDailyImages,
			})
		},
	}
	aiGatewayTargetFlags(command)
	command.Flags().StringVar(&userID, "user-id", "", "Restrict the aggregate to one user.")
	return command
}

func newAIGatewayTestCmd() *cobra.Command {
	var model string
	command := &cobra.Command{
		Use:   "test",
		Short: "Test AI Gateway connectivity",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			target, err := resolveAIGatewayTarget(cmd)
			if err != nil {
				return err
			}
			client := newAIGatewayClient(cmd, target)
			messages, err := aigateway.NewMessages("", "ping")
			if err != nil {
				return err
			}
			if strings.TrimSpace(model) == "" {
				model = aigateway.DefaultModel
			}
			var discard strings.Builder
			if err := client.Chat(cmd.Context(), aigateway.ChatRequest{Model: model, Messages: messages, MaxTokens: intPtr(16)}, &discard); err != nil {
				return err
			}
			return utils.EncodeOutput(utils.OutputFormat.Value, cmd.OutOrStdout(), map[string]any{
				"workspace_id": target.WorkspaceID,
				"branch_id":    target.BranchID,
				"gateway_url":  target.BaseURL,
				"model":        model,
				"status":       "ready",
			})
		},
	}
	aiGatewayTargetFlags(command)
	command.Flags().StringVar(&model, "model", aigateway.DefaultModel, "Model ID used for the test call.")
	return command
}

func newAIGatewayAPIKeysCmd() *cobra.Command {
	command := &cobra.Command{
		Use:   "api-keys",
		Short: "Manage AI Gateway API keys",
		Long: `List the branch API keys that authenticate AI Gateway calls.

The AI Gateway uses the branch API keys (the service role key for server-side
calls), so this command reports which keys are available rather than minting a
separate gateway credential.`,
	}
	base := CommandSpec{
		Plane:     PlaneData,
		Resources: resources.ResourceRequirement{Project: resources.Required, Workspace: resources.Required, Branch: resources.Optional},
	}
	var limit, offset int
	list := &cobra.Command{
		Use:   "list",
		Short: "List AI Gateway API keys",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := validateBytePlusPageFlags(limit, offset, false); err != nil {
				return err
			}
			limit = normalizeBytePlusPageLimit(limit)
			target, err := resolveAIGatewayTarget(cmd)
			if err != nil {
				return err
			}
			client, err := newSandboxManagementClient()
			if err != nil {
				return err
			}
			keys, err := client.DescribeAPIKeys(cmd.Context(), byteplus.DescribeAPIKeysParams{
				WorkspaceID: target.WorkspaceID,
				BranchID:    target.BranchID,
				Limit:       limit,
				Offset:      offset,
			})
			if err != nil {
				return err
			}
			reveal, _ := cmd.Flags().GetBool("reveal")
			items := make([]map[string]any, 0, len(keys.APIKeys))
			for _, key := range keys.APIKeys {
				value := maskAIKey(key.Key)
				if reveal {
					value = key.Key
				}
				items = append(items, map[string]any{
					"name":        key.Name,
					"type":        key.Type,
					"create_time": key.CreateTime,
					"key":         value,
					"masked":      !reveal,
				})
			}
			if utils.OutputFormat.Value == utils.OutputPretty {
				if err := utils.EncodeOutput(utils.OutputJson, cmd.OutOrStdout(), items); err != nil {
					return err
				}
				pagination.FprintFooter(cmd.ErrOrStderr(), "AI Gateway API keys", "", offset, len(items), keys.Total, limit)
				return nil
			}
			return utils.EncodeOutput(utils.OutputFormat.Value, cmd.OutOrStdout(),
				pagination.NewListOutput(items, offset, len(items), keys.Total, limit))
		},
	}
	aiGatewayTargetFlags(list)
	list.Flags().Bool("reveal", false, "Print full key values. Treat the output as sensitive.")
	list.Flags().IntVar(&limit, "limit", byteplusDefaultListLimit, "Maximum number of API keys to return.")
	list.Flags().IntVar(&offset, "offset", 0, "Number of API keys to skip.")
	addSpecCommands(command, []specCommand{
		{list, base.withMutation(MutationReadOnly)},
	})
	return command
}

func maskAIKey(value string) string {
	if len(value) <= 8 {
		return "****"
	}
	return value[:4] + "****" + value[len(value)-4:]
}

func intPtr(value int) *int { return &value }

// ensure json is used even if future edits drop the direct marshal calls.
var _ = json.Marshal
