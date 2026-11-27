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
	"strings"
	"time"

	"github.com/byteplus-sdk/byteplus-go-sdk-v2/service/aidap"
	"github.com/cenkalti/backoff/v4"
	"github.com/go-errors/errors"
)

// A freshly created Pages project is briefly "changing" on the backend, during
// which binding it fails with ServiceUnavailable. Retry a few times instead of
// surfacing a transient state as a publish failure.
const (
	pagesTransitionMaxRetries    uint64 = 4
	pagesTransitionRetryInterval        = 3 * time.Second
)

// isPagesResourceChanging reports whether the gateway refused a write because
// the Pages resource is still being provisioned or reconfigured.
func isPagesResourceChanging(err error) bool {
	if err == nil {
		return false
	}
	details := BytePlusErrorDetailsFromErr(err)
	errorText := strings.ToLower(err.Error())
	if strings.Contains(errorText, "temporarily unavailable") {
		return false
	}
	if !strings.EqualFold(details.ErrorCode, "ServiceUnavailable") &&
		!strings.Contains(errorText, "serviceunavailable") {
		return false
	}
	message := strings.ToLower(details.Message)
	if message == "" {
		message = errorText
	}
	return strings.Contains(message, "正在变配") ||
		strings.Contains(message, " is changing") ||
		strings.Contains(message, "resource is changing") ||
		strings.Contains(message, "being reconfigured")
}

// PagesTarget names the branch a Pages command operates on.
type PagesTarget struct {
	WorkspaceID string
	BranchID    string
}

// PagesProject is one IGA Pages project as returned by the ByteAIDAP control
// plane (ListPagesProject / DescribePagesBinding).
type PagesProject struct {
	PagesProjectID   string
	PagesProjectName string
	Status           string
	LatestDeploy     string
	PreviewDomain    string
	CreateTime       string
	UpdateTime       string
}

// PagesBinding ties a Pages project to a Supabase workspace branch and records
// which Supabase environment variables the binding injects into the build.
type PagesBinding struct {
	WorkspaceID     string
	BranchID        string
	PagesProjectID  string
	EnvVarNames     []string
	FrameworkPrefix string
}

// PagesBindingResult is the control-plane view of a branch's Pages binding. It
// is empty when the branch has no Pages project bound.
type PagesBindingResult struct {
	Binding      PagesBinding
	PagesProject PagesProject
}

// PagesProjectList is one page of the account's Pages projects.
type PagesProjectList struct {
	Total      int
	PageNumber int
	PageSize   int
	Projects   []PagesProject
}

// PagesProjectConfig is the build configuration a Pages project carries.
type PagesProjectConfig struct {
	Framework     *string
	RootDir       *string
	OutputDir     *string
	BuildCmd      *string
	InstallCmd    *string
	NodejsVersion *string
}

// PagesDeploy is one deployment run of a Pages project.
type PagesDeploy struct {
	DeployID       string
	PagesProjectID string
	ResourceID     string
	Status         string
	PreviewDomain  string
	CreateTime     string
	UpdateTime     string
}

// PagesDeployList is one page of a project's deployment runs.
type PagesDeployList struct {
	Total   int
	Deploys []PagesDeploy
}

// PagesDeployment is the branch's bound Pages project as the data plane reports
// it, which is what `pages get` prints.
type PagesDeployment struct {
	Binding      PagesBinding
	PagesProject PagesProject
}

// ListPagesProjects enumerates the account's Pages projects. The control-plane
// Action is account-scoped: it takes a name filter and pagination, not a
// workspace. Use DescribePagesBinding for the branch-scoped view.
func (c *Client) ListPagesProjects(ctx context.Context, name string, limit, offset int) (PagesProjectList, error) {
	return c.ListPagesProjectsFiltered(ctx, ListPagesProjectsParams{Name: name, Limit: limit, Offset: offset})
}

// ListPagesProjectsParams narrows the account-level Pages project listing. The
// workspace/branch filter is the one the backend exposes; leaving it empty lists
// every project the caller can see.
type ListPagesProjectsParams struct {
	Name        string
	WorkspaceID string
	BranchID    string
	Limit       int
	Offset      int
}

