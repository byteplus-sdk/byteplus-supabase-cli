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
	"strings"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/byteplus"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/pagination"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/resources"
	storageclient "github.com/byteplus-sdk/byteplus-supabase-cli/internal/storage/client"
	"github.com/byteplus-sdk/byteplus-supabase-cli/pkg/cast"
	"github.com/byteplus-sdk/byteplus-supabase-cli/pkg/storage"
	"github.com/go-errors/errors"
)

// storageTools registers the storage group: Storage bucket management and service configuration.
//
// Builds a storage.StorageAPI via internal/storage/client.NewBytePlusStorageAPI
// (resolving the branch gateway and service-role key from byteplus.Client), then
// calls pkg/storage methods directly and serialises the results.
// This group is enabled by default (unlike the upstream default of off).
func storageTools() []toolSpec {
	return []toolSpec{
		defineTool(meta{
			name:        "list_storage_buckets",
			title:       "List storage buckets",
			feature:     featureStorage,
			description: "List the Storage buckets in a Supabase branch.",
		}, listStorageBuckets),
		defineTool(meta{
			name:        "create_storage_bucket",
			title:       "Create storage bucket",
			feature:     featureStorage,
			mutating:    true,
			description: "Create a new Storage bucket.",
		}, createStorageBucket),
		defineTool(meta{
			name:        "delete_storage_bucket",
			title:       "Delete storage bucket",
			feature:     featureStorage,
			mutating:    true,
			description: "Delete a Storage bucket.",
		}, deleteStorageBucket),
		defineTool(meta{
			name:        "get_storage_config",
			title:       "Get storage config",
			feature:     featureStorage,
			description: "Get the Storage service configuration: the global per-file size limit (fileSizeLimit) and the total storage limit across all buckets (totalFileSizeLimit).",
		}, getStorageConfig),
		defineTool(meta{
			name:        "get_storage_bucket",
			title:       "Get storage bucket",
			feature:     featureStorage,
			description: "Get the details of one Storage bucket.",
		}, getStorageBucket),
		defineTool(meta{
			name:        "update_storage_bucket",
			title:       "Update storage bucket",
			feature:     featureStorage,
			mutating:    true,
			description: "Update a Storage bucket's visibility, per-file size limit, or allowed MIME types. Omitted fields keep their current value.",
		}, updateStorageBucket),
		defineTool(meta{
			name:        "list_storage_objects",
			title:       "List storage objects",
			feature:     featureStorage,
			description: "List the objects and sub-prefixes under a bucket path. Omit bucket to list buckets instead. Directories are returned with a trailing slash.",
		}, listStorageObjects),
		defineTool(meta{
			name:        "copy_storage_object",
			title:       "Copy storage object",
			feature:     featureStorage,
			mutating:    true,
			description: "Copy one Storage object to another path within the same bucket. The source object is left in place.",
		}, copyStorageObject),
		defineTool(meta{
			name:        "move_storage_object",
			title:       "Move storage object",
			feature:     featureStorage,
			mutating:    true,
			description: "Move one Storage object to another path within the same bucket. The source object is removed.",
		}, moveStorageObject),
		defineTool(meta{
			name:        "delete_storage_objects",
			title:       "Delete storage objects",
			feature:     featureStorage,
			mutating:    true,
			description: "Delete Storage objects by path prefix within one bucket. A prefix ending in a slash removes the whole directory.",
		}, deleteStorageObjects),
		defineTool(meta{
			name:        "upload_storage_object",
			title:       "Upload storage object",
			feature:     featureStorage,
			mutating:    true,
			description: "Upload one Storage object from base64-encoded content. Capped at 10 MiB because the payload travels through the MCP transport.",
		}, uploadStorageObject),
		defineTool(meta{
			name:        "download_storage_object",
			title:       "Download storage object",
			feature:     featureStorage,
			description: "Download one Storage object as base64-encoded content. Capped at 10 MiB.",
		}, downloadStorageObject),
	}
}

// storageTarget is the workspace/branch selector shared by all storage tools.
type storageTarget struct {
	WorkspaceID string `json:"workspace_id,omitempty" jsonschema:"Supabase workspace (project) id; omit when the server is scoped to a single workspace"`
	BranchID    string `json:"branch_id,omitempty" jsonschema:"branch id; defaults to the workspace's default branch"`
}

