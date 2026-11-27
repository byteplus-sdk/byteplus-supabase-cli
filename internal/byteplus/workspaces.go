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
	"io"
	"net/http"
	"strings"

	"github.com/byteplus-sdk/byteplus-go-sdk-v2/service/aidap"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/pagination"
	"github.com/go-errors/errors"
)

const (
	EngineTypeSupabase         = "Supabase"
	EngineTypePostgreSQL       = "PostgreSQL"
	engineVersionSupabase124   = "Supabase_1_24"
	engineVersionSupabaseOnRDS = "SupabaseOnRDS_1_24"
	maxWorkspaceLimit          = pagination.MaxLimit
	deletionProtectionEnabled  = "Enabled"
	deletionProtectionDisabled = "Disabled"
)

// supabaseEngineVersions lists every Supabase DBEngineVersion the gateway may
// report. DescribeWorkspaces filters by exact version string, not by engine
// family ("Supabase" alone matches nothing), so this whitelist is what scopes
// the listing to Supabase server-side. ADD NEW SUPABASE VERSIONS HERE when the
// platform ships them, otherwise workspaces on the new version silently drop
// out of `workspaces list`.
var supabaseEngineVersions = []string{
	engineVersionSupabase124,
	engineVersionSupabaseOnRDS,
}

// supabaseEngineFilterValue is the comma-separated DBEngineVersion filter value
// DescribeWorkspaces expects (it ORs multiple values).
func supabaseEngineFilterValue() string {
	return strings.Join(supabaseEngineVersions, ",")
}

// IsManageableEngine reports whether the CLI supports a workspace's engine.
// This client is intentionally scoped to Supabase engine workspaces.
// Untagged workspaces are rejected rather than routed through an ambiguous
// implementation.
func IsManageableEngine(engineType string) bool {
	return engineType == EngineTypeSupabase
}

type ModifyVpcSettingsParams struct {
	WorkspaceID      string
	BranchID         string
	VpcID            string
	SubnetID         string
	InternetProtocol string
}

func (c *Client) ModifyVpcSettings(ctx context.Context, params ModifyVpcSettingsParams) error {
	_, err := c.aidap.ModifyVpcSettingsWithContext(ctx, (&aidap.ModifyVpcSettingsInput{}).
		SetWorkspaceId(params.WorkspaceID).SetBranchId(params.BranchID).
		SetVpcId(params.VpcID).SetSubnetId(params.SubnetID).
		SetInternetProtocol(params.InternetProtocol))
	return err
}

type ListWorkspacesParams struct {
	Search      string
	ProjectName string
	Limit       int
	Offset      int
}

type WorkspaceOverviewParams struct {
	ProjectName string
}

type CreateWorkspaceParams struct {
	WorkspaceName         string
	ProjectName           string
	SuspendTimeoutSeconds *int
}

type WorkspaceTag struct {
	Key    string
	Value  string
	System bool
}

func (c *Client) AddWorkspaceTags(ctx context.Context, workspaceID string, tags []WorkspaceTag) error {
	items := make([]*aidap.TagForAddTagsToWorkspacesInput, 0, len(tags))
	for _, tag := range tags {
		items = append(items, (&aidap.TagForAddTagsToWorkspacesInput{}).
			SetKey(tag.Key).SetValue(tag.Value))
	}
	_, err := c.aidap.AddTagsToWorkspacesWithContext(ctx, (&aidap.AddTagsToWorkspacesInput{}).
		SetWorkspaceIds([]*string{stringPointer(workspaceID)}).SetTags(items))
	if err != nil {
		return errors.Errorf("adding workspace tags: %w", err)
	}
	return nil
}

func (c *Client) RemoveWorkspaceTags(ctx context.Context, workspaceID string, keys []string) error {
	_, err := c.aidap.RemoveTagsFromWorkspacesWithContext(ctx, (&aidap.RemoveTagsFromWorkspacesInput{}).
		SetWorkspaceIds([]*string{stringPointer(workspaceID)}).SetTagKeys(stringPointers(keys)))
	if err != nil {
		return errors.Errorf("removing workspace tags: %w", err)
	}
	return nil
}

