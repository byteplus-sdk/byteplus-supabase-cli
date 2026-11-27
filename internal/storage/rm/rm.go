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

package rm

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/byteplus"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/resources"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/storage/client"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/storage/cp"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/storage/ls"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils/flags"
	"github.com/byteplus-sdk/byteplus-supabase-cli/pkg/storage"
	"github.com/go-errors/errors"
	"github.com/spf13/afero"
)

var (
	errMissingObject = errors.New("Object not found")
	errMissingBucket = errors.New("You must specify a bucket to delete.")
	errMissingFlag   = errors.New("You must specify -r flag to delete directories.")
)

type PrefixGroup struct {
	Bucket   string
	Prefixes []string
}

func Run(ctx context.Context, paths []string, recursive bool, fsys afero.Fs) error {
	return run(ctx, func() (storage.StorageAPI, error) {
		return client.NewStorageAPI(ctx, flags.Target.ProjectID)
	}, paths, recursive, fsys)
}

func RunBytePlus(ctx context.Context, api *byteplus.Client, workspaceID, branchID string, paths []string, recursive bool, fsys afero.Fs) error {
	return run(ctx, func() (storage.StorageAPI, error) {
		return client.NewBytePlusStorageAPI(ctx, api, resources.ResourceContext{WorkspaceID: workspaceID, BranchID: branchID})
	}, paths, recursive, fsys)
}

func run(ctx context.Context, newAPI func() (storage.StorageAPI, error), paths []string, recursive bool, fsys afero.Fs) error {
	// Group paths by buckets
	groups := map[string][]string{}
	for _, objectPath := range paths {
		remotePath, err := client.ParseStorageURL(objectPath)
		if err != nil {
			return err
		}
		bucket, prefix := client.SplitBucketPrefix(remotePath)
		// Ignore attempts to delete all buckets
		if len(bucket) == 0 {
			return errors.New(errMissingBucket)
		}
		if cp.IsDir(prefix) && !recursive {
			return errors.New(errMissingFlag)
		}
		groups[bucket] = append(groups[bucket], prefix)
	}
	api, err := newAPI()
	if err != nil {
		return err
	}
	if len(groups) == 0 {
		if !recursive {
			return errors.New(errMissingFlag)
		}
		buckets, err := api.ListBuckets(ctx)
		if err != nil {
			return err
		}
		for _, b := range buckets {
			groups[b.Name] = []string{""}
		}
	}
	console := utils.NewConsole()
	for bucket, prefixes := range groups {
		confirm := fmt.Sprintf("Confirm deleting files in bucket %v?", utils.Bold(bucket))
		if shouldDelete, err := console.PromptYesNo(ctx, confirm, false); err != nil {
			return err
		} else if !shouldDelete {
			continue
		}
		// Always try deleting first in case the paths resolve to extensionless files
		fmt.Fprintln(os.Stderr, "Deleting objects:", prefixes)
		removed, err := api.DeleteObjects(ctx, bucket, prefixes)
		if err != nil {
			return err
		}
		set := map[string]struct{}{}
		for _, object := range removed {
			set[object.Name] = struct{}{}
		}
		for _, prefix := range prefixes {
			if _, ok := set[prefix]; ok {
				continue
			}
			if !recursive {
				fmt.Fprintln(os.Stderr, "Object not found:", prefix)
				continue
			}
			if len(prefix) > 0 {
				prefix += "/"
			}
			if err := RemoveStoragePathAll(ctx, api, bucket, prefix); err != nil {
				return err
			}
		}
	}
	return nil
}

// Expects prefix to be terminated by "/" or ""
func RemoveStoragePathAll(ctx context.Context, api storage.StorageAPI, bucket, prefix string) error {
	// We must remove one directory at a time to avoid breaking pagination result
	queue := make([]string, 0)
	queue = append(queue, prefix)
	for len(queue) > 0 {
		dirPrefix := queue[len(queue)-1]
		queue = queue[:len(queue)-1]
		paths, err := ls.ListStoragePaths(ctx, api, fmt.Sprintf("/%s/%s", bucket, dirPrefix))
		if err != nil {
			return err
		}
		if len(paths) == 0 && len(prefix) > 0 {
			return errors.Errorf("%w: %s/%s", errMissingObject, bucket, prefix)
		}
		var files []string
		for _, objectName := range paths {
			objectPrefix := dirPrefix + objectName
			if strings.HasSuffix(objectName, "/") {
				queue = append(queue, objectPrefix)
			} else {
				files = append(files, objectPrefix)
			}
		}
		if len(files) > 0 {
			fmt.Fprintln(os.Stderr, "Deleting objects:", files)
			if _, err := api.DeleteObjects(ctx, bucket, files); err != nil {
				return err
			}
		}
	}
	if len(prefix) == 0 {
		fmt.Fprintln(os.Stderr, "Deleting bucket:", bucket)
		if data, err := api.DeleteBucket(ctx, bucket); err == nil {
			fmt.Fprintln(os.Stderr, data.Message)
		} else if strings.Contains(err.Error(), `"error":"Bucket not found"`) {
			fmt.Fprintln(os.Stderr, "Bucket not found:", bucket)
		} else {
			return err
		}
	}
	return nil
}