// bucketView is the slim projection returned to the client.
type bucketView struct {
	ID               string   `json:"id"`
	Name             string   `json:"name"`
	Public           bool     `json:"public"`
	Owner            string   `json:"owner,omitempty"`
	FileSizeLimit    *int     `json:"file_size_limit,omitempty"`
	AllowedMimeTypes []string `json:"allowed_mime_types,omitempty"`
	CreatedAt        string   `json:"created_at,omitempty"`
	UpdatedAt        string   `json:"updated_at,omitempty"`
}

func toBucketView(b storage.BucketResponse) bucketView {
	return bucketView{
		ID:               b.Id,
		Name:             b.Name,
		Public:           b.Public,
		Owner:            b.Owner,
		FileSizeLimit:    b.FileSizeLimit,
		AllowedMimeTypes: b.AllowedMimeTypes,
		CreatedAt:        b.CreatedAt,
		UpdatedAt:        b.UpdatedAt,
	}
}

func listStorageBuckets(ctx context.Context, p *policy, in storageTarget) (string, error) {
	client, workspaceID, err := p.client(ctx, in.WorkspaceID)
	if err != nil {
		return "", err
	}
	storageAPI, err := storageclient.NewBytePlusStorageAPI(ctx, client, resources.ResourceContext{
		WorkspaceID: workspaceID,
		BranchID:    strings.TrimSpace(in.BranchID),
	})
	if err != nil {
		return "", err
	}
	buckets, err := storageAPI.ListBuckets(ctx)
	if err != nil {
		return "", err
	}
	views := make([]bucketView, 0, len(buckets))
	for _, b := range buckets {
		views = append(views, toBucketView(b))
	}
	return toJSON(map[string]any{
		"buckets": views,
		"count":   len(views),
	})
}

type createStorageBucketInput struct {
	Name        string `json:"name" jsonschema:"name for the new bucket; also serves as its id and cannot be changed after creation"`
	Public      bool   `json:"public,omitempty" jsonschema:"whether the bucket is publicly readable; defaults to false"`
	WorkspaceID string `json:"workspace_id,omitempty" jsonschema:"Supabase workspace (project) id; omit when the server is scoped to a single workspace"`
	BranchID    string `json:"branch_id,omitempty" jsonschema:"branch id; defaults to the workspace's default branch"`
}

func createStorageBucket(ctx context.Context, p *policy, in createStorageBucketInput) (string, error) {
	name := strings.TrimSpace(in.Name)
	if name == "" {
		return "", errors.New("name is required")
	}
	client, workspaceID, err := p.writeClientFor(ctx, in.WorkspaceID)
	if err != nil {
		return "", err
	}
	storageAPI, err := storageclient.NewBytePlusStorageAPI(ctx, client, resources.ResourceContext{
		WorkspaceID: workspaceID,
		BranchID:    strings.TrimSpace(in.BranchID),
	})
	if err != nil {
		return "", err
	}
	if _, err := storageAPI.CreateBucket(ctx, storage.CreateBucketRequest{
		Name:   name,
		Public: cast.Ptr(in.Public),
	}); err != nil {
		return "", err
	}
	bucket, err := storageAPI.GetBucket(ctx, name)
	if err != nil {
		return "", err
	}
	return toJSON(map[string]any{
		"success": true,
		"bucket":  toBucketView(bucket),
	})
}

type deleteStorageBucketInput struct {
	Name        string `json:"name" jsonschema:"name (id) of the bucket to delete"`
	WorkspaceID string `json:"workspace_id,omitempty" jsonschema:"Supabase workspace (project) id; omit when the server is scoped to a single workspace"`
	BranchID    string `json:"branch_id,omitempty" jsonschema:"branch id; defaults to the workspace's default branch"`
}

func deleteStorageBucket(ctx context.Context, p *policy, in deleteStorageBucketInput) (string, error) {
	name := strings.TrimSpace(in.Name)
	if name == "" {
		return "", errors.New("name is required")
	}
	client, workspaceID, err := p.writeClientFor(ctx, in.WorkspaceID)
	if err != nil {
		return "", err
	}
	storageAPI, err := storageclient.NewBytePlusStorageAPI(ctx, client, resources.ResourceContext{
		WorkspaceID: workspaceID,
		BranchID:    strings.TrimSpace(in.BranchID),
	})
	if err != nil {
		return "", err
	}
	if _, err := storageAPI.DeleteBucket(ctx, name); err != nil {
		return "", err
	}
	return toJSON(map[string]any{
		"success": true,
		"message": "Bucket deleted successfully",
		"name":    name,
	})
}

