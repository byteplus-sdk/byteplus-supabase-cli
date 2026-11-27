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
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/byteplus"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/pages"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/pagination"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/resources"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils/flags"
	"github.com/go-errors/errors"
	"github.com/spf13/afero"
	"github.com/spf13/cobra"
)

type pagesCommandOptions struct {
	branchID string
}

// resolvedPagesTarget carries everything a Pages command needs: the branch it
// operates on plus the two clients BytePlus serves Pages from. Control-plane
// calls (project listing, binding) go through client; uploads and deployments
// go through data.
type resolvedPagesTarget struct {
	client *byteplus.Client
	data   *byteplus.PagesDataClient
	target byteplus.PagesTarget
}

func newPagesCmd(ctx RuntimeContext) *cobra.Command {
	_ = ctx
	options := &pagesCommandOptions{}
	command := &cobra.Command{
		GroupID: groupManagementAPI,
		Use:     "pages",
		Short:   "Build and manage Supabase Pages deployments",
		Long: `Build and manage the Pages deployment attached to a Supabase branch.

When --branch-id is omitted, the workspace default branch is used. Use
'pages publish <directory-or-zip>' for the repeatable upload, create or update,
and deploy workflow.
Directory packaging omits .git, node_modules, .env, and .env.* files; .env.example
and .env.sample are retained.`,
	}
	base := CommandSpec{
		Plane: PlaneControl,
		Resources: resources.ResourceRequirement{
			Project:   resources.Required,
			Workspace: resources.Required,
			Branch:    resources.Optional,
		},
	}
	ApplyCommandSpec(command, base.withMutation(MutationReadOnly))
	command.PersistentFlags().Bool("linked", true, "Use the linked workspace when --workspace-id is omitted.")
	command.PersistentFlags().StringVar(&flags.Target.WorkspaceID, "workspace-id", "", "Workspace ID. Prompts for one when omitted.")
	command.PersistentFlags().StringVar(&options.branchID, "branch-id", "", "Branch ID. Defaults to the workspace default branch.")
	markFlagTelemetrySafe(command.PersistentFlags().Lookup("workspace-id"))
	markFlagTelemetrySafe(command.PersistentFlags().Lookup("branch-id"))

	get := newPagesGetCmd(options)
	list := newPagesListCmd(options)
	deployments := newPagesDeploymentsCmd(options)
	upload := newPagesUploadCmd(options)
	create := newPagesCreateCmd(options)
	deploy := newPagesDeployCmd(options)
	publish := newPagesPublishCmd(options)
	bind := newPagesBindCmd(options)
	unbind := newPagesUnbindCmd(options)
	sync := newPagesSyncCmd(options)
	// pages list is the one account-level command: ListPagesProject takes a
	// name filter and pagination, so it declares no workspace requirement.
	accountLevel := base
	accountLevel.Resources.Workspace = resources.None
	accountLevel.Resources.Branch = resources.None
	addSpecCommands(command, []specCommand{
		{get, base.withMutation(MutationReadOnly)},
		{list, accountLevel.withMutation(MutationReadOnly)},
		{deployments, base.withMutation(MutationReadOnly)},
		{upload, base.withMutation(MutationWriteCapable)},
		{create, base.withMutation(MutationWriteCapable)},
		{deploy, base.withMutation(MutationReversible).withConfirmation()},
		{publish, base.withMutation(MutationReversible).withConfirmation()},
		{bind, base.withMutation(MutationWriteCapable)},
		{unbind, base.withMutation(MutationDestructive).withConfirmation()},
		{sync, base.withMutation(MutationWriteCapable)},
	})
	ApplyCommandSpec(deployments, base.withMutation(MutationReadOnly))
	for _, command := range deployments.Commands() {
		ApplyCommandSpec(command, base.withMutation(MutationReadOnly))
	}
	return command
}

func newPagesGetCmd(options *pagesCommandOptions) *cobra.Command {
	return &cobra.Command{
		Use:   "get",
		Short: "Get the Pages project bound to a branch",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			resolved, err := resolvePagesTarget(cmd, options)
			if err != nil {
				return err
			}
			deployment, err := resolved.data.DescribePagesDeployment(cmd.Context())
			if err != nil {
				return err
			}
			return printPagesDeployment(deployment)
		},
	}
}

