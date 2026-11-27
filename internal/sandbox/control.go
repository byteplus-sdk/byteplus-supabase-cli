package sandbox

import (
	"context"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/byteplus"
)

type ControlClient struct {
	client *byteplus.Client
}

func NewControlClient(client *byteplus.Client) ControlClient {
	return ControlClient{client: client}
}

func (c ControlClient) DescribeTemplates(ctx context.Context, params byteplus.DescribeSandboxTemplatesParams) (map[string]interface{}, error) {
	return c.client.DescribeSandboxTemplates(ctx, params)
}

func (c ControlClient) DescribeGlobalQuota(ctx context.Context, workspaceID, branchID string) (map[string]interface{}, error) {
	return c.client.DescribeSandboxGlobalQuota(ctx, workspaceID, branchID)
}

func (c ControlClient) ModifyGlobalQuota(ctx context.Context, workspaceID, branchID string, dailyLimit int64) error {
	return c.client.ModifySandboxGlobalQuota(ctx, workspaceID, branchID, dailyLimit)
}

func (c ControlClient) DescribeUserSummaries(ctx context.Context, params byteplus.DescribeSandboxUserSummariesParams) (map[string]interface{}, error) {
	return c.client.DescribeSandboxUserSummaries(ctx, params)
}