// ListPagesProjectsFiltered is ListPagesProjects plus the optional Supabase
// workspace/branch filter.
func (c *Client) ListPagesProjectsFiltered(ctx context.Context, params ListPagesProjectsParams) (PagesProjectList, error) {
	name := strings.TrimSpace(params.Name)
	input := (&aidap.ListPagesProjectInput{})
	if name != "" {
		input.SetName(name)
	}
	workspaceID := strings.TrimSpace(params.WorkspaceID)
	branchID := strings.TrimSpace(params.BranchID)
	if workspaceID != "" || branchID != "" {
		filter := (&aidap.VolcSupabaseFilterForListPagesProjectInput{})
		if workspaceID != "" {
			filter.SetWorkspaceId(workspaceID)
		}
		if branchID != "" {
			filter.SetBranchId(branchID)
		}
		input.SetVolcSupabaseFilter(filter)
	}
	if params.Limit > 0 {
		input.SetPageNumber(int32(pagesPageNumber(params.Limit, params.Offset)))
		input.SetPageSize(int32(params.Limit))
	}
	resp, err := c.aidap.ListPagesProjectWithContext(ctx, input)
	if err != nil {
		return PagesProjectList{}, errors.Errorf("failed to list Pages projects: %w", err)
	}
	var result struct {
		Total      int                  `json:"Total"`
		PageNumber int                  `json:"PageNumber"`
		PageSize   int                  `json:"PageSize"`
		Projects   []pagesProjectResult `json:"Projects"`
	}
	if err := remarshal(resp, &result); err != nil {
		return PagesProjectList{}, err
	}
	list := PagesProjectList{Total: result.Total, PageNumber: result.PageNumber, PageSize: result.PageSize}
	for _, project := range result.Projects {
		list.Projects = append(list.Projects, project.project())
	}
	return list, nil
}

// DescribePagesBinding returns the Pages project bound to one branch, including
// the environment variable names the binding injects into the Pages build.
func (c *Client) DescribePagesBinding(ctx context.Context, workspaceID, branchID string) (PagesBindingResult, error) {
	resp, err := c.aidap.DescribePagesBindingWithContext(ctx, (&aidap.DescribePagesBindingInput{}).
		SetWorkspaceId(workspaceID).SetBranchId(branchID))
	if err != nil {
		return PagesBindingResult{}, errors.Errorf("failed to describe Pages binding: %w", err)
	}
	var result struct {
		Binding      pagesBindingResult `json:"Binding"`
		PagesProject pagesProjectResult `json:"PagesProject"`
	}
	if err := remarshal(resp, &result); err != nil {
		return PagesBindingResult{}, err
	}
	return PagesBindingResult{
		Binding:      result.Binding.binding(),
		PagesProject: result.PagesProject.project(),
	}, nil
}

// BindPagesProject binds an existing Pages project to a branch. CustomPrefix and
// FrameworkPrefix are only needed when the project is already bound to another
// branch: the first binding owns the plain environment variable names, and any
// additional branch must namespace them.
func (c *Client) BindPagesProject(ctx context.Context, params BindPagesProjectParams) error {
	bind := func() error {
		input := (&aidap.BindPagesProjectInput{}).
			SetWorkspaceId(params.WorkspaceID).
			SetBranchId(params.BranchID).
			SetPagesProjectId(params.PagesProjectID)
		if prefix := strings.TrimSpace(params.CustomPrefix); prefix != "" {
			input.SetCustomPrefix(prefix)
		}
		if prefix := strings.TrimSpace(params.FrameworkPrefix); prefix != "" {
			input.SetFrameworkPrefix(prefix)
		}
		_, err := c.aidap.BindPagesProjectWithContext(ctx, input)
		if err != nil && isPagesResourceChanging(err) {
			return err
		}
		if err != nil {
			return backoff.Permanent(err)
		}
		return nil
	}
	policy := backoff.WithContext(backoff.WithMaxRetries(
		backoff.NewConstantBackOff(pagesTransitionRetryInterval),
		pagesTransitionMaxRetries,
	), ctx)
	if err := backoff.Retry(bind, policy); err != nil {
		return errors.Errorf("failed to bind Pages project: %w", err)
	}
	return nil
}