func newPagesListCmd(options *pagesCommandOptions) *cobra.Command {
	_ = options
	var name string
	var limit, offset int
	command := &cobra.Command{
		Use:   "list",
		Short: "List Pages projects in the ByteAIDAP project",
		Long: `List Pages projects in the ByteAIDAP project.

This is an account-level listing: it takes a name filter and pagination, not a
workspace. Use 'pages get' for the project bound to one branch.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := validatePagesPagination(limit, offset); err != nil {
				return err
			}
			limit = pagination.NormalizeListLimit(limit)
			client, err := newPagesControlClient()
			if err != nil {
				return err
			}
			result, err := client.ListPagesProjects(cmd.Context(), name, limit, offset)
			if err != nil {
				return err
			}
			return printPagesProjects(result, limit, offset)
		},
	}
	command.Flags().StringVar(&name, "name", "", "Pages project name filter.")
	command.Flags().IntVar(&limit, "limit", pagination.DefaultLimit, "Maximum number of Pages projects to return (0-100; 0 means 100).")
	command.Flags().IntVar(&offset, "offset", 0, "Number of Pages projects to skip. Must be a multiple of --limit.")
	return command
}

// newPagesControlClient builds the ByteAIDAP client for account-level Pages
// calls that have no workspace to resolve.
func newPagesControlClient() (*byteplus.Client, error) {
	cfgSet, err := byteplus.LoadConfigSetFromEnv()
	if err != nil {
		return nil, err
	}
	return byteplus.NewWriteClient(cfgSet), nil
}

func newPagesDeploymentsCmd(options *pagesCommandOptions) *cobra.Command {
	deployments := &cobra.Command{Use: "deployments", Short: "Inspect Pages deployment runs"}
	var limit, offset int
	list := &cobra.Command{
		Use:   "list",
		Short: "List Pages deployment runs",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := validatePagesPagination(limit, offset); err != nil {
				return err
			}
			limit = pagination.NormalizeListLimit(limit)
			resolved, err := resolvePagesTarget(cmd, options)
			if err != nil {
				return err
			}
			projectID, err := boundPagesProjectID(cmd, resolved)
			if err != nil {
				return err
			}
			result, err := resolved.data.ListPagesDeploys(cmd.Context(), projectID, limit, offset)
			if err != nil {
				return err
			}
			return printPagesDeploys(result, limit, offset)
		},
	}
	list.Flags().IntVar(&limit, "limit", pagination.DefaultLimit, "Maximum number of deployments to return (0-100; 0 means 100).")
	list.Flags().IntVar(&offset, "offset", 0, "Number of deployments to skip. Must be a multiple of --limit.")
	deployments.AddCommand(list)
	return deployments
}

func newPagesUploadCmd(options *pagesCommandOptions) *cobra.Command {
	return &cobra.Command{
		Use:   "upload <directory-or-zip>",
		Short: "Package and upload Pages source files",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			archive, err := pages.ReadSourceArchive(afero.NewOsFs(), args[0])
			if err != nil {
				return err
			}
			resolved, err := resolvePagesTarget(cmd, options)
			if err != nil {
				return err
			}
			upload, err := resolved.data.UploadSource(cmd.Context(), pagesArchiveFileName(args[0]), archive)
			if err != nil {
				return err
			}
			return printPagesMutation(resolved.target, upload.ResourceID, "", "Uploaded Pages resources")
		},
	}
}

func newPagesCreateCmd(options *pagesCommandOptions) *cobra.Command {
	configOptions := &pagesConfigOptions{}
	var resourceID, scope string
	var noDeploy bool
	command := &cobra.Command{
		Use:   "create <project-name>",
		Short: "Create a Pages project for a branch",
		Long: `Create a Pages project from uploaded source and deploy it.

The project name must contain only lowercase letters, numbers, and hyphens.
The data plane requires a source archive, so run 'pages upload' first and pass
its resource id with --resource-id, or use 'pages publish' to do both.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			name, err := validatePagesProjectName(args[0])
			if err != nil {
				return err
			}
			resourceID = strings.TrimSpace(resourceID)
			if resourceID == "" && !noDeploy {
				return utils.NewValidationError("missing required flag: --resource-id (run `pages upload` first, or use `pages publish`)")
			}
			config, _, err := loadPagesConfig(cmd, configOptions, afero.NewOsFs())
			if err != nil {
				return err
			}
			config, _ = withPagesPublishDefaults(config, true)
			warnPagesPublicPreview(cmd.ErrOrStderr(), config)
			resolved, err := resolvePagesTarget(cmd, options)
			if err != nil {
				return err
			}
			project, err := resolved.data.CreatePagesProject(cmd.Context(), byteplus.CreatePagesProjectParams{
				Name: name, Scope: scope, ResourceID: resourceID,
				NoDeploy: noDeploy, Config: pagesProjectConfig(config),
			})
			if err != nil {
				return err
			}
			return printPagesProjectMutation(resolved.target, project, "Created Pages project")
		},
	}
	command.Flags().StringVar(&resourceID, "resource-id", "", "Uploaded Pages resource ID from `pages upload`.")
	command.Flags().StringVar(&scope, "scope", "overseas", "Pages project scope: domestic, overseas, or global.")
	command.Flags().BoolVar(&noDeploy, "no-deploy", false, "Create the Pages project without starting a deployment.")
	bindPagesConfigFlags(command, configOptions)
	return command
}