type ModifyComputeSettingsParams struct {
	AutoScalingLimitMinCU float64
	AutoScalingLimitMaxCU float64
	SuspendTimeoutSeconds *int
	ServiceType           string
}

type ModifyWorkspaceSettingsParams struct {
	HistoryRetentionHours int
}

// ListWorkspacesResult is one page of a workspace listing.
//
// Total and Count describe the Supabase-only view: this CLI manages a single
// engine, so other engines are dropped before paging, and Total is the number
// of Supabase workspaces the query matches — never the gateway's cross-engine
// total. Count is this page's size, i.e. how far Offset advances to the next
// page.
type ListWorkspacesResult struct {
	// Total is how many Supabase workspaces the query matches in all.
	Total int
	// Count is how many workspaces this page holds.
	Count int
	// Workspaces are this page's Supabase workspaces.
	Workspaces []Workspace `json:"Workspaces"`
}

type CreateWorkspaceResult struct {
	WorkspaceID string    `json:"WorkspaceId"`
	Workspace   Workspace `json:"Workspace"`
}

type DeleteWorkspaceResult struct {
	WorkspaceID string `json:"WorkspaceId"`
}

type WorkspaceOverviewResult struct {
	Overviews []WorkspaceOverview `json:"WorkspaceOverviews"`
}

type WorkspaceOverview struct {
	EngineType     string `json:"EngineType"`
	WorkspaceTotal int    `json:"WorkspaceTotal"`
	RunningTotal   int    `json:"RunningTotal"`
	CreatingTotal  int    `json:"CreatingTotal"`
	UpdatingTotal  int    `json:"UpdatingTotal"`
	StoppedTotal   int    `json:"StoppedTotal"`
	SuspendedTotal int    `json:"SuspendedTotal"`
	ClosedTotal    int    `json:"ClosedTotal"`
	ErrorTotal     int    `json:"ErrorTotal"`
}

// WorkspaceOrganization carries the ownership metadata the gateway reports
// alongside a workspace.
type WorkspaceOrganization struct {
	Department string `json:"Department"`
	Owner      string `json:"Owner"`
	PSM        string `json:"PSM"`
}

type Workspace struct {
	WorkspaceID              string           `json:"WorkspaceId"`
	WorkspaceName            string           `json:"WorkspaceName"`
	RegionID                 string           `json:"RegionId"`
	ProjectName              string           `json:"ProjectName"`
	AccountID                string           `json:"AccountId"`
	EngineType               string           `json:"EngineType"`
	EngineVersion            string           `json:"EngineVersion"`
	WorkspaceStatus          string           `json:"WorkspaceStatus"`
	CreateTime               string           `json:"CreateTime"`
	UpdateTime               string           `json:"UpdateTime"`
	CreationSource           string           `json:"CreationSource"`
	DeletionProtectionStatus string           `json:"DeletionProtectionStatus"`
	InternetProtocol         string           `json:"InternetProtocol"`
	DNSVisibility            bool             `json:"DNSVisibility"`
	SharedPrivateNetwork     bool             `json:"SharedPrivateNetwork"`
	StorageSize              int              `json:"StorageSize"`
	StorageType              string           `json:"StorageType"`
	VpcID                    string           `json:"VpcId"`
	SubnetID                 string           `json:"SubnetId"`
	WorkspaceSetting         WorkspaceSetting `json:"WorkspaceSetting"`
	// Organization.PSM is the workspace's own service name
	// ("aidap.workspace.<workspace-id>"). It is the Consul name the bytedpg
	// driver discovers the database host through, and the identity a BytePG
	// authorization is granted to.
	Organization WorkspaceOrganization `json:"Organization"`
	// A Supabase-engine workspace runs two computes with independent autoscaling
	// ranges: ComputeSettings is the Database (Postgres) compute and
	// BaasComputeSettings is the Supabase (BaaS) compute. SuspendTimeoutSeconds is
	// workspace-level and only reported on BaasComputeSettings.
	ComputeSettings     WorkspaceComputeSettings `json:"ComputeSettings"`
	BaasComputeSettings WorkspaceComputeSettings `json:"BaasComputeSettings"`
	WorkspaceUsage      WorkspaceUsage           `json:"WorkspaceUsage"`
	WorkspaceTags       []WorkspaceTag           `json:"WorkspaceTags"`
}

