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
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/byteplus"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/pagination"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils"
	"github.com/go-errors/errors"
)

type pagesDeploymentOutput struct {
	PagesProjectID  string   `json:"pages_project_id" toml:"pages_project_id" yaml:"pages_project_id"`
	Name            string   `json:"name" toml:"name" yaml:"name"`
	Status          string   `json:"status" toml:"status" yaml:"status"`
	LatestDeployID  string   `json:"latest_deploy_id" toml:"latest_deploy_id" yaml:"latest_deploy_id"`
	PreviewDomain   string   `json:"preview_domain" toml:"preview_domain" yaml:"preview_domain"`
	CreateTime      string   `json:"create_time" toml:"create_time" yaml:"create_time"`
	UpdateTime      string   `json:"update_time" toml:"update_time" yaml:"update_time"`
	EnvVarNames     []string `json:"env_var_names,omitempty" toml:"env_var_names,omitempty" yaml:"env_var_names,omitempty"`
	FrameworkPrefix string   `json:"framework_prefix,omitempty" toml:"framework_prefix,omitempty" yaml:"framework_prefix,omitempty"`
}

type pagesProjectOutput struct {
	PagesProjectID string `json:"pages_project_id" toml:"pages_project_id" yaml:"pages_project_id"`
	Name           string `json:"name" toml:"name" yaml:"name"`
	Status         string `json:"status" toml:"status" yaml:"status"`
	LatestDeployID string `json:"latest_deploy_id" toml:"latest_deploy_id" yaml:"latest_deploy_id"`
	PreviewDomain  string `json:"preview_domain" toml:"preview_domain" yaml:"preview_domain"`
	CreateTime     string `json:"create_time" toml:"create_time" yaml:"create_time"`
	UpdateTime     string `json:"update_time" toml:"update_time" yaml:"update_time"`
}

type pagesDeployOutput struct {
	DeployID       string `json:"deploy_id" toml:"deploy_id" yaml:"deploy_id"`
	PagesProjectID string `json:"pages_project_id" toml:"pages_project_id" yaml:"pages_project_id"`
	Status         string `json:"status" toml:"status" yaml:"status"`
	PreviewDomain  string `json:"preview_domain" toml:"preview_domain" yaml:"preview_domain"`
	CreateTime     string `json:"create_time" toml:"create_time" yaml:"create_time"`
	UpdateTime     string `json:"update_time" toml:"update_time" yaml:"update_time"`
}

func printPagesDeployment(deployment byteplus.PagesDeployment) error {
	output := pagesDeploymentOutput{
		PagesProjectID:  deployment.PagesProject.PagesProjectID,
		Name:            deployment.PagesProject.PagesProjectName,
		Status:          deployment.PagesProject.Status,
		LatestDeployID:  deployment.PagesProject.LatestDeploy,
		PreviewDomain:   deployment.PagesProject.PreviewDomain,
		CreateTime:      deployment.PagesProject.CreateTime,
		UpdateTime:      deployment.PagesProject.UpdateTime,
		EnvVarNames:     deployment.Binding.EnvVarNames,
		FrameworkPrefix: deployment.Binding.FrameworkPrefix,
	}
	switch utils.OutputFormat.Value {
	case utils.OutputPretty:
		if output.PagesProjectID == "" {
			fmt.Fprintln(os.Stdout, "No Pages project is bound to this branch.")
			return nil
		}
		return utils.RenderTable(toPagesDeploymentMarkdown(output))
	case utils.OutputEnv:
		return errors.New(utils.ErrEnvNotSupported)
	}
	return utils.EncodeOutput(utils.OutputFormat.Value, os.Stdout, output)
}

func toPagesDeploymentMarkdown(output pagesDeploymentOutput) string {
	return fmt.Sprintf("PAGES PROJECT ID|NAME|STATUS|LATEST DEPLOY ID|PREVIEW DOMAIN|UPDATED AT\n|-|-|-|-|-|-|\n|`%s`|`%s`|`%s`|`%s`|`%s`|`%s`|\n",
		utils.FormatTableValue(output.PagesProjectID), utils.FormatTableValue(output.Name),
		utils.FormatTableValue(output.Status), utils.FormatTableValue(output.LatestDeployID),
		utils.FormatTableValue(output.PreviewDomain), utils.FormatTableValue(output.UpdateTime))
}

