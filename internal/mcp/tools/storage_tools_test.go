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

package tools

import (
	"bytes"
	"context"
	"encoding/base64"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStorageToolsMeta(t *testing.T) {
	specs := storageTools()

	byName := make(map[string]meta, len(specs))
	for _, s := range specs {
		byName[s.meta.name] = s.meta
	}
	require.Len(t, specs, 12)

	want := map[string]bool{ // name -> mutating
		"list_storage_buckets":    false,
		"create_storage_bucket":   true,
		"delete_storage_bucket":   true,
		"get_storage_config":      false,
		"get_storage_bucket":      false,
		"update_storage_bucket":   true,
		"list_storage_objects":    false,
		"copy_storage_object":     true,
		"move_storage_object":     true,
		"delete_storage_objects":  true,
		"upload_storage_object":   true,
		"download_storage_object": false,
	}
	for name, mutating := range want {
		m, ok := byName[name]
		require.True(t, ok, "expected tool %s to be defined", name)
		assert.Equal(t, featureStorage, m.feature, "tool %s should belong to the storage feature", name)
		assert.Equal(t, mutating, m.mutating, "tool %s mutating flag mismatch", name)
	}
}

func TestCreateStorageBucketRequiresName(t *testing.T) {
	p := newPolicy(Options{Features: []string{featureStorage}})
	_, err := createStorageBucket(context.Background(), &p, createStorageBucketInput{Name: "  "})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "name is required")
}

func TestDeleteStorageBucketRequiresName(t *testing.T) {
	p := newPolicy(Options{Features: []string{featureStorage}})
	_, err := deleteStorageBucket(context.Background(), &p, deleteStorageBucketInput{Name: ""})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "name is required")
}

func TestGetStorageBucketRequiresName(t *testing.T) {
	p := newPolicy(Options{Features: []string{featureStorage}})
	_, err := getStorageBucket(context.Background(), &p, getStorageBucketInput{})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "bucket is required")
}

func TestUpdateStorageBucketRequiresChange(t *testing.T) {
	p := newPolicy(Options{Features: []string{featureStorage}})
	_, err := updateStorageBucket(context.Background(), &p, updateStorageBucketInput{Bucket: "assets"})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "nothing to update")
}

func TestStorageObjectToolsRequireBucketAndPath(t *testing.T) {
	p := newPolicy(Options{Features: []string{featureStorage}})
	cases := map[string]func() error{
		"copy": func() error {
			_, err := copyStorageObject(context.Background(), &p, copyStorageObjectInput{
				storageObjectPath: storageObjectPath{Bucket: "assets", Path: "a.txt"},
			})
			return err
		},
		"move": func() error {
			_, err := moveStorageObject(context.Background(), &p, moveStorageObjectInput{
				storageObjectPath: storageObjectPath{Bucket: "assets", Path: "a.txt"},
			})
			return err
		},
		"upload": func() error {
			_, err := uploadStorageObject(context.Background(), &p, uploadStorageObjectInput{
				storageObjectPath: storageObjectPath{Bucket: "assets", Path: "a.txt"},
			})
			return err
		},
		"download": func() error {
			_, err := downloadStorageObject(context.Background(), &p, downloadStorageObjectInput{
				storageObjectPath: storageObjectPath{Path: "a.txt"},
			})
			return err
		},
	}
	for name, run := range cases {
		t.Run(name, func(t *testing.T) {
			err := run()
			require.Error(t, err)
			assert.Contains(t, err.Error(), "required")
		})
	}
}

func TestDeleteStorageObjectsRequiresPaths(t *testing.T) {
	p := newPolicy(Options{Features: []string{featureStorage}})
	_, err := deleteStorageObjects(context.Background(), &p, deleteStorageObjectsInput{Bucket: "assets"})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "paths is required")
}

func TestUploadStorageObjectRejectsOversizedContent(t *testing.T) {
	p := newPolicy(Options{Features: []string{featureStorage}})
	encoded := base64.StdEncoding.EncodeToString(make([]byte, maxRemoteStorageObjectBytes+1))
	_, err := uploadStorageObject(context.Background(), &p, uploadStorageObjectInput{
		storageObjectPath: storageObjectPath{Bucket: "assets", Path: "big.bin"},
		ContentBase64:     encoded,
	})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "exceeds")
}

func TestBoundedBufferStopsAtLimit(t *testing.T) {
	var buf bytes.Buffer
	limited := &boundedBuffer{buffer: &buf, limit: 4}
	n, err := limited.Write([]byte("abcdefgh"))
	require.NoError(t, err)
	assert.Equal(t, 8, n, "the writer must report the full length so the caller keeps draining")
	assert.Equal(t, 4, buf.Len())
}