type WorkspaceSetting struct {
	DeletionProtection    string `json:"DeletionProtection"`
	HistoryRetentionHours int    `json:"HistoryRetentionHours"`
	PublicConnection      string `json:"PublicConnection"`
}

type WorkspaceComputeSettings struct {
	AutoScalingLimitMinCU float64 `json:"AutoScalingLimitMinCU"`
	AutoScalingLimitMaxCU float64 `json:"AutoScalingLimitMaxCU"`
	EnableAnalytics       string  `json:"EnableAnalytics"`
	SuspendTimeoutSeconds int     `json:"SuspendTimeoutSeconds"`
}

type WorkspaceUsage struct {
	DataSizeTotalBytes   int64  `json:"DataSizeTotalBytes"`
	DataSizeUsedBytes    int64  `json:"DataSizeUsedBytes"`
	StorageSizeUsedBytes int64  `json:"StorageSizeUsedBytes"`
	BranchCreatedNum     int64  `json:"BranchCreatedNum"`
	FunctionCallNum      int64  `json:"FunctionCallNum"`
	StatTime             string `json:"StatTime"`
}

// ListWorkspaces returns one page of the site's Supabase workspaces.
//
// This CLI manages a single engine (Supabase), and the gateway filters by
// DBEngineVersion server-side before it paginates, so this is one native
// DescribeWorkspaces call: Limit/Offset are handed to the gateway untouched,
// and Total plus the returned rows are already Supabase-only — PostgreSQL
// instances are never counted. The Action takes no region and one gateway
// serves the whole site, so a single call covers every region.
func (c *Client) ListWorkspaces(ctx context.Context, params ListWorkspacesParams) (ListWorkspacesResult, error) {
	page, err := c.describeWorkspaces(ctx, params)
	if err != nil {
		return ListWorkspacesResult{}, err
	}
	return ListWorkspacesResult{
		Total:      page.Total,
		Count:      len(page.Workspaces),
		Workspaces: page.Workspaces,
	}, nil
}

// workspacePage is a DescribeWorkspaces response. Its Total is the count the
// gateway reports for the query — which, because ListWorkspaces filters by
// DBEngineVersion server-side, is the Supabase-only total.
type workspacePage struct {
	Total      int         `json:"Total"`
	Workspaces []Workspace `json:"Workspaces"`
}

func (c *Client) describeWorkspaces(ctx context.Context, params ListWorkspacesParams) (workspacePage, error) {
	limit := params.Limit
	if limit == 0 {
		limit = maxWorkspaceLimit
	}
	body := map[string]interface{}{
		"SortBy": "update_time", "SortOrder": sortOrderDesc,
		"Limit": limit, "Offset": params.Offset,
		"Filters": []map[string]string{{"Name": "DBEngineVersion", "Value": supabaseEngineFilterValue()}},
	}
	if params.Search != "" {
		body["Search"] = params.Search
	}
	if params.ProjectName != "" {
		body["ProjectName"] = params.ProjectName
	}
	input := (&aidap.DescribeWorkspacesInput{}).
		SetSortBy("update_time").
		SetSortOrder(sortOrderDesc).
		SetLimit(int32(limit)).
		SetOffset(int32(params.Offset)).
		SetFilters([]*aidap.FilterForDescribeWorkspacesInput{
			(&aidap.FilterForDescribeWorkspacesInput{}).
				SetName("DBEngineVersion").SetValue(supabaseEngineFilterValue()),
		})
	if params.Search != "" {
		input.SetSearch(params.Search)
	}
	if params.ProjectName != "" {
		input.SetProjectName(params.ProjectName)
	}
	resp, err := c.aidap.DescribeWorkspacesWithContext(ctx, input)
	if err != nil {
		return workspacePage{}, errors.Errorf("failed to describe workspaces: %w", err)
	}
	var page workspacePage
	if err := remarshal(resp, &page); err != nil {
		return workspacePage{}, err
	}
	return page, nil
}