func newPagesDeployCmd(options *pagesCommandOptions) *cobra.Command {
	var resourceID string
	command := &cobra.Command{
		Use:   "deploy",
		Short: "Start a Pages deployment run",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			resourceID = strings.TrimSpace(resourceID)
			if resourceID == "" {
				return utils.NewValidationError("missing required flag: --resource-id (run `pages upload` first)")
			}
			resolved, err := resolvePagesTarget(cmd, options)
			if err != nil {
				return err
			}
			projectID, err := boundPagesProjectID(cmd, resolved)
			if err != nil {
				return err
			}
			if err := resolved.data.WaitForPagesProjectReady(cmd.Context(), projectID); err != nil {
				return err
			}
			deploy, err := resolved.data.CreatePagesDeploy(cmd.Context(), projectID, resourceID)
			if err != nil {
				return err
			}
			return printPagesMutation(resolved.target, resourceID, deploy.DeployID, "Started Pages deployment")
		},
	}
	command.Flags().StringVar(&resourceID, "resource-id", "", "Uploaded Pages resource ID from `pages upload`.")
	cobra.CheckErr(command.MarkFlagRequired("resource-id"))
	return command
}

func newPagesPublishCmd(options *pagesCommandOptions) *cobra.Command {
	configOptions := &pagesConfigOptions{}
	var name, scope string
	var noWait bool
	var waitTimeout time.Duration
	command := &cobra.Command{
		Use:   "publish <directory-or-zip>",
		Short: "Package, upload, create or update, and deploy Pages in one command",
		Long: `Package, upload, create or update, and deploy Pages in one command.

When the branch already has a Pages project bound, the source is deployed to it.
Otherwise a project is created from --name and bound to the branch.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if !noWait && waitTimeout <= 0 {
				return utils.NewValidationError("--wait-timeout must be greater than zero")
			}
			config, changed, err := loadPagesConfig(cmd, configOptions, afero.NewOsFs())
			if err != nil {
				return err
			}
			config, changed = withPagesPublishDefaults(config, changed)
			warnPagesPublicPreview(cmd.ErrOrStderr(), config)
			progress := newPagesPublishProgress(cmd.ErrOrStderr())
			progress.step("Packaging", "reading and validating source")
			archive, err := pages.ReadSourceArchive(afero.NewOsFs(), args[0])
			if err != nil {
				progress.failed(pagesPublishResult{})
				return err
			}
			resolved, err := resolvePagesTarget(cmd, options)
			if err != nil {
				progress.failed(pagesPublishResult{})
				return err
			}
			result, err := publishPages(cmd.Context(), resolved, pagesPublishRequest{
				Archive: archive, FileName: pagesArchiveFileName(args[0]),
				Name: strings.TrimSpace(name), Scope: scope,
				Config: config, ConfigChanged: changed,
			}, pagesPublishOptions{
				Wait: !noWait, WaitTimeout: waitTimeout, PollInterval: 3 * time.Second, Progress: progress,
			})
			if err != nil {
				progress.failed(result)
				return err
			}
			return printPagesPublish(cmd.OutOrStdout(), resolved.target, result, noWait)
		},
	}
	command.Flags().StringVar(&name, "name", "", "Pages project name, used only when the branch has no Pages project yet.")
	command.Flags().StringVar(&scope, "scope", "overseas", "Pages project scope for a newly created project: domestic, overseas, or global.")
	bindPagesConfigFlags(command, configOptions)
	command.Flags().BoolVar(&noWait, "no-wait", false, "Return after the deployment starts instead of waiting for its terminal status.")
	command.Flags().DurationVar(&waitTimeout, "wait-timeout", 10*time.Minute, "Maximum time to wait for deployment completion.")
	return command
}

func newPagesBindCmd(options *pagesCommandOptions) *cobra.Command {
	var customPrefix, frameworkPrefix string
	command := &cobra.Command{
		Use:   "bind <pages-project-id>",
		Short: "Bind an existing Pages project to a branch",
		Long: `Bind an existing Pages project to a branch.

The first branch to bind a project owns the plain Supabase environment variable
names. Bind further branches with --custom-prefix and --framework-prefix so
their variables do not collide.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			projectID, err := requirePagesValue(args[0], "pages-project-id")
			if err != nil {
				return err
			}
			resolved, err := resolvePagesClientOnly(cmd, options)
			if err != nil {
				return err
			}
			if err := resolved.client.BindPagesProject(cmd.Context(), byteplus.BindPagesProjectParams{
				WorkspaceID: resolved.target.WorkspaceID, BranchID: resolved.target.BranchID,
				PagesProjectID: projectID, CustomPrefix: customPrefix, FrameworkPrefix: frameworkPrefix,
			}); err != nil {
				return err
			}
			return printPagesProjectRefMutation(resolved.target, projectID, "Bound Pages project")
		},
	}
	command.Flags().StringVar(&customPrefix, "custom-prefix", "", "Environment variable prefix for a project already bound to another branch.")
	command.Flags().StringVar(&frameworkPrefix, "framework-prefix", "", "Framework client prefix for browser-exposed Supabase environment variables.")
	return command
}

