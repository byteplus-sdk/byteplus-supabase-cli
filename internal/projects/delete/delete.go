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

package delete

import (
	"context"
	"fmt"
	"net/http"
	"os"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/byteplus"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils/credentials"
	"github.com/go-errors/errors"
	"github.com/spf13/afero"
	"github.com/zalando/go-keyring"
)

func Run(ctx context.Context, ref string, fsys afero.Fs) error {
	resp, err := utils.GetSupabase().V1DeleteAProjectWithResponse(ctx, ref)
	if err != nil {
		return errors.Errorf("failed to delete project: %w", err)
	}

	switch resp.StatusCode() {
	case http.StatusNotFound:
		return errors.New("Project does not exist:" + utils.Aqua(ref))
	case http.StatusOK:
		break
	default:
		return errors.Errorf("Failed to delete project %s: %s", utils.Aqua(ref), string(resp.Body))
	}

	// Unlink project
	if err := credentials.StoreProvider.Delete(ref); err != nil && !errors.Is(err, keyring.ErrNotFound) {
		fmt.Fprintln(os.Stderr, err)
	}
	if match, err := afero.FileContainsBytes(fsys, utils.ProjectRefPath, []byte(ref)); match {
		// The cached state under supabase/.temp describes a project that no
		// longer exists.
		if err := fsys.RemoveAll(utils.TempDir); err != nil {
			fmt.Fprintln(os.Stderr, err)
		}
	} else if err != nil {
		logger := utils.GetDebugLogger()
		fmt.Fprintln(logger, err)
	}

	fmt.Println("Deleted project: " + utils.Aqua(resp.JSON200.Name))
	return nil
}

func RunBytePlus(ctx context.Context, workspaceID string, fsys afero.Fs) error {
	return runBytePlusWorkspaceAction(ctx, workspaceID, fsys, "delete", func(client *byteplus.Client, workspace byteplus.Workspace) error {
		if _, err := client.DeleteWorkspace(ctx, workspace.WorkspaceID); err != nil {
			return err
		}
		// The workspace is gone, so its cached database password is dead weight.
		if err := credentials.StoreProvider.Delete(workspace.WorkspaceID); err != nil &&
			!errors.Is(err, credentials.ErrNotSupported) &&
			!errors.Is(err, keyring.ErrNotFound) {
			fmt.Fprintln(utils.GetDebugLogger(), err)
		}
		return nil
	})
}

func RunBytePlusStart(ctx context.Context, workspaceID string, fsys afero.Fs) error {
	return runBytePlusWorkspaceAction(ctx, workspaceID, fsys, "start", func(client *byteplus.Client, workspace byteplus.Workspace) error {
		return client.StartWorkspace(ctx, workspace.WorkspaceID)
	})
}

func RunBytePlusStop(ctx context.Context, workspaceID string, fsys afero.Fs) error {
	return runBytePlusWorkspaceAction(ctx, workspaceID, fsys, "stop", func(client *byteplus.Client, workspace byteplus.Workspace) error {
		return client.StopWorkspace(ctx, workspace.WorkspaceID)
	})
}

func runBytePlusWorkspaceAction(ctx context.Context, workspaceID string, fsys afero.Fs, action string, run func(*byteplus.Client, byteplus.Workspace) error) error {
	cfgSet, err := byteplus.LoadConfigSetFromEnv()
	if err != nil {
		return err
	}
	workspace, cfg, err := findSupabaseWorkspace(ctx, cfgSet, workspaceID)
	if err != nil {
		return err
	}
	if err := PreRunBytePlusAction(ctx, action, workspace.WorkspaceID); err != nil {
		return err
	}
	if err := run(byteplus.NewWriteClient(cfg), workspace); err != nil {
		return err
	}
	fmt.Printf("%s workspace: %s [%s]\n", pastTense(action), utils.Aqua(workspace.WorkspaceName), utils.Aqua(workspace.WorkspaceID))
	return nil
}

func PreRunBytePlusAction(ctx context.Context, action, workspaceID string) error {
	title := fmt.Sprintf("Do you want to %s workspace %s?", action, utils.Aqua(workspaceID))
	if action == "delete" {
		title = fmt.Sprintf("Do you want to delete workspace %s? This action is irreversible.", utils.Aqua(workspaceID))
	}
	if shouldDelete, err := utils.NewConsole().PromptYesNo(ctx, title, false); err != nil {
		return err
	} else if !shouldDelete {
		return errors.New(context.Canceled)
	}
	return nil
}

func pastTense(action string) string {
	switch action {
	case "start":
		return "Started"
	case "stop":
		return "Stopped"
	case "delete":
		return "Deleted"
	default:
		return action
	}
}

func findSupabaseWorkspace(ctx context.Context, cfgSet byteplus.ConfigSet, workspaceID string) (byteplus.Workspace, byteplus.Config, error) {
	workspace, cfg, _, err := byteplus.FindManageableWorkspace(ctx, cfgSet, workspaceID)
	return workspace, cfg, err
}