// UnbindPagesProject removes the Pages binding from a branch. The Pages project
// itself is account-level and is not deleted.
func (c *Client) UnbindPagesProject(ctx context.Context, workspaceID, branchID string) error {
	if _, err := c.aidap.UnbindPagesProjectWithContext(ctx, (&aidap.UnbindPagesProjectInput{}).
		SetWorkspaceId(workspaceID).SetBranchId(branchID)); err != nil {
		return errors.Errorf("failed to unbind Pages project: %w", err)
	}
	return nil
}

// PagesEnvVar is one Supabase environment variable the Pages binding can inject
// into a deployment build.
type PagesEnvVar struct {
	Key   string
	Value string
}

// DescribeSupabaseDeployEnvVars lists the Supabase environment variables
// available to a Pages deployment for one branch. It is the read side of
// SyncPagesDeployEnvVars: the same values, before they are pushed into Pages.
func (c *Client) DescribeSupabaseDeployEnvVars(ctx context.Context, workspaceID, branchID string) ([]PagesEnvVar, error) {
	resp, err := c.aidap.DescribeSupabaseDeployEnvVarsWithContext(ctx, (&aidap.DescribeSupabaseDeployEnvVarsInput{}).
		SetWorkspaceId(workspaceID).SetBranchId(branchID))
	if err != nil {
		return nil, errors.Errorf("failed to describe Pages environment variables: %w", err)
	}
	var result struct {
		EnvVars []struct {
			Key   string `json:"Key"`
			Value string `json:"Value"`
		} `json:"EnvVars"`
	}
	if err := remarshal(resp, &result); err != nil {
		return nil, err
	}
	vars := make([]PagesEnvVar, 0, len(result.EnvVars))
	for _, item := range result.EnvVars {
		vars = append(vars, PagesEnvVar{Key: item.Key, Value: item.Value})
	}
	return vars, nil
}

// SyncPagesDeployEnvVars re-reads the bound branch's Supabase environment
// variables into the Pages project, so the next build sees current values.
func (c *Client) SyncPagesDeployEnvVars(ctx context.Context, workspaceID, branchID, pagesProjectID string) error {
	if _, err := c.aidap.SyncPagesDeployEnvVarsWithContext(ctx, (&aidap.SyncPagesDeployEnvVarsInput{}).
		SetWorkspaceId(workspaceID).SetBranchId(branchID).SetPagesProjectId(pagesProjectID)); err != nil {
		return errors.Errorf("failed to sync Pages environment variables: %w", err)
	}
	return nil
}

type BindPagesProjectParams struct {
	WorkspaceID     string
	BranchID        string
	PagesProjectID  string
	CustomPrefix    string
	FrameworkPrefix string
}

type pagesBindingResult struct {
	WorkspaceID     string   `json:"WorkspaceId"`
	BranchID        string   `json:"BranchId"`
	PagesProjectID  string   `json:"PagesProjectId"`
	EnvVarNames     []string `json:"EnvVarNames"`
	FrameworkPrefix string   `json:"FrameworkPrefix"`
}

func (r pagesBindingResult) binding() PagesBinding {
	return PagesBinding{
		WorkspaceID: r.WorkspaceID, BranchID: r.BranchID, PagesProjectID: r.PagesProjectID,
		EnvVarNames: append([]string(nil), r.EnvVarNames...), FrameworkPrefix: r.FrameworkPrefix,
	}
}

type pagesProjectResult struct {
	PagesProjectID   string `json:"PagesProjectId"`
	PagesProjectName string `json:"PagesProjectName"`
	Status           string `json:"Status"`
	LatestDeploy     string `json:"LatestDeploy"`
	PreviewDomain    string `json:"PreviewDomain"`
	CreateTime       string `json:"CreateTime"`
	UpdateTime       string `json:"UpdateTime"`
}

func (r pagesProjectResult) project() PagesProject {
	return PagesProject{
		PagesProjectID: r.PagesProjectID, PagesProjectName: r.PagesProjectName, Status: r.Status,
		LatestDeploy: r.LatestDeploy, PreviewDomain: r.PreviewDomain,
		CreateTime: r.CreateTime, UpdateTime: r.UpdateTime,
	}
}

func pagesPageNumber(limit, offset int) int {
	if limit <= 0 {
		return 1
	}
	return offset/limit + 1
}