func getStorageConfig(ctx context.Context, p *policy, in storageTarget) (string, error) {
	client, workspaceID, err := p.client(ctx, in.WorkspaceID)
	if err != nil {
		return "", err
	}
	storageAPI, err := storageclient.NewBytePlusStorageAPI(ctx, client, resources.ResourceContext{
		WorkspaceID: workspaceID,
		BranchID:    strings.TrimSpace(in.BranchID),
	})
	if err != nil {
		return "", err
	}
	cfg, err := storageAPI.GetStorageConfig(ctx)
	if err != nil {
		return "", err
	}
	return toJSON(cfg)
}

// maxRemoteStorageObjectBytes caps upload/download payloads because the object
// body travels inline through the MCP transport as base64.
const maxRemoteStorageObjectBytes = 10 << 20

// storageAPI builds a Storage client for the target branch. write selects the
// write client so mutating tools signal intent the same way the CLI does.
func storageAPI(ctx context.Context, p *policy, in storageTarget, write bool) (storage.StorageAPI, string, string, error) {
	var (
		client      *byteplus.Client
		workspaceID string
		err         error
	)
	if write {
		client, workspaceID, err = p.writeClientFor(ctx, in.WorkspaceID)
	} else {
		client, workspaceID, err = p.client(ctx, in.WorkspaceID)
	}
	if err != nil {
		return storage.StorageAPI{}, "", "", err
	}
	branchID, err := client.ResolveDefaultBranchID(ctx, workspaceID, in.BranchID)
	if err != nil {
		return storage.StorageAPI{}, "", "", err
	}
	api, err := storageclient.NewBytePlusStorageAPI(ctx, client, resources.ResourceContext{
		WorkspaceID: workspaceID,
		BranchID:    branchID,
	})
	if err != nil {
		return storage.StorageAPI{}, "", "", err
	}
	return api, workspaceID, branchID, nil
}

type getStorageBucketInput struct {
	Bucket      string `json:"bucket" jsonschema:"bucket name (also its id)"`
	WorkspaceID string `json:"workspace_id,omitempty" jsonschema:"Supabase workspace (project) id; omit when the server is scoped to a single workspace"`
	BranchID    string `json:"branch_id,omitempty" jsonschema:"branch id; defaults to the workspace's default branch"`
}

func getStorageBucket(ctx context.Context, p *policy, in getStorageBucketInput) (string, error) {
	bucket := strings.TrimSpace(in.Bucket)
	if bucket == "" {
		return "", errors.New("bucket is required")
	}
	api, workspaceID, branchID, err := storageAPI(ctx, p, storageTarget{
		WorkspaceID: in.WorkspaceID, BranchID: in.BranchID,
	}, false)
	if err != nil {
		return "", err
	}
	result, err := api.GetBucket(ctx, bucket)
	if err != nil {
		return "", err
	}
	return toJSON(map[string]any{
		"workspace_id": workspaceID,
		"branch_id":    branchID,
		"bucket":       toBucketView(result),
	})
}

type updateStorageBucketInput struct {
	Bucket           string   `json:"bucket" jsonschema:"bucket name (also its id)"`
	Public           *bool    `json:"public,omitempty" jsonschema:"true makes the bucket publicly readable, false makes it private; omit to keep the current setting"`
	FileSizeLimit    *int64   `json:"file_size_limit,omitempty" jsonschema:"maximum object size in bytes; omit to keep the current limit"`
	AllowedMimeTypes []string `json:"allowed_mime_types,omitempty" jsonschema:"allowed MIME types; omit to keep the current list"`
	WorkspaceID      string   `json:"workspace_id,omitempty" jsonschema:"Supabase workspace (project) id; omit when the server is scoped to a single workspace"`
	BranchID         string   `json:"branch_id,omitempty" jsonschema:"branch id; defaults to the workspace's default branch"`
}