func printPagesProjects(result byteplus.PagesProjectList, limit, offset int) error {
	output := make([]pagesProjectOutput, 0, len(result.Projects))
	for _, project := range result.Projects {
		output = append(output, toPagesProjectOutput(project))
	}
	switch utils.OutputFormat.Value {
	case utils.OutputPretty:
		if err := utils.RenderTable(toPagesProjectsMarkdown(output)); err != nil {
			return err
		}
		pagination.FprintFooter(os.Stderr, "Pages projects", "", offset, len(output), result.Total, limit)
		return nil
	case utils.OutputEnv:
		return errors.New(utils.ErrEnvNotSupported)
	}
	return utils.EncodeOutput(utils.OutputFormat.Value, os.Stdout, pagination.NewListOutput(output, offset, len(output), result.Total, limit))
}

func toPagesProjectOutput(project byteplus.PagesProject) pagesProjectOutput {
	return pagesProjectOutput{
		PagesProjectID: project.PagesProjectID, Name: project.PagesProjectName, Status: project.Status,
		LatestDeployID: project.LatestDeploy, PreviewDomain: project.PreviewDomain,
		CreateTime: project.CreateTime, UpdateTime: project.UpdateTime,
	}
}

func toPagesProjectsMarkdown(projects []pagesProjectOutput) string {
	var table strings.Builder
	table.WriteString("PAGES PROJECT ID|NAME|STATUS|LATEST DEPLOY ID|PREVIEW DOMAIN|UPDATED AT\n|-|-|-|-|-|-|\n")
	for _, project := range projects {
		fmt.Fprintf(&table, "|`%s`|`%s`|`%s`|`%s`|`%s`|`%s`|\n",
			utils.FormatTableValue(project.PagesProjectID), utils.FormatTableValue(project.Name),
			utils.FormatTableValue(project.Status), utils.FormatTableValue(project.LatestDeployID),
			utils.FormatTableValue(project.PreviewDomain), utils.FormatTableValue(project.UpdateTime))
	}
	return table.String()
}

func printPagesDeploys(result byteplus.PagesDeployList, limit, offset int) error {
	output := make([]pagesDeployOutput, 0, len(result.Deploys))
	for _, deploy := range result.Deploys {
		output = append(output, toPagesDeployOutput(deploy))
	}
	switch utils.OutputFormat.Value {
	case utils.OutputPretty:
		if err := utils.RenderTable(toPagesDeploysMarkdown(output)); err != nil {
			return err
		}
		pagination.FprintFooter(os.Stderr, "Pages deployments", "", offset, len(output), result.Total, limit)
		return nil
	case utils.OutputEnv:
		return errors.New(utils.ErrEnvNotSupported)
	}
	return utils.EncodeOutput(utils.OutputFormat.Value, os.Stdout, pagination.NewListOutput(output, offset, len(output), result.Total, limit))
}

func toPagesDeployOutput(deploy byteplus.PagesDeploy) pagesDeployOutput {
	return pagesDeployOutput{
		DeployID: deploy.DeployID, PagesProjectID: deploy.PagesProjectID, Status: deploy.Status,
		PreviewDomain: deploy.PreviewDomain, CreateTime: deploy.CreateTime, UpdateTime: deploy.UpdateTime,
	}
}

func toPagesDeploysMarkdown(deploys []pagesDeployOutput) string {
	var table strings.Builder
	table.WriteString("DEPLOY ID|PAGES PROJECT ID|STATUS|PREVIEW DOMAIN|CREATED AT|UPDATED AT\n|-|-|-|-|-|-|\n")
	for _, deploy := range deploys {
		fmt.Fprintf(&table, "|`%s`|`%s`|`%s`|`%s`|`%s`|`%s`|\n",
			utils.FormatTableValue(deploy.DeployID), utils.FormatTableValue(deploy.PagesProjectID),
			utils.FormatTableValue(deploy.Status), utils.FormatTableValue(deploy.PreviewDomain),
			utils.FormatTableValue(deploy.CreateTime), utils.FormatTableValue(deploy.UpdateTime))
	}
	return table.String()
}

func printPagesValue(key, value string) error {
	if utils.OutputFormat.Value == utils.OutputPretty {
		fmt.Fprintln(os.Stdout, value)
		return nil
	}
	return utils.EncodeOutput(utils.OutputFormat.Value, os.Stdout, map[string]string{key: value})
}

