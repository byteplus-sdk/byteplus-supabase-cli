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
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/byteplus"
	operationlist "github.com/byteplus-sdk/byteplus-supabase-cli/internal/operations/list"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/pagination"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/projects/apiKeys"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/projects/create"
	projectdelete "github.com/byteplus-sdk/byteplus-supabase-cli/internal/projects/delete"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/projects/list"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/projects/manage"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/projects/overview"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/resources"
	restrictionsmanage "github.com/byteplus-sdk/byteplus-supabase-cli/internal/restrictions/manage"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils/flags"
	"github.com/spf13/afero"
	"github.com/spf13/cobra"
	"golang.org/x/term"
)

func newWorkspacesCmd(ctx RuntimeContext) *cobra.Command {
	_ = ctx
	c := &cobra.Command{GroupID: groupManagementAPI, Use: "workspaces", Short: "Manage Supabase data-plane workspaces"}
	b := CommandSpec{Plane: PlaneControl, Resources: resources.ResourceRequirement{Project: resources.Required, Workspace: resources.Required}}
	ApplyCommandSpec(c, b.withMutation(MutationReadOnly))
	addSpecCommands(c, []specCommand{{newWorkspacesListCmd(), CommandSpec{Plane: PlaneControl, Mutation: MutationReadOnly, Resources: resources.ResourceRequirement{Project: resources.Required}}}, {newWorkspacesCreateCmd(), CommandSpec{Plane: PlaneControl, Mutation: MutationReversible, Resources: resources.ResourceRequirement{Project: resources.Required}}.withConfirmation()}, {newWorkspacesDeleteCmd(workspaceScope), b.withMutation(MutationDestructive).withConfirmation()}, {newWorkspacesOverviewCmd(), CommandSpec{Plane: PlaneControl, Mutation: MutationReadOnly, Resources: resources.ResourceRequirement{Project: resources.Required}}}, {newWorkspacesOperationsCmd(workspaceScope), b.withMutation(MutationReadOnly)}, {newWorkspacesAPIKeysCmd(workspaceScope), b.withMutation(MutationReadOnly)}, {newWorkspacesStartCmd(workspaceScope), b.withMutation(MutationReversible).withConfirmation()}, {newWorkspacesStopCmd(workspaceScope), b.withMutation(MutationDestructive).withConfirmation()}, {newWorkspacesRenameCmd(workspaceScope), b.withMutation(MutationWriteCapable).withConfirmation()}, {newWorkspacesDeletionProtectionCmd(workspaceScope), b.withMutation(MutationWriteCapable).withConfirmation()}, {newWorkspacesComputeSettingsCmd(workspaceScope), b.withMutation(MutationWriteCapable).withConfirmation()}, {newWorkspacesWorkspaceSettingsCmd(workspaceScope), b.withMutation(MutationWriteCapable).withConfirmation()}, {newWorkspacesNetworkACLCmd(workspaceScope), b.withMutation(MutationWriteCapable).withConfirmation()}})
	c.AddCommand(newWorkspacesTagsCmd(workspaceScope))
	return c
}
func workspaceScope(cmd *cobra.Command) (resources.ResourceContext, error) {
	id, e := cmd.Flags().GetString("workspace-id")
	if e != nil {
		return resources.ResourceContext{}, e
	}
	if strings.TrimSpace(id) == "" {
		if e = loadOrPromptBytePlusProjectRef(cmd.Context(), afero.NewOsFs(), "Which workspace do you want to select?"); e != nil {
			return resources.ResourceContext{}, e
		}
		id = flags.Target.WorkspaceID
	}
	return resources.ResourceContext{ProjectID: strings.TrimSpace(volcProjectName), WorkspaceID: strings.TrimSpace(id)}, nil
}
func workspaceFlags(c *cobra.Command) {
	c.Flags().StringVar(&flags.Target.WorkspaceID, "workspace-id", "", "Workspace ID. Prompts for one when omitted.")
	markFlagTelemetrySafe(c.Flags().Lookup("workspace-id"))
}

func newWorkspacesTagsCmd(resolve workspaceResolver) *cobra.Command {
	base := CommandSpec{Plane: PlaneControl, Resources: resources.ResourceRequirement{Project: resources.Optional, Workspace: resources.Required}}
	command := &cobra.Command{Use: "tags", Short: "Manage workspace tags"}
	addSpecCommands(command, []specCommand{
		{newWorkspacesTagsListCmd(resolve), base.withMutation(MutationReadOnly)},
		{newWorkspacesTagsAddCmd(resolve), base.withMutation(MutationWriteCapable)},
		{newWorkspacesTagsRemoveCmd(resolve), base.withMutation(MutationWriteCapable)},
	})
	return command
}

