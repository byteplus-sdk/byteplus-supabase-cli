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
	"fmt"
	"strings"

	"github.com/byteplus-sdk/byteplus-go-sdk-v2/service/iam20210801"
	"github.com/go-errors/errors"
)

type Project struct {
	ProjectID   string `json:"ProjectId"`
	ProjectName string `json:"ProjectName"`
	ProjectDesc string `json:"ProjectDesc"`
	Owner       string `json:"Owner"`
	CreateTime  string `json:"CreateTime"`
	UpdateTime  string `json:"UpdateTime"`
}

type ListProjectsResult struct {
	Total    int       `json:"Total"`
	Projects []Project `json:"Projects"`
}

type ListProjectsParams struct {
	Limit  int
	Offset int
	Search string
}

func (p ListProjectsParams) normalize() ListProjectsParams {
	if p.Limit <= 0 || p.Limit > maxWorkspaceLimit {
		p.Limit = maxWorkspaceLimit
	}
	if p.Offset < 0 {
		p.Offset = 0
	}
	p.Search = strings.TrimSpace(p.Search)
	return p
}

func buildListProjectsInput(params ListProjectsParams) *iam20210801.ListProjectsInput {
	params = params.normalize()
	input := (&iam20210801.ListProjectsInput{}).
		SetLimit(int32(params.Limit)).
		SetOffset(int32(params.Offset)).
		SetWithParentProject(1)
	if params.Search != "" {
		input.SetQuery(params.Search)
	}
	return input
}

func mapListProjectsOutput(output *iam20210801.ListProjectsOutput) ListProjectsResult {
	if output == nil {
		return ListProjectsResult{}
	}
	result := ListProjectsResult{
		Projects: make([]Project, 0, len(output.Projects)),
	}
	if output.Total != nil {
		result.Total = int(*output.Total)
	}
	for _, item := range output.Projects {
		if item == nil {
			continue
		}
		result.Projects = append(result.Projects, Project{
			ProjectID:   stringValue(item.ProjectName),
			ProjectName: stringValue(item.DisplayName),
			ProjectDesc: stringValue(item.Description),
			CreateTime:  stringValue(item.CreateDate),
			UpdateTime:  stringValue(item.UpdateDate),
		})
	}
	return result
}

func (c *Client) ListProjects(ctx context.Context, limit, offset int, search ...string) (ListProjectsResult, error) {
	if c.iam == nil {
		return ListProjectsResult{}, errors.New("BytePlus IAM client is unavailable")
	}
	query := ""
	if len(search) > 0 {
		query = search[0]
	}
	params := ListProjectsParams{Limit: limit, Offset: offset, Search: query}.normalize()
	output, err := c.iam.ListProjectsWithContext(ctx, buildListProjectsInput(params))
	if err != nil {
		return ListProjectsResult{}, fmt.Errorf("listing BytePlus projects: %w", err)
	}
	return mapListProjectsOutput(output), nil
}

func (c *Client) ListProjectsFiltered(ctx context.Context, limit, offset int, search string, owners ...string) (ListProjectsResult, error) {
	normalizedOwners := make([]string, 0, len(owners))
	for _, owner := range owners {
		if owner = strings.TrimSpace(owner); owner != "" {
			normalizedOwners = append(normalizedOwners, owner)
		}
	}
	if len(normalizedOwners) == 0 {
		return c.ListProjects(ctx, limit, offset, search)
	}

	projects, err := c.ListAllProjects(ctx, search)
	if err != nil {
		return ListProjectsResult{}, err
	}
	filtered := make([]Project, 0, len(projects))
	for _, project := range projects {
		for _, owner := range normalizedOwners {
			if strings.EqualFold(strings.TrimSpace(project.Owner), owner) {
				filtered = append(filtered, project)
				break
			}
		}
	}
	if offset < 0 {
		offset = 0
	}
	if offset > len(filtered) {
		offset = len(filtered)
	}
	end := offset + limit
	if end > len(filtered) {
		end = len(filtered)
	}
	return ListProjectsResult{
		Total:    len(filtered),
		Projects: filtered[offset:end],
	}, nil
}

