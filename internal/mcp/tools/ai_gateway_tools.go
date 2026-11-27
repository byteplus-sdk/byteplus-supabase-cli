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

package tools

import (
	"context"
	"strings"
	"time"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/aigateway"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/byteplus"
	"github.com/go-errors/errors"
)

// aiGatewayTools registers the AI Gateway group: model listing, chat, quota and
// usage. Model/quota/user operations go through the ByteAIDAP management API;
// chat and model listing use the branch data plane's OpenAI-compatible surface.
func aiGatewayTools() []toolSpec {
	return []toolSpec{
		defineTool(meta{
			name:        "get_ai_gateway_status",
			title:       "Get AI Gateway status",
			feature:     featureAIGateway,
			description: "Report whether the branch AI Gateway is reachable and how long a probe took.",
		}, getAIGatewayStatus),
		defineTool(meta{
			name:        "ai_gateway_test",
			title:       "Test AI Gateway",
			feature:     featureAIGateway,
			mutating:    true,
			description: "Test AI Gateway connectivity by sending a minimal completion request with the default model.",
		}, aiGatewayTest),
		defineTool(meta{
			name:        "list_ai_gateway_models",
			title:       "List AI Gateway models",
			feature:     featureAIGateway,
			description: "List the model ids the branch AI Gateway exposes.",
		}, listAIGatewayModels),
		defineTool(meta{
			name:        "ai_gateway_chat",
			title:       "Chat with AI Gateway",
			feature:     featureAIGateway,
			mutating:    true,
			description: "Send one user message (with an optional system prompt) to a model through the branch AI Gateway and return the completion.",
		}, aiGatewayChat),
		defineTool(meta{
			name:        "get_ai_gateway_quota",
			title:       "Get AI Gateway quota",
			feature:     featureAIGateway,
			description: "Show the default daily AI Gateway token and image quota for the branch.",
		}, getAIGatewayQuota),
		defineTool(meta{
			name:        "set_ai_gateway_quota",
			title:       "Set AI Gateway quota",
			feature:     featureAIGateway,
			mutating:    true,
			description: "Set the default daily AI Gateway token and/or image quota for the branch.",
		}, setAIGatewayQuota),
		defineTool(meta{
			name:        "list_ai_gateway_users",
			title:       "List AI Gateway users",
			feature:     featureAIGateway,
			description: "List AI Gateway users with their quotas and token usage.",
		}, listAIGatewayUsers),
		defineTool(meta{
			name:        "get_ai_gateway_user",
			title:       "Get AI Gateway user",
			feature:     featureAIGateway,
			description: "Show one AI Gateway user's quota and usage.",
		}, getAIGatewayUser),
		defineTool(meta{
			name:        "set_ai_gateway_user_quota",
			title:       "Set AI Gateway user quota",
			feature:     featureAIGateway,
			mutating:    true,
			description: "Set or reset one AI Gateway user's daily token and/or image quota.",
		}, setAIGatewayUserQuota),
		defineTool(meta{
			name:        "get_ai_gateway_usage",
			title:       "Get AI Gateway usage",
			feature:     featureAIGateway,
			description: "Aggregate AI Gateway token and image usage across the branch, optionally for one user.",
		}, getAIGatewayUsage),
	}
}

type aiGatewayTargetInput struct {
	WorkspaceID string `json:"workspace_id,omitempty" jsonschema:"Supabase workspace (project) id; omit when the server is scoped to a single workspace"`
	BranchID    string `json:"branch_id,omitempty" jsonschema:"branch id; defaults to the workspace's default branch"`
	Region      string `json:"region,omitempty"`
}

// resolveAIGatewayAccess resolves the branch base URL and service-role key the
// OpenAI-compatible data plane authenticates with.
func (p policy) resolveAIGatewayAccess(ctx context.Context, in aiGatewayTargetInput) (byteplus.Client, string, string, byteplus.PgMetaAccess, error) {
	client, workspaceID, branchID, err := p.resolveSandboxTarget(ctx, sandboxTarget{
		WorkspaceID: in.WorkspaceID, BranchID: in.BranchID, Region: in.Region,
	})
	if err != nil {
		return byteplus.Client{}, "", "", byteplus.PgMetaAccess{}, err
	}
	access, err := client.ResolvePgMetaAccess(ctx, workspaceID, branchID)
	if err != nil {
		return byteplus.Client{}, "", "", byteplus.PgMetaAccess{}, err
	}
	return client, workspaceID, access.BranchID, access, nil
}

