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

package buckets

import (
	"context"
	"fmt"
	"os"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/byteplus"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/resources"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/storage/client"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils"
	"github.com/byteplus-sdk/byteplus-supabase-cli/pkg/storage"
	"github.com/spf13/afero"
)

func Run(ctx context.Context, projectRef string, interactive bool, fsys afero.Fs) error {
	if len(projectRef) == 0 && len(utils.Config.Storage.Buckets) == 0 {
		return nil
	}
	api, err := client.NewStorageAPI(ctx, projectRef)
	if err != nil {
		return err
	}
	if err := runStandard(ctx, api, interactive, fsys); err != nil {
		return err
	}
	console := utils.NewConsole()
	if !interactive {
		console.IsTTY = false
	}
	prune := func(name string) bool {
		label := fmt.Sprintf("Bucket %s not found in %s. Do you want to prune it?", utils.Bold(name), utils.Bold(utils.ConfigPath))
		shouldPrune, err := console.PromptYesNo(ctx, label, false)
		if err != nil {
			fmt.Fprintln(utils.GetDebugLogger(), err)
		}
		return shouldPrune
	}
	if utils.Config.Storage.AnalyticsBuckets.Enabled && len(projectRef) > 0 {
		fmt.Fprintln(os.Stderr, "Updating analytics buckets...")
		if err := api.UpsertAnalyticsBuckets(ctx, utils.Config.Storage.AnalyticsBuckets.Buckets, prune); err != nil {
			return err
		}
	}
	if utils.Config.Storage.VectorBuckets.Enabled && len(projectRef) > 0 {
		fmt.Fprintln(os.Stderr, "Updating vector buckets...")
		if err := api.UpsertVectorBuckets(ctx, utils.Config.Storage.VectorBuckets.Buckets, prune); err != nil {
			return err
		}
	}
	return nil
}

// RunBytePlus seeds standard Storage buckets and objects through the branch
// gateway. Analytics and vector bucket APIs are not part of the VeSPB contract.
func RunBytePlus(ctx context.Context, api *byteplus.Client, workspaceID, branchID string, interactive bool, fsys afero.Fs) error {
	if len(utils.Config.Storage.Buckets) == 0 {
		return nil
	}
	storageAPI, err := client.NewBytePlusStorageAPI(ctx, api, resources.ResourceContext{
		WorkspaceID: workspaceID,
		BranchID:    branchID,
	})
	if err != nil {
		return err
	}
	return runStandard(ctx, storageAPI, interactive, fsys)
}

func runStandard(ctx context.Context, api storage.StorageAPI, interactive bool, fsys afero.Fs) error {
	console := utils.NewConsole()
	if !interactive {
		console.IsTTY = false
	}
	filter := func(bucketId string) bool {
		label := fmt.Sprintf("Bucket %s already exists. Do you want to overwrite its properties?", utils.Bold(bucketId))
		shouldOverwrite, err := console.PromptYesNo(ctx, label, true)
		if err != nil {
			fmt.Fprintln(utils.GetDebugLogger(), err)
		}
		return shouldOverwrite
	}
	if err := api.UpsertBuckets(ctx, utils.Config.Storage.Buckets, filter); err != nil {
		return err
	}
	return api.UpsertObjects(ctx, utils.Config.Storage.Buckets, utils.NewRootFS(fsys))
}
