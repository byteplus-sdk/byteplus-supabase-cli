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

package manage

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/byteplus"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils"
	"github.com/go-errors/errors"
)

const defaultACLName = "acl-default"

type Params struct {
	WorkspaceID string
	IPList      []string
	ModifyMode  string
}

func Get(ctx context.Context, workspaceID string) error {
	return runWorkspaceAction(ctx, workspaceID, func(client *byteplus.Client, workspace byteplus.Workspace) error {
		result, err := client.DescribeAccessControlList(ctx, workspace.WorkspaceID, defaultACLName)
		if err != nil {
			return err
		}
		switch utils.OutputFormat.Value {
		case utils.OutputPretty:
			return utils.RenderTable(toACLMarkdown(result.AccessControlLists))
		case utils.OutputToml:
			return utils.EncodeOutput(utils.OutputFormat.Value, os.Stdout, struct {
				AccessControlLists []byteplus.AccessControlList `toml:"access_control_lists"`
			}{
				AccessControlLists: result.AccessControlLists,
			})
		case utils.OutputEnv:
			return errors.New(utils.ErrEnvNotSupported)
		}
		return utils.EncodeOutput(utils.OutputFormat.Value, os.Stdout, result)
	})
}

// Set creates the workspace IP allow-list on first use and, once one exists,
// modifies it in place using params.ModifyMode. When the list is missing and
// params.ModifyMode is "Delete", the request is rejected — there is nothing to
// delete from. The single "Do you want to ..." confirm covers both branches.
func Set(ctx context.Context, params Params) error {
	return runConfirmedWorkspaceAction(ctx, params.WorkspaceID, "modify network restrictions for", func(client *byteplus.Client, workspace byteplus.Workspace) error {
		// runConfirmedWorkspaceAction hands us a write client; DescribeAccessControlList
		// is a read but the same credential works for both.
		existing, err := client.DescribeAccessControlList(ctx, workspace.WorkspaceID, defaultACLName)
		if err != nil {
			return err
		}
		if existing.Total == 0 {
			if params.ModifyMode == byteplus.ACLModifyModeDelete {
				return errors.New("workspace has no IP allow-list; nothing to delete")
			}
			if err := client.CreateAccessControlList(ctx, byteplus.AccessControlListParams{
				WorkspaceID: workspace.WorkspaceID,
				Name:        defaultACLName,
				AclType:     byteplus.ACLTypeAllow,
				IPList:      params.IPList,
			}); err != nil {
				return err
			}
			fmt.Printf("Created network restrictions for project %s.\n", utils.Aqua(workspace.WorkspaceName))
			return nil
		}
		if err := client.ModifyAccessControlList(ctx, byteplus.ModifyAccessControlListParams{
			WorkspaceID: workspace.WorkspaceID,
			Name:        defaultACLName,
			ModifyMode:  params.ModifyMode,
			IPList:      params.IPList,
		}); err != nil {
			return err
		}
		fmt.Printf("Updated network restrictions for project %s.\n", utils.Aqua(workspace.WorkspaceName))
		return nil
	})
}

func Delete(ctx context.Context, workspaceID string) error {
	return runConfirmedWorkspaceAction(ctx, workspaceID, "delete network restrictions for", func(client *byteplus.Client, workspace byteplus.Workspace) error {
		if err := client.DeleteAccessControlList(ctx, workspace.WorkspaceID, defaultACLName); err != nil {
			return err
		}
		fmt.Printf("Deleted network restrictions for project %s.\n", utils.Aqua(workspace.WorkspaceName))
		return nil
	})
}

func runWorkspaceAction(ctx context.Context, workspaceID string, run func(*byteplus.Client, byteplus.Workspace) error) error {
	cfgSet, err := byteplus.LoadConfigSetFromEnv()
	if err != nil {
		return err
	}
	workspace, cfg, err := findSupabaseWorkspace(ctx, cfgSet, workspaceID)
	if err != nil {
		return err
	}
	return run(byteplus.NewClient(cfg), workspace)
}

func runConfirmedWorkspaceAction(ctx context.Context, workspaceID, action string, run func(*byteplus.Client, byteplus.Workspace) error) error {
	cfgSet, err := byteplus.LoadConfigSetFromEnv()
	if err != nil {
		return err
	}
	workspace, cfg, err := findSupabaseWorkspace(ctx, cfgSet, workspaceID)
	if err != nil {
		return err
	}
	title := fmt.Sprintf("Do you want to %s project %s?", action, utils.Aqua(workspace.WorkspaceID))
	if shouldRun, err := utils.NewConsole().PromptYesNo(ctx, title, false); err != nil {
		return err
	} else if !shouldRun {
		return errors.New(context.Canceled)
	}
	return run(byteplus.NewWriteClient(cfg), workspace)
}

func toACLMarkdown(acls []byteplus.AccessControlList) string {
	var table strings.Builder
	table.WriteString(`|NAME|TYPE|IP LIST|
|-|-|-|
`)
	for _, acl := range acls {
		fmt.Fprintf(&table, "|`%s`|`%s`|`%s`|\n",
			acl.Name,
			acl.AclType,
			strings.ReplaceAll(strings.Join(acl.IPList, ", "), "|", "\\|"))
	}
	return table.String()
}

func findSupabaseWorkspace(ctx context.Context, cfgSet byteplus.ConfigSet, workspaceID string) (byteplus.Workspace, byteplus.Config, error) {
	workspace, cfg, _, err := byteplus.FindManageableWorkspace(ctx, cfgSet, workspaceID)
	return workspace, cfg, err
}