func updateStorageBucket(ctx context.Context, p *policy, in updateStorageBucketInput) (string, error) {
	bucket := strings.TrimSpace(in.Bucket)
	if bucket == "" {
		return "", errors.New("bucket is required")
	}
	if in.Public == nil && in.FileSizeLimit == nil && len(in.AllowedMimeTypes) == 0 {
		return "", errors.New("nothing to update: provide public, file_size_limit, and/or allowed_mime_types")
	}
	api, workspaceID, branchID, err := storageAPI(ctx, p, storageTarget{
		WorkspaceID: in.WorkspaceID, BranchID: in.BranchID,
	}, true)
	if err != nil {
		return "", err
	}
	request := storage.UpdateBucketRequest{Id: bucket, Public: in.Public, AllowedMimeTypes: in.AllowedMimeTypes}
	if in.FileSizeLimit != nil {
		request.FileSizeLimit = *in.FileSizeLimit
	}
	if _, err := api.UpdateBucket(ctx, request); err != nil {
		return "", err
	}
	updated, err := api.GetBucket(ctx, bucket)
	if err != nil {
		return "", err
	}
	return toJSON(map[string]any{
		"success":      true,
		"workspace_id": workspaceID,
		"branch_id":    branchID,
		"bucket":       toBucketView(updated),
	})
}

type listStorageObjectsInput struct {
	Bucket      string `json:"bucket,omitempty" jsonschema:"bucket name; omit to list buckets instead"`
	Path        string `json:"path,omitempty" jsonschema:"path prefix inside the bucket; empty lists the bucket root"`
	Count       int    `json:"count,omitempty" jsonschema:"maximum number of entries to return per page; defaults to 10"`
	Offset      int    `json:"offset,omitempty" jsonschema:"pagination offset (number of entries to skip); defaults to 0"`
	WorkspaceID string `json:"workspace_id,omitempty" jsonschema:"Supabase workspace (project) id; omit when the server is scoped to a single workspace"`
	BranchID    string `json:"branch_id,omitempty" jsonschema:"branch id; defaults to the workspace's default branch"`
}

func listStorageObjects(ctx context.Context, p *policy, in listStorageObjectsInput) (string, error) {
	if err := pagination.ValidateOffset(in.Offset); err != nil {
		return "", err
	}
	bucket := strings.TrimSpace(in.Bucket)
	prefix := strings.Trim(strings.TrimSpace(in.Path), "/")
	limit := listLimit(in.Count)
	api, workspaceID, branchID, err := storageAPI(ctx, p, storageTarget{
		WorkspaceID: in.WorkspaceID, BranchID: in.BranchID,
	}, false)
	if err != nil {
		return "", err
	}
	if bucket == "" {
		buckets, err := api.ListBuckets(ctx)
		if err != nil {
			return "", err
		}
		all := make([]string, 0, len(buckets))
		for _, candidate := range buckets {
			all = append(all, candidate.Name+"/")
		}
		total := len(all)
		page := pagination.Slice(all, in.Offset, limit)
		out := pagination.NewListOutput(page, in.Offset, len(page), total, limit)
		return toJSON(map[string]any{
			"workspace_id": workspaceID,
			"branch_id":    branchID,
			"paths":        out.Items,
			"count":        out.Count,
			"total":        out.Total,
			"limit":        out.Limit,
			"offset":       out.Offset,
			"next_offset":  out.NextOffset,
		})
	}
	if prefix != "" {
		prefix += "/"
	}
	objects, err := api.ListObjectsPage(ctx, bucket, prefix, limit+1, in.Offset)
	if err != nil {
		return "", err
	}
	hasNext := len(objects) > limit
	if hasNext {
		objects = objects[:limit]
	}
	paths := make([]string, 0, len(objects))
	for _, object := range objects {
		name := object.Name
		if object.Id == nil {
			name += "/"
		}
		paths = append(paths, name)
	}
	payload := map[string]any{
		"workspace_id": workspaceID,
		"branch_id":    branchID,
		"bucket":       bucket,
		"prefix":       prefix,
		"paths":        paths,
		"count":        len(paths),
		"limit":        limit,
		"offset":       in.Offset,
		"has_next":     hasNext,
	}
	if hasNext {
		payload["next_offset"] = in.Offset + len(paths)
	}
	return toJSON(payload)
}

// storageObjectPath is the bucket+path pair the single-object tools take.
type storageObjectPath struct {
	Bucket string `json:"bucket" jsonschema:"bucket name"`
	Path   string `json:"path" jsonschema:"object path inside the bucket"`
}

func requireStorageObjectPath(in storageObjectPath) (string, string, error) {
	bucket := strings.TrimSpace(in.Bucket)
	if bucket == "" {
		return "", "", errors.New("bucket is required")
	}
	path := strings.Trim(strings.TrimSpace(in.Path), "/")
	if path == "" {
		return "", "", errors.New("path is required")
	}
	return bucket, path, nil
}