func (c *Client) CreateSupabaseWorkspace(ctx context.Context, params CreateWorkspaceParams) (CreateWorkspaceResult, error) {
	// No RegionId: CreateWorkspace does not take one (see the Action's request
	// model, which has no such field). It used to be sent anyway, through this
	// raw body rather than the typed request, so the gateway silently dropped
	// it — and the CLI asked the user to pick a region that decided nothing.
	input := (&aidap.CreateWorkspaceInput{}).
		SetEngineType(EngineTypeSupabase).
		SetEngineVersion(engineVersionSupabase124)
	if params.WorkspaceName != "" {
		input.SetWorkspaceName(params.WorkspaceName)
	}
	if params.ProjectName != "" {
		input.SetProjectName(params.ProjectName)
	}
	if params.SuspendTimeoutSeconds != nil {
		input.SetComputeSettings((&aidap.ComputeSettingsForCreateWorkspaceInput{}).
			SetSuspendTimeoutSeconds(int32(*params.SuspendTimeoutSeconds)))
	}
	resp, err := c.aidap.CreateWorkspaceWithContext(ctx, input)
	if err != nil {
		return CreateWorkspaceResult{}, errors.Errorf("failed to create workspace: %w", err)
	}
	var result CreateWorkspaceResult
	if err := remarshal(resp, &result); err != nil {
		return CreateWorkspaceResult{}, err
	}
	return result, nil
}

func (c *Client) DeleteWorkspace(ctx context.Context, workspaceID string) (DeleteWorkspaceResult, error) {
	resp, err := c.aidap.DeleteWorkspaceWithContext(ctx, (&aidap.DeleteWorkspaceInput{}).SetWorkspaceId(workspaceID))
	if err != nil {
		return DeleteWorkspaceResult{}, errors.Errorf("failed to delete workspace: %w", err)
	}
	var result DeleteWorkspaceResult
	if err := remarshal(resp, &result); err != nil {
		return DeleteWorkspaceResult{}, err
	}
	return result, nil
}

func (c *Client) StartWorkspace(ctx context.Context, workspaceID string) error {
	_, err := c.aidap.StartWorkspaceWithContext(ctx, (&aidap.StartWorkspaceInput{}).SetWorkspaceId(workspaceID))
	return err
}

func (c *Client) StopWorkspace(ctx context.Context, workspaceID string) error {
	_, err := c.aidap.StopWorkspaceWithContext(ctx, (&aidap.StopWorkspaceInput{}).SetWorkspaceId(workspaceID))
	return err
}

// SuspendWorkspace hibernates the whole workspace. It is distinct from
// StopWorkspace: a suspended workspace wakes implicitly on the next request,
// while a stopped one must be started explicitly.
func (c *Client) SuspendWorkspace(ctx context.Context, workspaceID string) error {
	if _, err := c.aidap.SuspendWorkspaceWithContext(ctx, (&aidap.SuspendWorkspaceInput{}).SetWorkspaceId(workspaceID)); err != nil {
		return errors.Errorf("failed to suspend workspace: %w", err)
	}
	return nil
}

