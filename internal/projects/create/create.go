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

package create

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/byteplus"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils/flags"
	"github.com/byteplus-sdk/byteplus-supabase-cli/pkg/api"
	"github.com/go-errors/errors"
	"github.com/spf13/afero"
	"github.com/spf13/viper"
)

type RunBytePlusParams struct {
	WorkspaceName         string
	ProjectName           string
	SuspendTimeoutSeconds *int
}

func Run(ctx context.Context, params api.V1CreateProjectBody, fsys afero.Fs) error {
	if err := promptMissingParams(ctx, &params); err != nil {
		return err
	}

	resp, err := utils.GetSupabase().V1CreateAProjectWithResponse(ctx, params)
	if err != nil {
		return errors.Errorf("failed to create project: %w", err)
	}
	if resp.JSON201 == nil {
		return errors.New("Unexpected error creating project: " + string(resp.Body))
	}

	flags.Target.ProjectID = resp.JSON201.Id
	viper.Set("DB_PASSWORD", params.DbPass)

	projectUrl := fmt.Sprintf("%s/project/%s", utils.GetSupabaseDashboardURL(), resp.JSON201.Id)
	fmt.Fprintf(os.Stderr, "Created a new project at %s\n", utils.Bold(projectUrl))
	if utils.OutputFormat.Value == utils.OutputPretty {
		table := `|ORG ID|REFERENCE ID|NAME|REGION|CREATED AT (UTC)|
|-|-|-|-|-|
`
		table += fmt.Sprintf(
			"|`%s`|`%s`|`%s`|`%s`|`%s`|\n",
			resp.JSON201.OrganizationSlug,
			resp.JSON201.Id,
			strings.ReplaceAll(resp.JSON201.Name, "|", "\\|"),
			utils.FormatRegion(resp.JSON201.Region),
			utils.FormatTimestamp(resp.JSON201.CreatedAt),
		)
		return utils.RenderTable(table)
	}
	return utils.EncodeOutput(utils.OutputFormat.Value, os.Stdout, resp.JSON201)
}

func RunBytePlus(ctx context.Context, params RunBytePlusParams) error {
	if err := byteplus.RequireAccessKeysEnv(); err != nil {
		return err
	}
	if err := promptMissingBytePlusParams(ctx, &params); err != nil {
		return err
	}
	params.WorkspaceName = strings.TrimSpace(params.WorkspaceName)
	params.ProjectName = strings.TrimSpace(params.ProjectName)
	cfgSet, err := byteplus.LoadConfigSetFromEnv()
	if err != nil {
		return err
	}
	// No region anywhere: CreateWorkspace does not accept one, so the backend
	// decides where the workspace lands and reports it back on the result.
	cfg := cfgSet.SiteConfig()
	createParams := byteplus.CreateWorkspaceParams{
		WorkspaceName:         params.WorkspaceName,
		ProjectName:           params.ProjectName,
		SuspendTimeoutSeconds: params.SuspendTimeoutSeconds,
	}
	result, err := byteplus.NewWriteClient(cfg).CreateSupabaseWorkspace(ctx, createParams)
	if err != nil {
		return err
	}
	workspace := result.Workspace
	if workspace.WorkspaceID == "" {
		workspace.WorkspaceID = result.WorkspaceID
	}
	if workspace.WorkspaceName == "" {
		workspace.WorkspaceName = params.WorkspaceName
	}

	fmt.Fprintf(os.Stderr, "Created a new workspace: %s\n", utils.Bold(workspace.WorkspaceID))
	if utils.OutputFormat.Value == utils.OutputPretty {
		table := `REFERENCE ID|NAME|PROJECT NAME|REGION|STATUS|ENGINE|ENGINE VERSION|CREATED AT (UTC)
|-|-|-|-|-|-|-|-|
`
		table += fmt.Sprintf(
			"|`%s`|`%s`|`%s`|`%s`|`%s`|`%s`|`%s`|`%s`|\n",
			workspace.WorkspaceID,
			strings.ReplaceAll(workspace.WorkspaceName, "|", "\\|"),
			strings.ReplaceAll(workspace.ProjectName, "|", "\\|"),
			workspace.RegionID,
			workspace.WorkspaceStatus,
			workspace.EngineType,
			workspace.EngineVersion,
			utils.FormatTimestamp(workspace.CreateTime),
		)
		return utils.RenderTable(table)
	}
	return utils.EncodeOutput(utils.OutputFormat.Value, os.Stdout, workspace)
}