func newPagesUnbindCmd(options *pagesCommandOptions) *cobra.Command {
	return &cobra.Command{
		Use:   "unbind",
		Short: "Unbind the Pages project from a branch",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			resolved, err := resolvePagesClientOnly(cmd, options)
			if err != nil {
				return err
			}
			if err := confirmPagesDelete(cmd, pagesDeleteTarget("binding", "the Pages project", resolved.target)); err != nil {
				return err
			}
			if err := resolved.client.UnbindPagesProject(cmd.Context(), resolved.target.WorkspaceID, resolved.target.BranchID); err != nil {
				return err
			}
			return printPagesMutation(resolved.target, "", "", "Unbound Pages project")
		},
	}
}

func newPagesSyncCmd(options *pagesCommandOptions) *cobra.Command {
	return &cobra.Command{
		Use:   "sync",
		Short: "Sync Supabase environment variables to the bound Pages project",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			resolved, err := resolvePagesClientOnly(cmd, options)
			if err != nil {
				return err
			}
			binding, err := resolved.client.DescribePagesBinding(cmd.Context(), resolved.target.WorkspaceID, resolved.target.BranchID)
			if err != nil {
				return err
			}
			projectID := strings.TrimSpace(binding.PagesProject.PagesProjectID)
			if projectID == "" {
				return errors.New("no Pages project is bound to this branch; run `pages bind` first")
			}
			if err := resolved.client.SyncPagesDeployEnvVars(cmd.Context(), resolved.target.WorkspaceID, resolved.target.BranchID, projectID); err != nil {
				return err
			}
			return printPagesProjectRefMutation(resolved.target, projectID, "Synced Pages environment variables")
		},
	}
}

func boundPagesProjectID(cmd *cobra.Command, resolved resolvedPagesTarget) (string, error) {
	deployment, err := resolved.data.DescribePagesDeployment(cmd.Context())
	if err != nil {
		return "", err
	}
	projectID := strings.TrimSpace(deployment.PagesProject.PagesProjectID)
	if projectID == "" {
		return "", errors.New("no Pages project is bound to this branch; run `pages create` or `pages bind` first")
	}
	return projectID, nil
}

// resolvePagesTarget resolves the branch and builds both clients.
func resolvePagesTarget(cmd *cobra.Command, options *pagesCommandOptions) (resolvedPagesTarget, error) {
	resolved, err := resolvePagesClientOnly(cmd, options)
	if err != nil {
		return resolvedPagesTarget{}, err
	}
	data, err := resolved.client.NewPagesDataClientForBranch(cmd.Context(), resolved.target.WorkspaceID, resolved.target.BranchID)
	if err != nil {
		return resolvedPagesTarget{}, err
	}
	resolved.data = data
	return resolved, nil
}

