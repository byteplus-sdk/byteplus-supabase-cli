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

package mv

import (
	"context"
	"fmt"
	"os"
	"path"
	"strings"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/byteplus"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/resources"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/storage/client"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/storage/ls"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils/flags"
	"github.com/byteplus-sdk/byteplus-supabase-cli/pkg/storage"
	"github.com/go-errors/errors"
	"github.com/spf13/afero"
)

var (
	errUnsupportedMove = errors.New("Moving between buckets is unsupported")
	errMissingPath     = errors.New("You must specify an object path")
)

func Run(ctx context.Context, src, dst string, recursive bool, fsys afero.Fs) error {
	return run(ctx, func() (storage.StorageAPI, error) {
		return client.NewStorageAPI(ctx, flags.Target.ProjectID)
	}, src, dst, recursive, fsys)
}

func RunBytePlus(ctx context.Context, api *byteplus.Client, workspaceID, branchID, src, dst string, recursive bool, fsys afero.Fs) error {
	return run(ctx, func() (storage.StorageAPI, error) {
		return client.NewBytePlusStorageAPI(ctx, api, resources.ResourceContext{WorkspaceID: workspaceID, BranchID: branchID})
	}, src, dst, recursive, fsys)
}

func run(ctx context.Context, newAPI func() (storage.StorageAPI, error), src, dst string, recursive bool, fsys afero.Fs) error {
	srcParsed, err := client.ParseStorageURL(src)
	if err != nil {
		return err
	}
	dstParsed, err := client.ParseStorageURL(dst)
	if err != nil {
		return err
	}
	srcBucket, srcPrefix := client.SplitBucketPrefix(srcParsed)
	dstBucket, dstPrefix := client.SplitBucketPrefix(dstParsed)
	if len(srcPrefix) == 0 && len(dstPrefix) == 0 {
		return errors.New(errMissingPath)
	}
	if srcBucket != dstBucket {
		return errors.New(errUnsupportedMove)
	}
	api, err := newAPI()
	if err != nil {
		return err
	}
	fmt.Fprintln(os.Stderr, "Moving object:", srcParsed, "=>", dstParsed)
	data, err := api.MoveObject(ctx, srcBucket, srcPrefix, dstPrefix)
	if err == nil {
		fmt.Fprintln(os.Stderr, data.Message)
	} else if strings.Contains(err.Error(), `"error":"not_found"`) && recursive {
		return MoveStorageObjectAll(ctx, api, srcParsed+"/", dstParsed)
	}
	return err
}

// Expects srcPath to be terminated by "/"
func MoveStorageObjectAll(ctx context.Context, api storage.StorageAPI, srcPath, dstPath string) error {
	_, dstPrefix := client.SplitBucketPrefix(dstPath)
	// Cannot iterate because pagination result may be updated during move
	count := 0
	queue := make([]string, 0)
	queue = append(queue, srcPath)
	for len(queue) > 0 {
		dirPath := queue[len(queue)-1]
		queue = queue[:len(queue)-1]
		paths, err := ls.ListStoragePaths(ctx, api, dirPath)
		if err != nil {
			return err
		}
		for _, objectName := range paths {
			objectPath := dirPath + objectName
			if strings.HasSuffix(objectName, "/") {
				queue = append(queue, objectPath)
				continue
			}
			count++
			relPath := strings.TrimPrefix(objectPath, srcPath)
			srcBucket, srcPrefix := client.SplitBucketPrefix(objectPath)
			absPath := path.Join(dstPrefix, relPath)
			fmt.Fprintln(os.Stderr, "Moving object:", objectPath, "=>", path.Join(dstPath, relPath))
			if _, err := api.MoveObject(ctx, srcBucket, srcPrefix, absPath); err != nil {
				return err
			}
		}
	}
	if count == 0 {
		return errors.New("Object not found: " + srcPath)
	}
	return nil
}