func printKeyValue(key, value string) string {
	// Always keep at least one space so long keys (len >= 20) don't collide with the
	// value, and never pass a negative count to strings.Repeat (which would panic).
	indent := 20 - len(key)
	if indent < 1 {
		indent = 1
	}
	spaces := strings.Repeat(" ", indent)
	return key + ":" + spaces + value
}

func promptMissingBytePlusParams(ctx context.Context, params *RunBytePlusParams) error {
	var err error
	params.WorkspaceName = strings.TrimSpace(params.WorkspaceName)
	if len(params.WorkspaceName) == 0 {
		if params.WorkspaceName, err = promptProjectName(ctx); err != nil {
			return err
		}
		if params.WorkspaceName == "" {
			fmt.Fprintln(os.Stderr, "Workspace name is empty. A name will be generated automatically.")
		}
	} else {
		fmt.Fprintln(os.Stderr, printKeyValue("Creating workspace", params.WorkspaceName))
	}
	return nil
}

func promptMissingParams(ctx context.Context, body *api.V1CreateProjectBody) error {
	var err error
	if len(body.Name) == 0 {
		if body.Name, err = promptProjectName(ctx); err != nil {
			return err
		}
	} else {
		fmt.Fprintln(os.Stderr, printKeyValue("Creating project", body.Name))
	}
	if len(body.OrganizationSlug) == 0 {
		if body.OrganizationSlug, err = promptOrgId(ctx); err != nil {
			return err
		}
		fmt.Fprintln(os.Stderr, printKeyValue("Selected org-id", body.OrganizationSlug))
	}
	if body.Region == nil || len(*body.Region) == 0 {
		region, err := promptProjectRegion(ctx)
		if err != nil {
			return err
		}
		body.Region = &region
		fmt.Fprintln(os.Stderr, printKeyValue("Selected region", string(region)))
	}
	if len(body.DbPass) == 0 {
		body.DbPass = flags.PromptPassword(os.Stdin)
	}
	return nil
}

func promptProjectName(ctx context.Context) (string, error) {
	title := "Enter your workspace name: "
	if name, err := utils.NewConsole().PromptText(ctx, title); err != nil {
		return "", err
	} else if name = strings.TrimSpace(name); len(name) > 0 {
		return name, nil
	}
	return "", nil
}

func promptOrgId(ctx context.Context) (string, error) {
	title := "Which organisation do you want to create the project for?"
	resp, err := utils.GetSupabase().V1ListAllOrganizationsWithResponse(ctx)
	if err != nil {
		return "", err
	}
	if resp.JSON200 == nil {
		return "", errors.New("Unexpected error retrieving organizations: " + string(resp.Body))
	}
	items := make([]utils.PromptItem, len(*resp.JSON200))
	for i, org := range *resp.JSON200 {
		items[i] = utils.PromptItem{Summary: org.Name, Details: org.Id}
	}
	choice, err := utils.PromptChoice(ctx, title, items)
	if err != nil {
		return "", err
	}
	return choice.Details, nil
}

func promptProjectRegion(ctx context.Context) (api.V1CreateProjectBodyRegion, error) {
	title := "Which region do you want to host the project in?"
	items := make([]utils.PromptItem, len(utils.CurrentProfile.ProjectRegions))
	for i, region := range utils.CurrentProfile.ProjectRegions {
		items[i] = utils.PromptItem{
			Summary: string(region),
			Details: utils.FormatRegion(string(region)),
		}
	}
	choice, err := utils.PromptChoice(ctx, title, items)
	if err != nil {
		return "", err
	}
	return api.V1CreateProjectBodyRegion(choice.Summary), nil
}