func getAIGatewayStatus(ctx context.Context, p *policy, in aiGatewayTargetInput) (string, error) {
	_, workspaceID, branchID, access, err := p.resolveAIGatewayAccess(ctx, in)
	if err != nil {
		return "", err
	}
	result := map[string]any{
		"workspace_id": workspaceID,
		"branch_id":    branchID,
		"gateway_url":  access.BaseURL,
		"base_url":     strings.TrimRight(access.BaseURL, "/") + aigateway.DefaultPath,
	}
	latency, checkErr := newAIGatewayClient(access).Check(ctx)
	if checkErr != nil {
		result["status"] = "unavailable"
		result["error"] = checkErr.Error()
	} else {
		result["status"] = "ready"
		result["latency_ms"] = latency.Milliseconds()
	}
	return toJSON(result)
}

func newAIGatewayClient(access byteplus.PgMetaAccess) aigateway.Client {
	return aigateway.Client{
		BaseURL:     access.BaseURL,
		Token:       access.ServiceRoleKey,
		Attribution: byteplus.AttributionConfig(),
	}
}

// aiGatewayTest sends one minimal completion so a caller can confirm the gateway
// answers end to end, not just that its health probe responds.
func aiGatewayTest(ctx context.Context, p *policy, in aiGatewayTargetInput) (string, error) {
	_, workspaceID, branchID, access, err := p.resolveAIGatewayAccess(ctx, in)
	if err != nil {
		return "", err
	}
	messages, err := aigateway.NewMessages("", "ping")
	if err != nil {
		return "", err
	}
	maxTokens := 8
	var out strings.Builder
	start := time.Now()
	if err := newAIGatewayClient(access).Chat(ctx, aigateway.ChatRequest{
		Model: aigateway.DefaultModel, Messages: messages, MaxTokens: &maxTokens,
	}, &out); err != nil {
		return "", err
	}
	return toJSON(map[string]any{
		"success":      true,
		"workspace_id": workspaceID,
		"branch_id":    branchID,
		"model":        aigateway.DefaultModel,
		"latency_ms":   time.Since(start).Milliseconds(),
		"reply":        out.String(),
	})
}

func listAIGatewayModels(ctx context.Context, p *policy, in aiGatewayTargetInput) (string, error) {
	_, _, _, access, err := p.resolveAIGatewayAccess(ctx, in)
	if err != nil {
		return "", err
	}
	models, err := newAIGatewayClient(access).Models(ctx)
	if err != nil {
		return "", err
	}
	return toJSON(map[string]any{
		"models":        models.Data,
		"count":         len(models.Data),
		"default_model": aigateway.DefaultModel,
	})
}

type aiGatewayChatInput struct {
	WorkspaceID string   `json:"workspace_id,omitempty" jsonschema:"Supabase workspace (project) id; omit when the server is scoped to a single workspace"`
	BranchID    string   `json:"branch_id,omitempty" jsonschema:"branch id; defaults to the workspace's default branch"`
	Message     string   `json:"message" jsonschema:"user message"`
	System      string   `json:"system,omitempty" jsonschema:"optional system prompt"`
	Model       string   `json:"model,omitempty" jsonschema:"model id; defaults to the gateway default model"`
	Temperature *float64 `json:"temperature,omitempty" jsonschema:"sampling temperature"`
	MaxTokens   *int     `json:"max_tokens,omitempty" jsonschema:"maximum tokens to generate"`
	Region      string   `json:"region,omitempty"`
}

func aiGatewayChat(ctx context.Context, p *policy, in aiGatewayChatInput) (string, error) {
	if strings.TrimSpace(in.Message) == "" {
		return "", errors.New("message is required")
	}
	_, _, _, access, err := p.resolveAIGatewayAccess(ctx, aiGatewayTargetInput{
		WorkspaceID: in.WorkspaceID, BranchID: in.BranchID, Region: in.Region,
	})
	if err != nil {
		return "", err
	}
	messages, err := aigateway.NewMessages(in.System, in.Message)
	if err != nil {
		return "", err
	}
	model := strings.TrimSpace(in.Model)
	if model == "" {
		model = aigateway.DefaultModel
	}
	var out strings.Builder
	if err := newAIGatewayClient(access).Chat(ctx, aigateway.ChatRequest{
		Model: model, Messages: messages,
		Temperature: in.Temperature, MaxTokens: in.MaxTokens,
	}, &out); err != nil {
		return "", err
	}
	return out.String(), nil
}