type copyStorageObjectInput struct {
	storageObjectPath
	DestinationPath string `json:"destination_path" jsonschema:"destination object path inside the same bucket"`
	WorkspaceID     string `json:"workspace_id,omitempty" jsonschema:"Supabase workspace (project) id; omit when the server is scoped to a single workspace"`
	BranchID        string `json:"branch_id,omitempty" jsonschema:"branch id; defaults to the workspace's default branch"`
}

func copyStorageObject(ctx context.Context, p *policy, in copyStorageObjectInput) (string, error) {
	bucket, sourcePath, err := requireStorageObjectPath(in.storageObjectPath)
	if err != nil {
		return "", err
	}
	destination := strings.Trim(strings.TrimSpace(in.DestinationPath), "/")
	if destination == "" {
		return "", errors.New("destination_path is required")
	}
	api, workspaceID, branchID, err := storageAPI(ctx, p, storageTarget{
		WorkspaceID: in.WorkspaceID, BranchID: in.BranchID,
	}, true)
	if err != nil {
		return "", err
	}
	result, err := api.CopyObject(ctx, bucket, sourcePath, destination)
	if err != nil {
		return "", err
	}
	return toJSON(map[string]any{
		"success":          true,
		"workspace_id":     workspaceID,
		"branch_id":        branchID,
		"bucket":           bucket,
		"source_path":      sourcePath,
		"destination_path": destination,
		"result":           result,
	})
}

type moveStorageObjectInput struct {
	storageObjectPath
	DestinationPath string `json:"destination_path" jsonschema:"destination object path inside the same bucket"`
	WorkspaceID     string `json:"workspace_id,omitempty" jsonschema:"Supabase workspace (project) id; omit when the server is scoped to a single workspace"`
	BranchID        string `json:"branch_id,omitempty" jsonschema:"branch id; defaults to the workspace's default branch"`
}

func moveStorageObject(ctx context.Context, p *policy, in moveStorageObjectInput) (string, error) {
	bucket, sourcePath, err := requireStorageObjectPath(in.storageObjectPath)
	if err != nil {
		return "", err
	}
	destination := strings.Trim(strings.TrimSpace(in.DestinationPath), "/")
	if destination == "" {
		return "", errors.New("destination_path is required")
	}
	api, workspaceID, branchID, err := storageAPI(ctx, p, storageTarget{
		WorkspaceID: in.WorkspaceID, BranchID: in.BranchID,
	}, true)
	if err != nil {
		return "", err
	}
	result, err := api.MoveObject(ctx, bucket, sourcePath, destination)
	if err != nil {
		return "", err
	}
	return toJSON(map[string]any{
		"success":          true,
		"workspace_id":     workspaceID,
		"branch_id":        branchID,
		"bucket":           bucket,
		"source_path":      sourcePath,
		"destination_path": destination,
		"result":           result,
	})
}

type deleteStorageObjectsInput struct {
	Bucket      string   `json:"bucket" jsonschema:"bucket name"`
	Paths       []string `json:"paths" jsonschema:"object paths to delete; a path ending in a slash removes that directory"`
	WorkspaceID string   `json:"workspace_id,omitempty" jsonschema:"Supabase workspace (project) id; omit when the server is scoped to a single workspace"`
	BranchID    string   `json:"branch_id,omitempty" jsonschema:"branch id; defaults to the workspace's default branch"`
}

func deleteStorageObjects(ctx context.Context, p *policy, in deleteStorageObjectsInput) (string, error) {
	bucket := strings.TrimSpace(in.Bucket)
	if bucket == "" {
		return "", errors.New("bucket is required")
	}
	prefixes := make([]string, 0, len(in.Paths))
	for _, candidate := range in.Paths {
		if trimmed := strings.TrimSpace(candidate); trimmed != "" {
			prefixes = append(prefixes, strings.TrimLeft(trimmed, "/"))
		}
	}
	if len(prefixes) == 0 {
		return "", errors.New("paths is required")
	}
	api, workspaceID, branchID, err := storageAPI(ctx, p, storageTarget{
		WorkspaceID: in.WorkspaceID, BranchID: in.BranchID,
	}, true)
	if err != nil {
		return "", err
	}
	result, err := api.DeleteObjects(ctx, bucket, prefixes)
	if err != nil {
		return "", err
	}
	return toJSON(map[string]any{
		"success":      true,
		"workspace_id": workspaceID,
		"branch_id":    branchID,
		"bucket":       bucket,
		"paths":        prefixes,
		"result":       result,
	})
}