func workspaceClient(ctx context.Context) (*byteplus.Client, error) {
	cfg, err := byteplus.LoadConfigSetFromEnv()
	if err != nil {
		return nil, err
	}
	return byteplus.NewClient(cfg.SiteConfig()), nil
}

func newWorkspacesTagsListCmd(resolve workspaceResolver) *cobra.Command {
	var limit, offset int
	command := &cobra.Command{
		Use: "list", Short: "List workspace tags", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := validateBytePlusPageFlags(limit, offset, false); err != nil {
				return err
			}
			limit = normalizeBytePlusPageLimit(limit)
			target, err := resolve(cmd)
			if err != nil {
				return err
			}
			client, err := workspaceClient(cmd.Context())
			if err != nil {
				return err
			}
			workspace, err := client.DescribeWorkspaceDetail(cmd.Context(), target.WorkspaceID)
			if err != nil {
				return err
			}
			total := len(workspace.Workspace.WorkspaceTags)
			items := pagination.Slice(workspace.Workspace.WorkspaceTags, offset, limit)
			if utils.OutputFormat.Value == utils.OutputPretty {
				for _, item := range items {
					fmt.Fprintf(cmd.OutOrStdout(), "%s=%s\n", item.Key, item.Value)
				}
				pagination.FprintFooter(cmd.ErrOrStderr(), "workspace tags", "", offset, len(items), total, limit)
				return nil
			}
			return utils.EncodeOutput(utils.OutputFormat.Value, cmd.OutOrStdout(),
				pagination.NewListOutput(items, offset, len(items), total, limit))
		},
	}
	command.Flags().IntVar(&limit, "limit", byteplusDefaultListLimit, "Maximum number of tags to return.")
	command.Flags().IntVar(&offset, "offset", 0, "Number of tags to skip.")
	return command
}

func newWorkspacesTagsAddCmd(resolve workspaceResolver) *cobra.Command {
	var values []string
	command := &cobra.Command{
		Use: "add --tag key=value", Short: "Add workspace tags", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			tags := make([]byteplus.WorkspaceTag, 0, len(values))
			for _, raw := range values {
				parts := strings.SplitN(raw, "=", 2)
				if len(parts) != 2 || strings.TrimSpace(parts[0]) == "" {
					return fmt.Errorf("--tag must use key=value, got %q", raw)
				}
				tags = append(tags, byteplus.WorkspaceTag{Key: strings.TrimSpace(parts[0]), Value: parts[1]})
			}
			target, err := resolve(cmd)
			if err != nil {
				return err
			}
			client, err := workspaceClient(cmd.Context())
			if err != nil {
				return err
			}
			if err := client.AddWorkspaceTags(cmd.Context(), target.WorkspaceID, tags); err != nil {
				return err
			}
			fmt.Fprintln(cmd.OutOrStdout(), "Workspace tags added")
			return nil
		},
	}
	command.Flags().StringSliceVar(&values, "tag", nil, "Tag key=value (repeatable)")
	return command
}