func getAIGatewayQuota(ctx context.Context, p *policy, in aiGatewayTargetInput) (string, error) {
	client, workspaceID, branchID, _, err := p.resolveAIGatewayAccess(ctx, in)
	if err != nil {
		return "", err
	}
	quota, err := client.DescribeAIGlobalQuota(ctx, workspaceID, branchID)
	if err != nil {
		return "", err
	}
	return toJSON(quota)
}

type setAIGatewayQuotaInput struct {
	WorkspaceID     string `json:"workspace_id,omitempty" jsonschema:"Supabase workspace (project) id; omit when the server is scoped to a single workspace"`
	BranchID        string `json:"branch_id,omitempty" jsonschema:"branch id; defaults to the workspace's default branch"`
	DailyTokenLimit *int64 `json:"daily_token_limit,omitempty" jsonschema:"default daily token limit"`
	DailyImageLimit *int64 `json:"daily_image_limit,omitempty" jsonschema:"default daily image limit"`
	Region          string `json:"region,omitempty"`
}

func setAIGatewayQuota(ctx context.Context, p *policy, in setAIGatewayQuotaInput) (string, error) {
	if in.DailyTokenLimit == nil && in.DailyImageLimit == nil {
		return "", errors.New("at least one of daily_token_limit or daily_image_limit is required")
	}
	client, workspaceID, branchID, _, err := p.resolveAIGatewayAccess(ctx, aiGatewayTargetInput{
		WorkspaceID: in.WorkspaceID, BranchID: in.BranchID, Region: in.Region,
	})
	if err != nil {
		return "", err
	}
	if err := client.ModifyAIGlobalQuotaWithLimits(ctx, workspaceID, branchID,
		in.DailyTokenLimit, in.DailyImageLimit); err != nil {
		return "", err
	}
	return toJSON(map[string]any{
		"workspace_id": workspaceID,
		"branch_id":    branchID,
		"updated":      true,
	})
}

type listAIGatewayUsersInput struct {
	WorkspaceID string `json:"workspace_id,omitempty" jsonschema:"Supabase workspace (project) id; omit when the server is scoped to a single workspace"`
	BranchID    string `json:"branch_id,omitempty" jsonschema:"branch id; defaults to the workspace's default branch"`
	Limit       int    `json:"limit,omitempty" jsonschema:"maximum number of users to return; defaults to 10"`
	Offset      int    `json:"offset,omitempty" jsonschema:"pagination offset"`
	Region      string `json:"region,omitempty"`
}

func listAIGatewayUsers(ctx context.Context, p *policy, in listAIGatewayUsersInput) (string, error) {
	client, workspaceID, branchID, _, err := p.resolveAIGatewayAccess(ctx, aiGatewayTargetInput{
		WorkspaceID: in.WorkspaceID, BranchID: in.BranchID, Region: in.Region,
	})
	if err != nil {
		return "", err
	}
	result, err := client.DescribeAIUserSummaries(ctx, byteplus.DescribeAIUserSummariesParams{
		WorkspaceID: workspaceID, BranchID: branchID,
		Limit: listLimit(in.Limit), Offset: in.Offset,
	})
	if err != nil {
		return "", err
	}
	return toJSON(result)
}

type aiGatewayUserInput struct {
	WorkspaceID string `json:"workspace_id,omitempty" jsonschema:"Supabase workspace (project) id; omit when the server is scoped to a single workspace"`
	BranchID    string `json:"branch_id,omitempty" jsonschema:"branch id; defaults to the workspace's default branch"`
	UserID      string `json:"user_id" jsonschema:"AI Gateway user id"`
	Region      string `json:"region,omitempty"`
}

func getAIGatewayUser(ctx context.Context, p *policy, in aiGatewayUserInput) (string, error) {
	userID := strings.TrimSpace(in.UserID)
	if userID == "" {
		return "", errors.New("user_id is required")
	}
	client, workspaceID, branchID, _, err := p.resolveAIGatewayAccess(ctx, aiGatewayTargetInput{
		WorkspaceID: in.WorkspaceID, BranchID: in.BranchID, Region: in.Region,
	})
	if err != nil {
		return "", err
	}
	result, err := client.DescribeAIUserSummaries(ctx, byteplus.DescribeAIUserSummariesParams{
		WorkspaceID: workspaceID, BranchID: branchID, Limit: 1000,
	})
	if err != nil {
		return "", err
	}
	for _, user := range result.Users {
		if strings.EqualFold(user.UserID, userID) {
			return toJSON(user)
		}
	}
	return "", errors.Errorf("AI Gateway user %q was not found", userID)
}