func (c *Client) ListAllProjects(ctx context.Context, search ...string) ([]Project, error) {
	return c.ListAllProjectsFrom(ctx, 0, search...)
}

func (c *Client) ListAllProjectsFrom(ctx context.Context, offset int, search ...string) ([]Project, error) {
	var projects []Project
	for {
		page, err := c.ListProjects(ctx, maxWorkspaceLimit, offset, search...)
		if err != nil {
			return nil, err
		}
		projects = append(projects, page.Projects...)
		if len(page.Projects) == 0 || offset+len(page.Projects) >= page.Total {
			return projects, nil
		}
		offset += len(page.Projects)
	}
}

type CreateProjectParams struct {
	ProjectName string
	ProjectID   string
	ProjectDesc string
	ParentID    int32
}

type ListFavoritesResult struct {
	Total     int       `json:"Total"`
	Favorites []Project `json:"Favorites"`
}

func (c *Client) CreateProject(ctx context.Context, params CreateProjectParams) (Project, error) {
	if c.iam == nil {
		return Project{}, errors.New("BytePlus IAM client is unavailable")
	}
	input := (&iam20210801.CreateProjectInput{}).
		SetProjectName(params.ProjectID)
	if params.ProjectName != "" {
		input.SetDisplayName(params.ProjectName)
	}
	if params.ProjectDesc != "" {
		input.SetDescription(params.ProjectDesc)
	}
	resp, err := c.iam.CreateProjectWithContext(ctx, input)
	if err != nil {
		return Project{}, errors.Errorf("failed to create project: %w", err)
	}
	result := Project{
		ProjectID:   stringValue(resp.ProjectName),
		ProjectName: stringValue(resp.DisplayName),
		ProjectDesc: stringValue(resp.Description),
		CreateTime:  stringValue(resp.CreateDate),
		UpdateTime:  stringValue(resp.UpdateDate),
	}
	if result.ProjectID == "" {
		result.ProjectID = params.ProjectID
	}
	if result.ProjectName == "" {
		result.ProjectName = params.ProjectName
	}
	return result, nil
}

func (c *Client) ListFavoriteProjects(ctx context.Context, limit, offset int, search string) (ListFavoritesResult, error) {
	if limit <= 0 || limit > maxWorkspaceLimit {
		limit = maxWorkspaceLimit
	}
	body := map[string]interface{}{"ResourceType": "Project", "Limit": limit, "Offset": offset}
	if strings.TrimSpace(search) != "" {
		body["Search"] = strings.TrimSpace(search)
	}
	resp, err := c.legacyAction(ctx, "DescribeFavorites", body)
	if err != nil {
		return ListFavoritesResult{}, errors.Errorf("failed to describe favorite projects: %w", err)
	}
	// DescribeFavorites wraps each project in a favorite envelope: the top-level
	// CreateTime/UpdateTime are the *favorited-at* times, while the project's own
	// identity (ProjectId, ProjectName, Owner, ...) is nested under "Project".
	// Decode that shape and lift the nested project out so callers keep seeing
	// plain Project records — otherwise only the coincidentally-named top-level
	// timestamps would populate and every other column would render blank.
	var raw struct {
		Total     int `json:"Total"`
		Favorites []struct {
			Project Project `json:"Project"`
		} `json:"Favorites"`
	}
	if err := remarshal(resp, &raw); err != nil {
		return ListFavoritesResult{}, err
	}
	result := ListFavoritesResult{
		Total:     raw.Total,
		Favorites: make([]Project, 0, len(raw.Favorites)),
	}
	for _, favorite := range raw.Favorites {
		result.Favorites = append(result.Favorites, favorite.Project)
	}
	return result, nil
}

func (c *Client) ListAllFavoriteProjects(ctx context.Context, search string) ([]Project, error) {
	var projects []Project
	offset := 0
	for {
		page, err := c.ListFavoriteProjects(ctx, maxWorkspaceLimit, offset, search)
		if err != nil {
			return nil, err
		}
		projects = append(projects, page.Favorites...)
		if len(page.Favorites) == 0 || offset+len(projects) >= page.Total {
			return projects, nil
		}
		offset += len(page.Favorites)
	}
}