func newWorkspacesTagsRemoveCmd(resolve workspaceResolver) *cobra.Command {
	var keys []string
	command := &cobra.Command{
		Use: "remove --key <key>", Short: "Remove workspace tags", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(keys) == 0 {
				return fmt.Errorf("--key is required")
			}
			target, err := resolve(cmd)
			if err != nil {
				return err
			}
			client, err := workspaceClient(cmd.Context())
			if err != nil {
				return err
			}
			if err := client.RemoveWorkspaceTags(cmd.Context(), target.WorkspaceID, keys); err != nil {
				return err
			}
			fmt.Fprintln(cmd.OutOrStdout(), "Workspace tags removed")
			return nil
		},
	}
	command.Flags().StringSliceVar(&keys, "key", nil, "Tag key to remove (repeatable)")
	return command
}
func newWorkspacesListCmd() *cobra.Command {
	var limit, offset int
	var detail bool
	c := &cobra.Command{Use: "list", Short: "List Supabase workspaces", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, args []string) error {
		if e := validateBytePlusPageFlags(limit, offset, false); e != nil {
			return e
		}
		p, e := requireBytePlusProject(cmd.Context(), afero.NewOsFs())
		if e != nil {
			return e
		}
		id, _ := cmd.Flags().GetString("workspace-id")
		return list.Run(cmd.Context(), afero.NewOsFs(), list.RunParams{WorkspaceID: id, Detail: detail, ProjectName: p, Limit: normalizeBytePlusPageLimit(limit), Offset: offset})
	}}
	workspaceFlags(c)
	c.Flags().BoolVar(&detail, "detail", false, "Show workspace detail.")
	c.Flags().IntVar(&limit, "limit", byteplusDefaultListLimit, "Maximum number of workspaces to return.")
	c.Flags().IntVar(&offset, "offset", 0, "Number of workspaces to skip.")
	return c
}
func newWorkspacesCreateCmd() *cobra.Command {
	var name string
	var timeout int
	c := &cobra.Command{Use: "create [workspace name]", Short: "Create a Supabase workspace", Args: cobra.MaximumNArgs(1), RunE: func(cmd *cobra.Command, args []string) error {
		if len(args) > 0 {
			name = args[0]
		}
		p, e := requireBytePlusProject(cmd.Context(), afero.NewOsFs())
		if e != nil {
			return e
		}
		var ptr *int
		if cmd.Flags().Changed("suspend-timeout-seconds") {
			if e = validateBytePlusSuspendTimeout(&timeout); e != nil {
				return e
			}
			ptr = &timeout
		}
		return create.RunBytePlus(cmd.Context(), create.RunBytePlusParams{WorkspaceName: name, ProjectName: p, SuspendTimeoutSeconds: ptr})
	}}
	c.Flags().IntVar(&timeout, "suspend-timeout-seconds", 0, "Auto-suspend idle timeout in seconds.")
	return c
}
func newWorkspacesDeleteCmd(r workspaceResolver) *cobra.Command {
	c := &cobra.Command{Use: "delete", Short: "Delete a Supabase workspace", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, args []string) error {
		t, e := r(cmd)
		if e != nil {
			return e
		}
		return projectdelete.RunBytePlus(cmd.Context(), t.WorkspaceID, afero.NewOsFs())
	}}
	workspaceFlags(c)
	return c
}
func newWorkspacesOverviewCmd() *cobra.Command {
	return &cobra.Command{Use: "overview", Short: "Show workspace overview grouped by engine and status", RunE: func(cmd *cobra.Command, args []string) error {
		p, e := requireBytePlusProject(cmd.Context(), afero.NewOsFs())
		if e != nil {
			return e
		}
		return overview.Run(cmd.Context(), overview.RunParams{ProjectName: p})
	}}
}
func newWorkspacesOperationsCmd(r workspaceResolver) *cobra.Command {
	var branch, compute, action, status, start, end string
	var limit, offset int
	c := &cobra.Command{Use: "operations", Short: "List operation audit logs for a Supabase workspace", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, args []string) error {
		if err := validateBytePlusPageFlags(limit, offset, false); err != nil {
			return err
		}
		t, e := r(cmd)
		if e != nil {
			return e
		}
		status, e = normalizeOperationStatus(status)
		if e != nil {
			return e
		}
		if e = validateOperationTimeRange(start, end); e != nil {
			return e
		}
		return operationlist.Run(cmd.Context(), operationlist.Params{ProjectName: strings.TrimSpace(volcProjectName), WorkspaceID: t.WorkspaceID, BranchID: branch, ComputeID: compute, ActionName: action, Status: status, CreateTimeStart: start, CreateTimeEnd: end, Limit: normalizeBytePlusPageLimit(limit), Offset: offset})
	}}
	workspaceFlags(c)
	c.Flags().StringVar(&branch, "branch-id", "", "Branch ID.")
	c.Flags().StringVar(&compute, "compute-id", "", "Compute ID.")
	c.Flags().StringVar(&action, "action-name", "", "Action name.")
	c.Flags().StringVar(&status, "status", "", "Operation status.")
	c.Flags().StringVar(&start, "start-time", "", "Start time.")
	c.Flags().StringVar(&end, "end-time", "", "End time.")
	c.Flags().IntVar(&limit, "limit", 10, "Maximum operations.")
	c.Flags().IntVar(&offset, "offset", 0, "Offset.")
	return c
}
func newWorkspacesAPIKeysCmd(r workspaceResolver) *cobra.Command {
	var branch string
	var limit, offset int
	c := &cobra.Command{Use: "api-keys", Short: "List API keys for the default or specified branch", RunE: func(cmd *cobra.Command, args []string) error {
		if err := validateBytePlusPageFlags(limit, offset, false); err != nil {
			return err
		}
		t, e := r(cmd)
		if e != nil {
			return e
		}
		return apiKeys.RunBytePlus(cmd.Context(), apiKeys.RunBytePlusParams{
			WorkspaceID: t.WorkspaceID, BranchID: branch, Reveal: false, Fsys: afero.NewOsFs(),
			Limit: normalizeBytePlusPageLimit(limit), Offset: offset,
		})
	}}
	workspaceFlags(c)
	c.Flags().StringVar(&branch, "branch-id", "", "Branch ID.")
	c.Flags().IntVar(&limit, "limit", byteplusDefaultListLimit, "Maximum number of API keys to return.")
	c.Flags().IntVar(&offset, "offset", 0, "Number of API keys to skip.")
	return c
}
func newWorkspacesStartCmd(r workspaceResolver) *cobra.Command {
	return workspaceActionCmd("start", "Start a Supabase workspace", r, func(ctx context.Context, id string) error {
		return projectdelete.RunBytePlusStart(ctx, id, afero.NewOsFs())
	})
}
func newWorkspacesStopCmd(r workspaceResolver) *cobra.Command {
	return workspaceActionCmd("stop", "Stop a Supabase workspace", r, func(ctx context.Context, id string) error {
		return projectdelete.RunBytePlusStop(ctx, id, afero.NewOsFs())
	})
}
func workspaceActionCmd(use, short string, r workspaceResolver, run func(context.Context, string) error) *cobra.Command {
	c := &cobra.Command{Use: use, Short: short, Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, args []string) error {
		t, e := r(cmd)
		if e != nil {
			return e
		}
		return run(cmd.Context(), t.WorkspaceID)
	}}
	workspaceFlags(c)
	return c
}
func newWorkspacesRenameCmd(r workspaceResolver) *cobra.Command {
	var name string
	c := &cobra.Command{Use: "rename", Short: "Rename a Supabase workspace", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, args []string) error {
		t, e := r(cmd)
		if e != nil {
			return e
		}
		if strings.TrimSpace(name) == "" && !term.IsTerminal(int(os.Stdin.Fd())) {
			return utils.NewValidationError("missing required flag: --name")
		}
		return manage.RenameWorkspace(cmd.Context(), manage.RenameParams{WorkspaceID: t.WorkspaceID, WorkspaceName: name})
	}}
	workspaceFlags(c)
	c.Flags().StringVar(&name, "name", "", "New Supabase workspace name.")
	return c
}
func newWorkspacesDeletionProtectionCmd(r workspaceResolver) *cobra.Command {
	var enable, disable bool
	c := &cobra.Command{Use: "deletion-protection", Short: "Modify deletion protection for a Supabase workspace", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, args []string) error {
		t, e := r(cmd)
		if e != nil {
			return e
		}
		if enable == disable {
			return utils.NewValidationError("supply exactly one of --enable or --disable")
		}
		return manage.ModifyDeletionProtection(cmd.Context(), manage.DeletionProtectionParams{WorkspaceID: t.WorkspaceID, Enabled: enable})
	}}
	workspaceFlags(c)
	c.Flags().BoolVar(&enable, "enable", false, "Enable deletion protection.")
	c.Flags().BoolVar(&disable, "disable", false, "Disable deletion protection.")
	get := newWorkspaceReadLeaf("get", "Show workspace deletion protection", r, func(cmd *cobra.Command) error {
		workspace, err := getBytePlusWorkspaceForRead(cmd.Context(), "Which workspace do you want to view deletion protection for?")
		if err != nil {
			return err
		}
		return outputWorkspaceDeletionProtection(workspace)
	})
	c.AddCommand(get)
	return c
}
func newWorkspacesComputeSettingsCmd(r workspaceResolver) *cobra.Command {
	var min, max float64
	c := &cobra.Command{Use: "compute-settings", Short: "Modify compute settings for a Supabase workspace", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, args []string) error {
		t, e := r(cmd)
		if e != nil {
			return e
		}
		if !cmd.Flags().Changed("min-cu") || !cmd.Flags().Changed("max-cu") {
			return utils.NewValidationError("--min-cu and --max-cu are required")
		}
		return manage.ModifyComputeSettings(cmd.Context(), manage.ComputeSettingsParams{WorkspaceID: t.WorkspaceID, AutoScalingLimitMinCU: min, AutoScalingLimitMaxCU: max, ServiceType: byteplus.ServiceTypeSupabase})
	}}
	workspaceFlags(c)
	c.Flags().Float64Var(&min, "min-cu", 0, "Minimum compute CU.")
	c.Flags().Float64Var(&max, "max-cu", 0, "Maximum compute CU.")
	get := newWorkspaceReadLeaf("get", "Show Supabase compute settings for a workspace", r, func(cmd *cobra.Command) error {
		workspace, err := getBytePlusWorkspaceForRead(cmd.Context(), "Which workspace do you want to view compute settings for?")
		if err != nil {
			return err
		}
		compute, err := describeBytePlusComputeSettingsForPrompt(cmd.Context(), workspace.WorkspaceID, byteplus.ServiceTypeSupabase)
		if err != nil {
			return err
		}
		return outputWorkspaceComputeSettings(workspace, compute)
	})
	c.AddCommand(get)
	return c
}
func newWorkspacesWorkspaceSettingsCmd(r workspaceResolver) *cobra.Command {
	var hours int
	c := &cobra.Command{Use: "workspace-settings", Short: "Modify workspace settings for a Supabase workspace", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, args []string) error {
		t, e := r(cmd)
		if e != nil {
			return e
		}
		if !cmd.Flags().Changed("history-retention-hours") {
			return utils.NewValidationError("--history-retention-hours is required")
		}
		return manage.ModifyWorkspaceSettings(cmd.Context(), manage.WorkspaceSettingsParams{WorkspaceID: t.WorkspaceID, HistoryRetentionHours: hours})
	}}
	workspaceFlags(c)
	c.Flags().IntVar(&hours, "history-retention-hours", 0, "History retention hours.")
	get := newWorkspaceReadLeaf("get", "Show workspace settings", r, func(cmd *cobra.Command) error {
		workspace, err := getBytePlusWorkspaceForRead(cmd.Context(), "Which workspace do you want to view workspace settings for?")
		if err != nil {
			return err
		}
		return outputWorkspaceSettings(workspace)
	})
	c.AddCommand(get)
	return c
}