// WakeWorkspace wakes a suspended workspace. The platform exposes no dedicated
// wake Action: resolving the endpoint returns the address, and one HTTP request
// to it triggers the cold start. The returned status code is whatever the
// instance answered with, so a non-2xx reply while it boots is reported rather
// than treated as a failure.
func (c *Client) WakeWorkspace(ctx context.Context, workspaceID string) (string, int, error) {
	endpoints, err := c.DescribeWorkspaceEndpoints(ctx, DescribeWorkspaceEndpointsParams{WorkspaceID: workspaceID})
	if err != nil {
		return "", 0, err
	}
	domain := firstEndpointDomain(endpoints)
	if domain == "" {
		return "", 0, errors.Errorf("workspace %s has no endpoint address to wake", workspaceID)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://"+domain, nil)
	if err != nil {
		return "", 0, errors.Errorf("failed to build the wake request: %w", err)
	}
	resp, err := (&http.Client{Timeout: managementAPIRequestTimeout}).Do(req)
	if err != nil {
		return domain, 0, errors.Errorf("failed to wake workspace via %s: %w", domain, err)
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
	return domain, resp.StatusCode, nil
}

// firstEndpointDomain returns the first endpoint address domain, which is what
// a request must target in order to trigger a cold start.
func firstEndpointDomain(endpoints DescribeWorkspaceEndpointsResult) string {
	for _, endpoint := range endpoints.Endpoints {
		for _, address := range endpoint.Addresses {
			if domain := strings.TrimSpace(address.AddressDomain); domain != "" {
				return domain
			}
		}
	}
	return ""
}

func (c *Client) ModifyWorkspaceName(ctx context.Context, workspaceID, workspaceName string) error {
	_, err := c.aidap.ModifyWorkspaceNameWithContext(ctx, (&aidap.ModifyWorkspaceNameInput{}).
		SetWorkspaceId(workspaceID).SetWorkspaceName(workspaceName))
	return err
}

func (c *Client) ModifyWorkspaceDeletionProtectionPolicy(ctx context.Context, workspaceID string, enabled bool) error {
	deletionProtection := deletionProtectionDisabled
	if enabled {
		deletionProtection = deletionProtectionEnabled
	}
	_, err := c.aidap.ModifyWorkspaceDeletionProtectionPolicyWithContext(ctx,
		(&aidap.ModifyWorkspaceDeletionProtectionPolicyInput{}).
			SetWorkspaceId(workspaceID).SetDeletionProtection(deletionProtection))
	return err
}

func (c *Client) ModifyComputeSettings(ctx context.Context, workspaceID string, params ModifyComputeSettingsParams) (Workspace, error) {
	input := (&aidap.ModifyComputeSettingsInput{}).
		SetWorkspaceId(workspaceID).
		SetAutoScalingLimitMinCU(params.AutoScalingLimitMinCU).
		SetAutoScalingLimitMaxCU(params.AutoScalingLimitMaxCU)
	if params.ServiceType != "" {
		input.SetServiceType(params.ServiceType)
	}
	if params.SuspendTimeoutSeconds != nil {
		input.SetSuspendTimeoutSeconds(int32(*params.SuspendTimeoutSeconds))
	}
	resp, err := c.aidap.ModifyComputeSettingsWithContext(ctx, input)
	if err != nil {
		return Workspace{}, errors.Errorf("failed to modify compute settings: %w", err)
	}
	var out struct {
		Workspace Workspace `json:"Workspace"`
	}
	if err := remarshal(resp, &out); err != nil {
		return Workspace{}, err
	}
	return out.Workspace, nil
}

func (c *Client) ModifyWorkspaceSettings(ctx context.Context, workspaceID string, params ModifyWorkspaceSettingsParams) (Workspace, error) {
	resp, err := c.aidap.ModifyWorkspaceSettingsWithContext(ctx, (&aidap.ModifyWorkspaceSettingsInput{}).
		SetWorkspaceId(workspaceID).
		SetWorkspaceSettings((&aidap.WorkspaceSettingsForModifyWorkspaceSettingsInput{}).
			SetHistoryRetentionHours(int32(params.HistoryRetentionHours))))
	if err != nil {
		return Workspace{}, errors.Errorf("failed to modify workspace settings: %w", err)
	}
	var out struct {
		Workspace Workspace `json:"Workspace"`
	}
	if err := remarshal(resp, &out); err != nil {
		return Workspace{}, err
	}
	return out.Workspace, nil
}

// DescribeWorkspaceOverview returns per-engine workspace counts grouped by
// status. It sends no EngineType, so the gateway returns a group per engine;
// the caller keeps the engines the CLI manages. Restricting the request to
// Supabase, as it once did, is what left PostgreSQL out of the overview.
func (c *Client) DescribeWorkspaceOverview(ctx context.Context, params WorkspaceOverviewParams) (WorkspaceOverviewResult, error) {
	input := (&aidap.DescribeWorkspaceOverviewInput{})
	if params.ProjectName != "" {
		input.SetProjectName(params.ProjectName)
	}
	resp, err := c.aidap.DescribeWorkspaceOverviewWithContext(ctx, input)
	if err != nil {
		return WorkspaceOverviewResult{}, errors.Errorf("failed to describe workspace overview: %w", err)
	}
	var result WorkspaceOverviewResult
	if err := remarshal(resp, &result); err != nil {
		return WorkspaceOverviewResult{}, err
	}
	return result, nil
}

type DescribeWorkspaceDetailResult struct {
	Workspace Workspace
}

type DescribeAPIKeysParams struct {
	WorkspaceID string
	BranchID    string
	Limit       int
	Offset      int
}

type DescribeAPIKeysResult struct {
	Total   int
	APIKeys []APIKey
}

type DescribeDefaultBranchResult struct {
	Branch Branch
}

func (c *Client) DescribeWorkspaceDetail(ctx context.Context, workspaceID string) (DescribeWorkspaceDetailResult, error) {
	resp, err := c.aidap.DescribeWorkspaceDetailWithContext(ctx, (&aidap.DescribeWorkspaceDetailInput{}).
		SetWorkspaceId(workspaceID))
	if err != nil {
		return DescribeWorkspaceDetailResult{}, errors.Errorf("failed to describe workspace detail: %w", err)
	}
	var out struct {
		Workspace Workspace `json:"Workspace"`
	}
	if err := remarshal(resp, &out); err != nil {
		return DescribeWorkspaceDetailResult{}, errors.Errorf("failed to decode workspace detail: %w", err)
	}
	// The Database ComputeSettings omits SuspendTimeoutSeconds (it is a
	// workspace-level setting reported on BaasComputeSettings). Backfill it so
	// callers reading ComputeSettings still see the effective value.
	if out.Workspace.ComputeSettings.SuspendTimeoutSeconds == 0 {
		out.Workspace.ComputeSettings.SuspendTimeoutSeconds = out.Workspace.BaasComputeSettings.SuspendTimeoutSeconds
	}
	return DescribeWorkspaceDetailResult{Workspace: out.Workspace}, nil
}

func (c *Client) DescribeDefaultBranch(ctx context.Context, workspaceID string) (DescribeDefaultBranchResult, error) {
	resp, err := c.aidap.DescribeDefaultBranchWithContext(ctx, (&aidap.DescribeDefaultBranchInput{}).
		SetWorkspaceId(workspaceID))
	if err != nil {
		return DescribeDefaultBranchResult{}, errors.Errorf("failed to describe default branch: %w", err)
	}
	var out struct {
		Branch Branch `json:"Branch"`
	}
	if err := remarshal(resp, &out); err != nil {
		return DescribeDefaultBranchResult{}, errors.Errorf("failed to decode default branch: %w", err)
	}
	return DescribeDefaultBranchResult{Branch: out.Branch}, nil
}

func (c *Client) DescribeAPIKeys(ctx context.Context, params DescribeAPIKeysParams) (DescribeAPIKeysResult, error) {
	limit := params.Limit
	if limit == 0 {
		limit = maxWorkspaceLimit
	}
	input := (&aidap.DescribeAPIKeysInput{}).
		SetWorkspaceId(params.WorkspaceID).
		SetLimit(int32(limit)).
		SetOffset(int32(params.Offset))
	if params.BranchID != "" {
		input.SetBranchId(params.BranchID)
	}
	resp, err := c.aidap.DescribeAPIKeysWithContext(ctx, input)
	if err != nil {
		return DescribeAPIKeysResult{}, errors.Errorf("failed to describe api keys: %w", err)
	}
	var out struct {
		Total   int      `json:"Total"`
		APIKeys []APIKey `json:"APIKeys"`
	}
	if err := remarshal(resp, &out); err != nil {
		return DescribeAPIKeysResult{}, err
	}
	return DescribeAPIKeysResult{Total: out.Total, APIKeys: out.APIKeys}, nil
}
