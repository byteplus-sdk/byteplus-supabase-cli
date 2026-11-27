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

package ls

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/byteplus"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/pagination"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/resources"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/storage/client"
	"github.com/spf13/afero"
)

// RunBytePlus lists remote Storage paths through the branch Storage gateway.
func RunBytePlus(ctx context.Context, api *byteplus.Client, workspaceID, branchID, objectPath string, recursive bool, fsys afero.Fs, paging ...int) error {
	remotePath, err := client.ParseStorageURL(objectPath)
	if err != nil {
		return err
	}
	storageAPI, err := client.NewBytePlusStorageAPI(ctx, api, resources.ResourceContext{WorkspaceID: workspaceID, BranchID: branchID})
	if err != nil {
		return err
	}
	limit, offset := pagination.DefaultLimit, 0
	if len(paging) > 0 {
		limit = paging[0]
	}
	if len(paging) > 1 {
		offset = paging[1]
	}
	bucket, prefix := client.SplitBucketPrefix(remotePath)
	var paths []string
	hasNext := false
	if len(bucket) == 0 || (len(prefix) == 0 && !strings.HasSuffix(remotePath, "/")) {
		buckets, err := storageAPI.ListBuckets(ctx)
		if err != nil {
			return err
		}
		all := make([]string, 0, len(buckets))
		for _, candidate := range buckets {
			if strings.HasPrefix(candidate.Name, bucket) {
				all = append(all, candidate.Name+"/")
			}
		}
		total := len(all)
		paths = pagination.Slice(all, offset, limit)
		for _, objectPath := range paths {
			fmt.Fprintln(os.Stdout, objectPath)
		}
		pagination.FprintFooter(os.Stderr, "storage paths", "", offset, len(paths), total, limit)
		return nil
	}
	objects, err := storageAPI.ListObjectsPage(ctx, bucket, prefix, limit+1, offset)
	if err != nil {
		return err
	}
	if len(objects) > limit {
		hasNext = true
		objects = objects[:limit]
	}
	for _, object := range objects {
		name := object.Name
		if object.Id == nil {
			name += "/"
		}
		paths = append(paths, name)
		fmt.Fprintln(os.Stdout, name)
	}
	pagination.FprintUnknownTotalFooter(os.Stderr, "storage paths", offset, len(paths), limit, hasNext)
	return nil
}
