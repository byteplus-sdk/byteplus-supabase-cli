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

package download

import (
	"context"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/byteplus"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/functions/gateway"
	functionlist "github.com/byteplus-sdk/byteplus-supabase-cli/internal/functions/list"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/resources"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils"
	"github.com/go-errors/errors"
	"github.com/spf13/afero"
)

// RunBytePlus downloads one or all Edge Functions from the selected branch gateway.
func RunBytePlus(ctx context.Context, client *byteplus.Client, target resources.ResourceContext, slug string, fsys afero.Fs) error {
	access, err := client.ResolvePgMetaAccess(ctx, target.WorkspaceID, target.BranchID)
	if err != nil {
		return err
	}
	if slug != "" {
		if err := utils.ValidateFunctionSlug(slug); err != nil {
			return err
		}
		return downloadBytePlusFunction(ctx, access, target.WorkspaceID, slug, fsys)
	}
	functions, err := functionlist.GetBytePlusFunctionsWithAccess(ctx, access)
	if err != nil {
		return err
	}
	if len(functions) == 0 {
		fmt.Fprintln(os.Stderr, "No functions found in project", utils.Aqua(target.WorkspaceID))
		return nil
	}
	fmt.Fprintf(os.Stderr, "Found %d function(s) to download\n", len(functions))
	for _, function := range functions {
		if err := downloadBytePlusFunction(ctx, access, target.WorkspaceID, function.Slug, fsys); err != nil {
			return err
		}
	}
	fmt.Fprintln(os.Stderr, "Successfully downloaded all functions from project", utils.Aqua(target.WorkspaceID))
	return nil
}

func downloadBytePlusFunction(ctx context.Context, access byteplus.PgMetaAccess, workspaceID, slug string, fsys afero.Fs) error {
	fmt.Fprintln(os.Stderr, "Downloading Function:", utils.Bold(slug))
	functionBody, err := gateway.GetBody(ctx, access, slug)
	if err != nil {
		return err
	}
	for _, file := range functionBody.Files {
		dstPath, err := byteplusDownloadPath(slug, file.Name)
		if err != nil {
			return err
		}
		fmt.Fprintln(os.Stderr, "Writing file:", dstPath)
		if err := utils.WriteFile(dstPath, []byte(file.Content), fsys); err != nil {
			return errors.Errorf("failed to save function file: %w", err)
		}
	}
	fmt.Fprintf(os.Stderr, "Downloaded Function %s from project %s.\n", utils.Aqua(slug), utils.Aqua(workspaceID))
	return nil
}

func byteplusDownloadPath(slug, name string) (string, error) {
	name = strings.ReplaceAll(strings.TrimSpace(name), "\\", "/")
	prefix := path.Join(utils.FunctionsDir, slug) + "/"
	name = strings.TrimPrefix(name, prefix)
	clean := path.Clean(name)
	if clean == "." || strings.HasPrefix(clean, "/") || clean == ".." || strings.HasPrefix(clean, "../") {
		return "", errors.Errorf("invalid function file path %q", name)
	}
	return filepath.Join(utils.FunctionsDir, slug, filepath.FromSlash(clean)), nil
}
