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

package byteplus

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/byteplus-sdk/byteplus-go-sdk-v2/service/aidap"
	"github.com/go-errors/errors"
)

// AI Gateway control-plane APIs. Chat/model inference goes over the branch
// data plane (an OpenAI-compatible endpoint), not through AIDAP.

type AIGlobalQuota struct {
	DailyTokenLimit int64
	DailyImageLimit int64
}

type AIUserQuota struct {
	UserID          string
	UserName        string
	Email           string
	Phone           string
	CreateTime      string
	LastSignInTime  string
	QuotaCustomized bool
	DailyTokenLimit int64
	DailyImageLimit int64
	LastDailyTokens int64
	TotalTokens     int64
	LastDailyImages int64
	TotalImages     int64
}

type DescribeAIUserSummariesParams struct {
	WorkspaceID string
	BranchID    string
	Limit       int
	Offset      int
}

type DescribeAIUserSummariesResult struct {
	Total int
	Users []AIUserQuota
}

type ModifyAIUserQuotaParams struct {
	WorkspaceID     string
	BranchID        string
	UserID          string
	QuotaCustomized bool
	DailyTokenLimit *int64
	DailyImageLimit *int64
}

func (c *Client) DescribeAIModels(ctx context.Context, workspaceID, branchID string) (map[string]interface{}, error) {
	output, err := c.aidap.DescribeBaasAIModelsWithContext(ctx, (&aidap.DescribeBaasAIModelsInput{}).
		SetWorkspaceId(workspaceID).SetBranchId(branchID))
	if err != nil {
		return nil, err
	}
	var result map[string]interface{}
	data, err := json.Marshal(output)
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, err
	}
	return result, nil
}

func (c *Client) DescribeAIGlobalQuota(ctx context.Context, workspaceID, branchID string) (AIGlobalQuota, error) {
	output, err := c.aidap.DescribeBaasAIGlobalQuotaWithContext(ctx, (&aidap.DescribeBaasAIGlobalQuotaInput{}).
		SetWorkspaceId(workspaceID).SetBranchId(branchID))
	if err != nil {
		return AIGlobalQuota{}, err
	}
	var out AIGlobalQuota
	if output.UserDefaultQuota != nil {
		out.DailyTokenLimit = int64Value(output.UserDefaultQuota.DailyTokenLimit)
		out.DailyImageLimit = int64Value(output.UserDefaultQuota.DailyImageLimit)
	}
	return out, nil
}

// ModifyAIGlobalQuotaWithLimits updates only the limits the caller supplied, so
// a token-only change does not reset the image limit.
func (c *Client) ModifyAIGlobalQuotaWithLimits(ctx context.Context, workspaceID, branchID string, dailyTokenLimit, dailyImageLimit *int64) error {
	quota := map[string]interface{}{}
	if dailyTokenLimit != nil {
		quota["DailyTokenLimit"] = *dailyTokenLimit
	}
	if dailyImageLimit != nil {
		quota["DailyImageLimit"] = *dailyImageLimit
	}
	if len(quota) == 0 {
		return errors.New("at least one of DailyTokenLimit or DailyImageLimit must be set")
	}
	input := (&aidap.ModifyBaasAIGlobalQuotaInput{}).
		SetWorkspaceId(workspaceID).SetBranchId(branchID).
		SetUserDefaultQuota((&aidap.UserDefaultQuotaForModifyBaasAIGlobalQuotaInput{}).
			SetDailyTokenLimit(valueOrZero(dailyTokenLimit)).
			SetDailyImageLimit(valueOrZero(dailyImageLimit)))
	_, err := c.aidap.ModifyBaasAIGlobalQuotaWithContext(ctx, input)
	return err
}

func (c *Client) DescribeAIUserSummaries(ctx context.Context, params DescribeAIUserSummariesParams) (DescribeAIUserSummariesResult, error) {
	input := (&aidap.DescribeBaasAIUserSummariesInput{}).
		SetWorkspaceId(params.WorkspaceID).SetBranchId(params.BranchID)
	if params.Limit > 0 {
		input.SetLimit(int32(params.Limit))
	}
	if params.Offset > 0 {
		input.SetOffset(int32(params.Offset))
	}
	output, err := c.aidap.DescribeBaasAIUserSummariesWithContext(ctx, input)
	if err != nil {
		return DescribeAIUserSummariesResult{}, err
	}
	out := DescribeAIUserSummariesResult{Total: int(int32Value(output.Total))}
	for _, item := range output.UserSummaryItems {
		user := AIUserQuota{
			UserID: stringValue(item.UserId), UserName: stringValue(item.UserName), Email: stringValue(item.Email),
			Phone: stringValue(item.Phone), CreateTime: stringValue(item.CreateTime),
			LastSignInTime: stringValue(item.LastSignInTime), QuotaCustomized: boolValue(item.QuotaCustomized),
		}
		if item.CustomQuota != nil {
			user.DailyTokenLimit = int64Value(item.CustomQuota.DailyTokenLimit)
			user.DailyImageLimit = int64Value(item.CustomQuota.DailyImageLimit)
		}
		if item.Usage != nil {
			user.LastDailyTokens = int64Value(item.Usage.LastDailyTokens)
			user.TotalTokens = int64Value(item.Usage.TotalTokens)
			user.LastDailyImages = int64Value(item.Usage.LastDailyImages)
			user.TotalImages = int64Value(item.Usage.TotalImages)
		}
		out.Users = append(out.Users, user)
	}
	return out, nil
}

func (c *Client) ModifyAIUserQuota(ctx context.Context, params ModifyAIUserQuotaParams) error {
	item := (&aidap.UserQuotaItemForModifyBaasAIUserQuotasInput{}).
		SetUserId(params.UserID).SetQuotaCustomized(params.QuotaCustomized)
	if params.QuotaCustomized {
		quota := (&aidap.CustomQuotaForModifyBaasAIUserQuotasInput{})
		if params.DailyTokenLimit != nil {
			quota.SetDailyTokenLimit(*params.DailyTokenLimit)
		}
		if params.DailyImageLimit != nil {
			quota.SetDailyImageLimit(*params.DailyImageLimit)
		}
		item.SetCustomQuota(quota)
	}
	_, err := c.aidap.ModifyBaasAIUserQuotasWithContext(ctx, (&aidap.ModifyBaasAIUserQuotasInput{}).
		SetWorkspaceId(params.WorkspaceID).SetBranchId(params.BranchID).
		SetUserQuotaItems([]*aidap.UserQuotaItemForModifyBaasAIUserQuotasInput{item}))
	return err
}

func aiScope(workspaceID, branchID string) map[string]interface{} {
	body := map[string]interface{}{}
	if strings.TrimSpace(workspaceID) != "" {
		body["WorkspaceId"] = strings.TrimSpace(workspaceID)
	}
	if strings.TrimSpace(branchID) != "" {
		body["BranchId"] = strings.TrimSpace(branchID)
	}
	return body
}

func valueOrZero(value *int64) int64 {
	if value == nil {
		return 0
	}
	return *value
}

func int64Value(value *int64) int64 {
	if value == nil {
		return 0
	}
	return *value
}

func int32Value(value *int32) int32 {
	if value == nil {
		return 0
	}
	return *value
}

func boolValue(value *bool) bool {
	if value == nil {
		return false
	}
	return *value
}