func printPagesMutation(target byteplus.PagesTarget, resourceID, deployID, message string) error {
	result := struct {
		WorkspaceID string `json:"workspace_id" toml:"workspace_id" yaml:"workspace_id"`
		BranchID    string `json:"branch_id" toml:"branch_id" yaml:"branch_id"`
		ResourceID  string `json:"resource_id,omitempty" toml:"resource_id,omitempty" yaml:"resource_id,omitempty"`
		DeployID    string `json:"deploy_id,omitempty" toml:"deploy_id,omitempty" yaml:"deploy_id,omitempty"`
	}{target.WorkspaceID, target.BranchID, resourceID, deployID}
	if utils.OutputFormat.Value == utils.OutputPretty {
		fmt.Fprintf(os.Stderr, "%s for branch %s", message, target.BranchID)
		if resourceID != "" {
			fmt.Fprintf(os.Stderr, " (resource: %s)", resourceID)
		}
		if deployID != "" {
			fmt.Fprintf(os.Stderr, " (deploy: %s)", deployID)
		}
		fmt.Fprintln(os.Stderr)
		return nil
	}
	return utils.EncodeOutput(utils.OutputFormat.Value, os.Stdout, result)
}

func printPagesProjectMutation(target byteplus.PagesTarget, project byteplus.PagesProject, message string) error {
	if utils.OutputFormat.Value == utils.OutputPretty {
		fmt.Fprintf(os.Stderr, "%s: %s for branch %s\n", message, project.PagesProjectID, target.BranchID)
		return nil
	}
	return utils.EncodeOutput(utils.OutputFormat.Value, os.Stdout, struct {
		WorkspaceID    string `json:"workspace_id" toml:"workspace_id" yaml:"workspace_id"`
		BranchID       string `json:"branch_id" toml:"branch_id" yaml:"branch_id"`
		PagesProjectID string `json:"pages_project_id" toml:"pages_project_id" yaml:"pages_project_id"`
		Name           string `json:"name,omitempty" toml:"name,omitempty" yaml:"name,omitempty"`
		Status         string `json:"status,omitempty" toml:"status,omitempty" yaml:"status,omitempty"`
	}{target.WorkspaceID, target.BranchID, project.PagesProjectID, project.PagesProjectName, project.Status})
}

func printPagesProjectRefMutation(target byteplus.PagesTarget, projectID, message string) error {
	if utils.OutputFormat.Value == utils.OutputPretty {
		fmt.Fprintf(os.Stderr, "%s: %s for branch %s\n", message, projectID, target.BranchID)
		return nil
	}
	return utils.EncodeOutput(utils.OutputFormat.Value, os.Stdout, struct {
		WorkspaceID    string `json:"workspace_id" toml:"workspace_id" yaml:"workspace_id"`
		BranchID       string `json:"branch_id" toml:"branch_id" yaml:"branch_id"`
		PagesProjectID string `json:"pages_project_id" toml:"pages_project_id" yaml:"pages_project_id"`
	}{target.WorkspaceID, target.BranchID, projectID})
}

func printPagesPublish(writer io.Writer, target byteplus.PagesTarget, result pagesPublishResult, noWait bool) error {
	if noWait {
		if utils.OutputFormat.Value == utils.OutputPretty {
			return nil
		}
		return utils.EncodeOutput(utils.OutputFormat.Value, writer, struct {
			WorkspaceID string `json:"workspace_id" toml:"workspace_id" yaml:"workspace_id"`
			BranchID    string `json:"branch_id" toml:"branch_id" yaml:"branch_id"`
			ResourceID  string `json:"resource_id" toml:"resource_id" yaml:"resource_id"`
			DeployID    string `json:"deploy_id" toml:"deploy_id" yaml:"deploy_id"`
		}{target.WorkspaceID, target.BranchID, result.ResourceID, result.DeployID})
	}
	output := struct {
		WorkspaceID   string `json:"workspace_id" toml:"workspace_id" yaml:"workspace_id"`
		BranchID      string `json:"branch_id" toml:"branch_id" yaml:"branch_id"`
		ResourceID    string `json:"resource_id" toml:"resource_id" yaml:"resource_id"`
		DeployID      string `json:"deploy_id" toml:"deploy_id" yaml:"deploy_id"`
		Status        string `json:"status" toml:"status" yaml:"status"`
		PreviewDomain string `json:"preview_domain" toml:"preview_domain" yaml:"preview_domain"`
	}{
		WorkspaceID: target.WorkspaceID, BranchID: target.BranchID,
		ResourceID: result.ResourceID, DeployID: result.DeployID,
		Status: result.Status, PreviewDomain: result.PreviewDomain,
	}
	if utils.OutputFormat.Value == utils.OutputPretty {
		fmt.Fprintln(writer, result.PreviewDomain)
		return nil
	}
	return utils.EncodeOutput(utils.OutputFormat.Value, writer, output)
}
