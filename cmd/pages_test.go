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
	"testing"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/byteplus"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/pages"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils/flags"
	"github.com/spf13/afero"
	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPagesCommandTreeExposesOnlyBackedCapabilities(t *testing.T) {
	command := newPagesCmd(ResolveRuntimeContext())
	for _, path := range [][]string{
		{"get"}, {"list"}, {"upload"}, {"create"}, {"deploy"}, {"publish"},
		{"bind"}, {"unbind"}, {"sync"}, {"deployments", "list"},
	} {
		require.NotNil(t, commandByPath(command, path...), path)
	}
	for _, path := range [][]string{
		{"config"}, {"config", "update"}, {"redeploy"}, {"delete"}, {"preview-domain"},
		{"domains"}, {"deployments", "get"}, {"deployments", "logs"}, {"deployments", "resources"},
	} {
		assert.Nil(t, commandByPath(command, path...), path)
	}
	assert.NotNil(t, command.PersistentFlags().Lookup("workspace-id"))
	assert.NotNil(t, command.PersistentFlags().Lookup("branch-id"))
	assert.NotNil(t, commandByPath(command, "publish").Flags().Lookup("name"))
	assert.NotNil(t, commandByPath(command, "bind").Flags().Lookup("custom-prefix"))
	assert.Equal(t, "10m0s", commandByPath(command, "publish").Flags().Lookup("wait-timeout").DefValue)
}

func TestPagesProjectNameValidation(t *testing.T) {
	for _, valid := range []string{"site", "my-site", "site1", "a"} {
		got, err := validatePagesProjectName(" " + valid + " ")
		require.NoError(t, err, valid)
		assert.Equal(t, valid, got)
	}
	for _, invalid := range []string{"", "Site", "my_site", "-site", "site-", "si te", "站点"} {
		_, err := validatePagesProjectName(invalid)
		require.Error(t, err, invalid)
	}
}

func TestPagesPaginationValidation(t *testing.T) {
	require.NoError(t, validatePagesPagination(20, 0))
	require.NoError(t, validatePagesPagination(10, 20))
	require.NoError(t, validatePagesPagination(0, 0))
	require.Error(t, validatePagesPagination(101, 0))
	require.Error(t, validatePagesPagination(10, -1))
	require.Error(t, validatePagesPagination(10, 100001))
	require.Error(t, validatePagesPagination(10, 5))
}

func TestPagesDeploymentTerminalStatus(t *testing.T) {
	for _, status := range []string{"DeploySuccess", "success", "Succeeded", "deploy_success"} {
		terminal, successful := pagesDeploymentTerminalStatus(status)
		assert.True(t, terminal, status)
		assert.True(t, successful, status)
	}
	for _, status := range []string{"DeployFailed", "failed", "cancelled", "deleted"} {
		terminal, successful := pagesDeploymentTerminalStatus(status)
		assert.True(t, terminal, status)
		assert.False(t, successful, status)
	}
	terminal, _ := pagesDeploymentTerminalStatus("Deploying")
	assert.False(t, terminal)
}

func TestPagesTablesShowCurrentContractFields(t *testing.T) {
	deploymentTable := toPagesDeploymentMarkdown(pagesDeploymentOutput{
		PagesProjectID: "bpck4e94gd", Name: "site|primary", Status: "DeploySuccess",
		LatestDeployID: "eq1d3a26mp", PreviewDomain: "site.example.com",
	})
	assert.Contains(t, deploymentTable, "site\\|primary")
	assert.Contains(t, deploymentTable, "PAGES PROJECT ID")

	deploysTable := toPagesDeploysMarkdown([]pagesDeployOutput{{
		DeployID: "deploy|1", PagesProjectID: "bpck4e94gd", Status: "DeploySuccess",
		PreviewDomain: "preview.example.com",
	}})
	assert.Equal(t, 1, countOccurrences(deploysTable, "deploy\\|1"))
	assert.Contains(t, deploysTable, "PREVIEW DOMAIN")
	assert.NotContains(t, deploysTable, "INTERNAL PREVIEW DOMAIN")
}

func countOccurrences(haystack, needle string) int {
	count := 0
	for i := 0; i+len(needle) <= len(haystack); i++ {
		if haystack[i:i+len(needle)] == needle {
			count++
		}
	}
	return count
}

func TestPagesOutputsEncodeJSONWithoutHints(t *testing.T) {
	previous := utils.OutputFormat.Value
	t.Cleanup(func() { utils.OutputFormat.Value = previous })
	utils.OutputFormat.Value = utils.OutputJson

	output := toPagesProjectOutput(byteplus.PagesProject{
		PagesProjectID: "bpck4e94gd", PagesProjectName: "nextjs-supabase", Status: "DeploySuccess",
	})
	assert.Equal(t, "bpck4e94gd", output.PagesProjectID)
	assert.Equal(t, "nextjs-supabase", output.Name)
	assert.Equal(t, "DeploySuccess", output.Status)

	body, err := json.Marshal(output)
	require.NoError(t, err)
	assert.Contains(t, string(body), `"pages_project_id":"bpck4e94gd"`)
}