func newWorkspaceReadLeaf(use, short string, resolve workspaceResolver, run func(*cobra.Command) error) *cobra.Command {
	_ = resolve
	command := &cobra.Command{
		Use:   use,
		Short: short,
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return run(cmd)
		},
	}
	workspaceFlags(command)
	ApplyCommandSpec(command, CommandSpec{
		Plane:    PlaneControl,
		Mutation: MutationReadOnly,
		Resources: resources.ResourceRequirement{
			Project:   resources.Required,
			Workspace: resources.Required,
		},
	})
	return command
}

func newWorkspacesNetworkACLCmd(resolve workspaceResolver) *cobra.Command {
	base := CommandSpec{Plane: PlaneControl, Resources: resources.ResourceRequirement{Project: resources.Required, Workspace: resources.Required}}
	c := &cobra.Command{Use: "network-acl", Short: "Manage the Supabase workspace IP allow-list"}
	ApplyCommandSpec(c, base.withMutation(MutationWriteCapable).withConfirmation())
	addSpecCommands(c, []specCommand{{newWorkspacesNetworkACLGetCmd(resolve), base.withMutation(MutationReadOnly)}, {newWorkspacesNetworkACLSetCmd(resolve), base.withMutation(MutationReversible).withConfirmation()}, {newWorkspacesNetworkACLDeleteCmd(resolve), base.withMutation(MutationDestructive).withConfirmation()}})
	return c
}
func newWorkspacesNetworkACLGetCmd(r workspaceResolver) *cobra.Command {
	c := &cobra.Command{Use: "get", Short: "Show the workspace IP allow-list", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, args []string) error {
		t, e := r(cmd)
		if e != nil {
			return e
		}
		return restrictionsmanage.Get(cmd.Context(), t.WorkspaceID)
	}}
	workspaceFlags(c)
	return c
}
func newWorkspacesNetworkACLSetCmd(r workspaceResolver) *cobra.Command {
	var ips []string
	var mode string
	c := &cobra.Command{Use: "set --ip <ip|cidr>", Short: "Create or modify the workspace IP allow-list", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, args []string) error {
		values, e := flattenIPFlags(ips)
		if e != nil {
			return e
		}
		m, e := normalizeACLMode(mode)
		if e != nil {
			return e
		}
		t, e := r(cmd)
		if e != nil {
			return e
		}
		return restrictionsmanage.Set(cmd.Context(), restrictionsmanage.Params{WorkspaceID: t.WorkspaceID, IPList: values, ModifyMode: m})
	}}
	workspaceFlags(c)
	c.Flags().StringSliceVar(&ips, "ip", nil, "(required) IP address or CIDR.")
	c.Flags().StringVar(&mode, "mode", "cover", "Modify mode: cover, append, or delete.")
	return c
}
func newWorkspacesNetworkACLDeleteCmd(r workspaceResolver) *cobra.Command {
	c := &cobra.Command{Use: "delete", Short: "Remove the workspace IP allow-list", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, args []string) error {
		t, e := r(cmd)
		if e != nil {
			return e
		}
		return restrictionsmanage.Delete(cmd.Context(), t.WorkspaceID)
	}}
	workspaceFlags(c)
	return c
}
