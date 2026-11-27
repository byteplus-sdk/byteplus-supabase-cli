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

package storage

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"

	"github.com/byteplus-sdk/byteplus-supabase-cli/pkg/config"
	"github.com/byteplus-sdk/byteplus-supabase-cli/pkg/queue"
	"github.com/go-errors/errors"
)

func (s *StorageAPI) UpsertBuckets(ctx context.Context, bucketConfig config.BucketConfig, filter ...func(string) bool) error {
	buckets, err := s.ListBuckets(ctx)
	if err != nil {
		return err
	}
	exists := make(map[string]string, len(buckets))
	for _, b := range buckets {
		exists[b.Name] = b.Id
	}
OUTER:
	for name, bucket := range bucketConfig {
		// Update bucket properties if already exists
		if bucketId, ok := exists[name]; ok {
			for _, keep := range filter {
				if !keep(bucketId) {
					continue OUTER
				}
			}
			fmt.Fprintln(os.Stderr, "Updating Storage bucket:", bucketId)
			body := UpdateBucketRequest{
				Id:               bucketId,
				Public:           bucket.Public,
				FileSizeLimit:    int64(bucket.FileSizeLimit),
				AllowedMimeTypes: bucket.AllowedMimeTypes,
			}
			if _, err := s.UpdateBucket(ctx, body); err != nil {
				return err
			}
		} else {
			fmt.Fprintln(os.Stderr, "Creating Storage bucket:", name)
			body := CreateBucketRequest{
				Name:             name,
				Public:           bucket.Public,
				FileSizeLimit:    int64(bucket.FileSizeLimit),
				AllowedMimeTypes: bucket.AllowedMimeTypes,
			}
			if _, err := s.CreateBucket(ctx, body); err != nil {
				return err
			}
		}
	}
	return nil
}

type UploadOptions struct {
	MaxConcurrency uint
	KeyPrefix      string
}

func (s *StorageAPI) UpsertObjects(ctx context.Context, bucketConfig config.BucketConfig, fsys fs.FS, opts ...func(*UploadOptions)) error {
	uo := UploadOptions{MaxConcurrency: 5}
	for _, apply := range opts {
		apply(&uo)
	}
	jq := queue.NewJobQueue(uo.MaxConcurrency)
	for name, bucket := range bucketConfig {
		localPath := bucket.ObjectsPath
		if len(localPath) == 0 {
			continue
		}
		upload := func(filePath string, info fs.DirEntry, err error) error {
			if err != nil {
				return errors.New(err)
			}
			if !info.Type().IsRegular() {
				return nil
			}
			dstPath := uo.KeyPrefix
			relPath, err := filepath.Rel(localPath, filePath)
			if err != nil {
				return errors.Errorf("failed to resolve relative path: %w", err)
			} else if relPath == "." {
				// Copying single file
				dstPath = path.Join(name, info.Name())
			} else {
				dstPath = path.Join(name, filepath.ToSlash(relPath))
			}
			fmt.Fprintln(os.Stderr, "Uploading:", filePath, "=>", dstPath)
			job := func() error {
				return s.UploadObject(ctx, dstPath, filePath, fsys, func(fo *FileOptions) {
					fo.Overwrite = true
				})
			}
			return jq.Put(job)
		}
		if err := fs.WalkDir(fsys, localPath, upload); err != nil {
			return err
		}
	}
	return jq.Collect()
}