type setAIGatewayUserQuotaInput struct {
	WorkspaceID     string `json:"workspace_id,omitempty" jsonschema:"Supabase workspace (project) id; omit when the server is scoped to a single workspace"`
	BranchID        string `json:"branch_id,omitempty" jsonschema:"branch id; defaults to the workspace's default branch"`
	UserID          string `json:"user_id" jsonschema:"AI Gateway user id"`
	DailyTokenLimit *int64 `json:"daily_token_limit,omitempty" jsonschema:"daily token limit for this user"`
	DailyImageLimit *int64 `json:"daily_image_limit,omitempty" jsonschema:"daily image limit for this user"`
	Reset           bool   `json:"reset,omitempty" jsonschema:"reset the user to the workspace default quota instead of setting explicit limits"`
	Region          string `json:"region,omitempty"`
}

func setAIGatewayUserQuota(ctx context.Context, p *policy, in setAIGatewayUserQuotaInput) (string, error) {
	userID := strings.TrimSpace(in.UserID)
	if userID == "" {
		return "", errors.New("user_id is required")
	}
	if in.Reset && (in.DailyTokenLimit != nil || in.DailyImageLimit != nil) {
		return "", errors.New("reset cannot be combined with explicit limits")
	}
	if !in.Reset && in.DailyTokenLimit == nil && in.DailyImageLimit == nil {
		return "", errors.New("provide daily_token_limit, daily_image_limit, or reset")
	}
	client, workspaceID, branchID, _, err := p.resolveAIGatewayAccess(ctx, aiGatewayTargetInput{
		WorkspaceID: in.WorkspaceID, BranchID: in.BranchID, Region: in.Region,
	})
	if err != nil {
		return "", err
	}
	if err := client.ModifyAIUserQuota(ctx, byteplus.ModifyAIUserQuotaParams{
		WorkspaceID: workspaceID, BranchID: branchID, UserID: userID,
		QuotaCustomized: !in.Reset,
		DailyTokenLimit: in.DailyTokenLimit, DailyImageLimit: in.DailyImageLimit,
	}); err != nil {
		return "", err
	}
	return toJSON(map[string]any{
		"workspace_id": workspaceID,
		"branch_id":    branchID,
		"user_id":      userID,
		"updated":      true,
	})
}

type aiGatewayUsageInput struct {
	WorkspaceID string `json:"workspace_id,omitempty" jsonschema:"Supabase workspace (project) id; omit when the server is scoped to a single workspace"`
	BranchID    string `json:"branch_id,omitempty" jsonschema:"branch id; defaults to the workspace's default branch"`
	UserID      string `json:"user_id,omitempty" jsonschema:"restrict the aggregate to one user"`
	Region      string `json:"region,omitempty"`
}

func getAIGatewayUsage(ctx context.Context, p *policy, in aiGatewayUsageInput) (string, error) {
	client, workspaceID, branchID, _, err := p.resolveAIGatewayAccess(ctx, aiGatewayTargetInput{
		WorkspaceID: in.WorkspaceID, BranchID: in.BranchID, Region: in.Region,
	})
	if err != nil {
		return "", err
	}
	result, err := client.DescribeAIUserSummaries(ctx, byteplus.DescribeAIUserSummariesParams{
		WorkspaceID: workspaceID, BranchID: branchID, Limit: 1000,
	})
	if err != nil {
		return "", err
	}
	wanted := strings.TrimSpace(in.UserID)
	var totalTokens, totalImages, lastDailyTokens, lastDailyImages int64
	users := 0
	for _, user := range result.Users {
		if wanted != "" && !strings.EqualFold(user.UserID, wanted) {
			continue
		}
		users++
		totalTokens += user.TotalTokens
		totalImages += user.TotalImages
		lastDailyTokens += user.LastDailyTokens
		lastDailyImages += user.LastDailyImages
	}
	return toJSON(map[string]any{
		"workspace_id":      workspaceID,
		"branch_id":         branchID,
		"users":             users,
		"total_tokens":      totalTokens,
		"total_images":      totalImages,
		"last_daily_tokens": lastDailyTokens,
		"last_daily_images": lastDailyImages,
	})
}