type uploadStorageObjectInput struct {
	storageObjectPath
	ContentBase64 string `json:"content_base64" jsonschema:"base64-encoded object content; decoded size must not exceed 10 MiB"`
	ContentType   string `json:"content_type,omitempty" jsonschema:"optional MIME type for the stored object"`
	CacheControl  string `json:"cache_control,omitempty" jsonschema:"optional Cache-Control header value"`
	Overwrite     bool   `json:"overwrite,omitempty" jsonschema:"replace an existing object at the same path; defaults to false"`
	WorkspaceID   string `json:"workspace_id,omitempty" jsonschema:"Supabase workspace (project) id; omit when the server is scoped to a single workspace"`
	BranchID      string `json:"branch_id,omitempty" jsonschema:"branch id; defaults to the workspace's default branch"`
}

func uploadStorageObject(ctx context.Context, p *policy, in uploadStorageObjectInput) (string, error) {
	bucket, path, err := requireStorageObjectPath(in.storageObjectPath)
	if err != nil {
		return "", err
	}
	encoded := strings.TrimSpace(in.ContentBase64)
	if encoded == "" {
		return "", errors.New("content_base64 is required")
	}
	content, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return "", errors.Errorf("content_base64 is invalid: %w", err)
	}
	if len(content) > maxRemoteStorageObjectBytes {
		return "", errors.Errorf("decoded content exceeds %d bytes", maxRemoteStorageObjectBytes)
	}
	api, workspaceID, branchID, err := storageAPI(ctx, p, storageTarget{
		WorkspaceID: in.WorkspaceID, BranchID: in.BranchID,
	}, true)
	if err != nil {
		return "", err
	}
	if err := api.UploadObjectStream(ctx, bucket+"/"+path, bytes.NewReader(content), storage.FileOptions{
		ContentType:  strings.TrimSpace(in.ContentType),
		CacheControl: strings.TrimSpace(in.CacheControl),
		Overwrite:    in.Overwrite,
	}); err != nil {
		return "", err
	}
	return toJSON(map[string]any{
		"success":      true,
		"workspace_id": workspaceID,
		"branch_id":    branchID,
		"bucket":       bucket,
		"path":         path,
		"bytes":        len(content),
	})
}

type downloadStorageObjectInput struct {
	storageObjectPath
	WorkspaceID string `json:"workspace_id,omitempty" jsonschema:"Supabase workspace (project) id; omit when the server is scoped to a single workspace"`
	BranchID    string `json:"branch_id,omitempty" jsonschema:"branch id; defaults to the workspace's default branch"`
}

func downloadStorageObject(ctx context.Context, p *policy, in downloadStorageObjectInput) (string, error) {
	bucket, path, err := requireStorageObjectPath(in.storageObjectPath)
	if err != nil {
		return "", err
	}
	api, workspaceID, branchID, err := storageAPI(ctx, p, storageTarget{
		WorkspaceID: in.WorkspaceID, BranchID: in.BranchID,
	}, false)
	if err != nil {
		return "", err
	}
	var content bytes.Buffer
	limited := &boundedBuffer{buffer: &content, limit: maxRemoteStorageObjectBytes + 1}
	if err := api.DownloadObjectStream(ctx, bucket+"/"+path, limited); err != nil {
		return "", err
	}
	if content.Len() > maxRemoteStorageObjectBytes {
		return "", errors.Errorf("downloaded content exceeds %d bytes", maxRemoteStorageObjectBytes)
	}
	return toJSON(map[string]any{
		"workspace_id":   workspaceID,
		"branch_id":      branchID,
		"bucket":         bucket,
		"path":           path,
		"bytes":          content.Len(),
		"content_base64": base64.StdEncoding.EncodeToString(content.Bytes()),
	})
}

// boundedBuffer stops writing once limit bytes are buffered, so an oversized
// download is detected instead of being materialised in full.
type boundedBuffer struct {
	buffer *bytes.Buffer
	limit  int
}

func (b *boundedBuffer) Write(p []byte) (int, error) {
	remaining := b.limit - b.buffer.Len()
	if remaining <= 0 {
		return len(p), nil
	}
	if len(p) > remaining {
		b.buffer.Write(p[:remaining])
		return len(p), nil
	}
	return b.buffer.Write(p)
}