// resolvePagesClientOnly resolves the target without touching the data plane.
// Listing projects and binding them are control-plane operations.
func resolvePagesClientOnly(cmd *cobra.Command, options *pagesCommandOptions) (resolvedPagesTarget, error) {
	if err := resolvePagesWorkspaceRef(cmd, afero.NewOsFs()); err != nil {
		return resolvedPagesTarget{}, err
	}
	workspaceID := strings.TrimSpace(flags.Target.WorkspaceID)
	cfgSet, err := byteplus.LoadConfigSetFromEnv()
	if err != nil {
		return resolvedPagesTarget{}, err
	}
	workspace, cfg, readClient, err := byteplus.FindManageableWorkspace(cmd.Context(), cfgSet, workspaceID)
	if err != nil {
		return resolvedPagesTarget{}, err
	}
	branchID, err := readClient.ResolveDefaultBranchID(cmd.Context(), workspace.WorkspaceID, options.branchID)
	if err != nil {
		return resolvedPagesTarget{}, err
	}
	return resolvedPagesTarget{
		client: byteplus.NewWriteClient(cfg),
		target: byteplus.PagesTarget{WorkspaceID: workspace.WorkspaceID, BranchID: branchID},
	}, nil
}

func resolvePagesWorkspaceRef(cmd *cobra.Command, fsys afero.Fs) error {
	if err := validatePagesTargetFlags(cmd); err != nil {
		return err
	}
	if strings.TrimSpace(flags.Target.WorkspaceID) != "" {
		return nil
	}
	linked, err := cmd.Flags().GetBool("linked")
	if err != nil {
		return err
	}
	if linked {
		value, err := afero.ReadFile(fsys, utils.ProjectRefPath)
		if err == nil {
			if flags.Target.WorkspaceID = strings.TrimSpace(string(value)); flags.Target.WorkspaceID != "" {
				return nil
			}
		} else if !errors.Is(err, os.ErrNotExist) {
			return errors.Errorf("failed to load linked workspace: %w", err)
		}
	}
	return loadOrPromptBytePlusProjectRef(cmd.Context(), fsys, "Which workspace do you want to manage Pages for?")
}

func validatePagesTargetFlags(cmd *cobra.Command) error {
	if cmd.Flags().Changed("linked") && cmd.Flags().Changed("workspace-id") {
		return utils.NewValidationError("--linked cannot be combined with --workspace-id")
	}
	return nil
}

func requirePagesValue(value, name string) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return "", utils.ValidationErrorf("%s cannot be empty", name)
	}
	return value, nil
}

func validatePagesPagination(limit, offset int) error {
	if limit < 0 || limit > pagination.MaxLimit {
		return utils.NewValidationError("--limit must be between 0 and 100")
	}
	if err := pagination.ValidateOffset(offset); err != nil {
		return utils.ValidationErrorf("invalid --offset. %v.", err)
	}
	normalized := pagination.NormalizeListLimit(limit)
	if offset%normalized != 0 {
		return utils.NewValidationError("--offset must be a multiple of --limit")
	}
	return nil
}

var pagesProjectNamePattern = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]*[a-z0-9])?$`)

func validatePagesProjectName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return "", utils.ValidationErrorf("project name cannot be empty")
	}
	if !pagesProjectNamePattern.MatchString(name) {
		return "", utils.ValidationErrorf("invalid project name %q: use lowercase letters, numbers, and hyphens", name)
	}
	return name, nil
}

func pagesArchiveFileName(path string) string {
	base := filepath.Base(strings.TrimRight(strings.TrimSpace(path), `/\`))
	if base == "" || base == "." || base == string(filepath.Separator) {
		return "pages-source.zip"
	}
	return base + ".zip"
}

func pagesProjectConfig(config pages.DeploymentConfig) byteplus.PagesProjectConfig {
	return byteplus.PagesProjectConfig{
		Framework:     config.Framework,
		RootDir:       config.RootDir,
		OutputDir:     config.OutputDir,
		BuildCmd:      config.BuildCommand,
		InstallCmd:    config.InstallCommand,
		NodejsVersion: config.NodeJSVersion,
	}
}