func TestLoadPagesConfigPreservesExplicitEmptyStringOverride(t *testing.T) {
	options := &pagesConfigOptions{}
	command := &cobra.Command{Use: "test"}
	bindPagesConfigFlags(command, options)
	require.NoError(t, command.Flags().Set("framework", ""))

	config, changed, err := loadPagesConfig(command, options, afero.NewMemMapFs())
	require.NoError(t, err)
	assert.True(t, changed)
	require.NotNil(t, config.Framework)
	assert.Empty(t, *config.Framework)
}

func TestLoadPagesConfigAllowsExplicitFalseBooleanOverride(t *testing.T) {
	fsys := afero.NewMemMapFs()
	require.NoError(t, afero.WriteFile(fsys, "pages.yaml", []byte("network:\n  public_access: true\n"), 0o644))
	options := &pagesConfigOptions{}
	command := &cobra.Command{Use: "test"}
	bindPagesConfigFlags(command, options)
	require.NoError(t, command.Flags().Set("config", "pages.yaml"))
	require.NoError(t, command.Flags().Set("public-access", "false"))

	config, changed, err := loadPagesConfig(command, options, fsys)
	require.NoError(t, err)
	assert.True(t, changed)
	require.NotNil(t, config.Network)
	require.NotNil(t, config.Network.PublicAccess)
	assert.False(t, *config.Network.PublicAccess)
}

func TestPagesPublishConfigDefaultsToInternalPreview(t *testing.T) {
	config, changed := withPagesPublishDefaults(pages.DeploymentConfig{}, false)
	require.NotNil(t, config.Network)
	require.NotNil(t, config.Network.InternalOnly)
	assert.True(t, *config.Network.InternalOnly)
	assert.True(t, changed)
}

func TestPagesTargetFlagsRejectLinkedWithWorkspaceID(t *testing.T) {
	command := &cobra.Command{Use: "test"}
	command.Flags().Bool("linked", true, "")
	command.Flags().String("workspace-id", "", "")
	require.NoError(t, command.Flags().Set("linked", "true"))
	require.NoError(t, command.Flags().Set("workspace-id", "workspace-1"))

	err := validatePagesTargetFlags(command)
	require.Error(t, err)
	assert.ErrorContains(t, err, "--linked cannot be combined with --workspace-id")
}

func TestResolvePagesWorkspaceRefUsesLinkedWorkspace(t *testing.T) {
	previous := flags.Target.WorkspaceID
	flags.Target.WorkspaceID = ""
	t.Cleanup(func() { flags.Target.WorkspaceID = previous })

	fsys := afero.NewMemMapFs()
	require.NoError(t, afero.WriteFile(fsys, utils.ProjectRefPath, []byte("workspace-linked\n"), 0o644))
	command := &cobra.Command{Use: "test"}
	command.Flags().Bool("linked", true, "")
	command.Flags().String("workspace-id", "", "")

	require.NoError(t, resolvePagesWorkspaceRef(command, fsys))
	assert.Equal(t, "workspace-linked", flags.Target.WorkspaceID)
}

func TestPagesArchiveFileName(t *testing.T) {
	assert.Equal(t, "web.zip", pagesArchiveFileName("./web"))
	assert.Equal(t, "web.zip", pagesArchiveFileName("web/"))
	assert.Equal(t, "dist.zip", pagesArchiveFileName("/tmp/dist"))
}

func TestPagesDeleteTargetIncludesResolvedScope(t *testing.T) {
	target := byteplus.PagesTarget{WorkspaceID: "workspace-1", BranchID: "branch-1"}
	assert.Equal(t,
		"binding Pages project in workspace workspace-1, branch branch-1",
		pagesDeleteTarget("binding", "Pages project", target),
	)
}

func TestPagesPublishProgressReportsEachPhase(t *testing.T) {
	var output bytes.Buffer
	progress := newPagesPublishProgress(&output)
	progress.step("Uploading", "source archive")
	progress.beginWait("Waiting for deployment", "deploy_id=1")
	progress.reportWait("Deploying")
	progress.failed(pagesPublishResult{ResourceID: "res-1", DeployID: "deploy-1"})

	assert.Equal(t, "Waiting for deployment", progress.waitPhase)
	assert.Equal(t, "Deploying", progress.lastWaitState)
	report := output.String()
	assert.Contains(t, report, "[pages] Uploading: source archive")
	assert.Contains(t, report, "[pages] Waiting for deployment: status=Deploying")
	assert.Contains(t, report, "resource_id=res-1")
}
