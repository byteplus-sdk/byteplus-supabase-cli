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

package buckets

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/byteplus"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/pagination"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/resources"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/storage/client"
	"github.com/byteplus-sdk/byteplus-supabase-cli/internal/utils"
	"github.com/byteplus-sdk/byteplus-supabase-cli/pkg/cast"
	"github.com/byteplus-sdk/byteplus-supabase-cli/pkg/storage"
	"github.com/go-errors/errors"
)

type WriteParams struct {
	BucketID         string
	Public           bool
	Private          bool
	PublicSet        bool
	PrivateSet       bool
	FileSizeLimit    int64
	FileSizeLimitSet bool
	AllowedMimeTypes []string
	AllowedMimeSet   bool
}

func List(ctx context.Context, api *byteplus.Client, workspaceID, branchID string, paging ...int) error {
	storageAPI, err := client.NewBytePlusStorageAPI(ctx, api, resources.ResourceContext{WorkspaceID: workspaceID, BranchID: branchID})
	if err != nil {
		return err
	}
	buckets, err := storageAPI.ListBuckets(ctx)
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
	return outputBuckets(buckets, limit, offset)
}

func Get(ctx context.Context, api *byteplus.Client, workspaceID, branchID, bucketID string) error {
	storageAPI, err := client.NewBytePlusStorageAPI(ctx, api, resources.ResourceContext{WorkspaceID: workspaceID, BranchID: branchID})
	if err != nil {
		return err
	}
	bucket, err := storageAPI.GetBucket(ctx, bucketID)
	if err != nil {
		return err
	}
	return outputBucket(bucket)
}

func Create(ctx context.Context, api *byteplus.Client, workspaceID, branchID string, params WriteParams) error {
	storageAPI, err := client.NewBytePlusStorageAPI(ctx, api, resources.ResourceContext{WorkspaceID: workspaceID, BranchID: branchID})
	if err != nil {
		return err
	}
	req := storage.CreateBucketRequest{
		Name:             params.BucketID,
		FileSizeLimit:    params.FileSizeLimit,
		AllowedMimeTypes: params.AllowedMimeTypes,
	}
	if params.PublicSet {
		req.Public = cast.Ptr(params.Public)
	}
	if _, err := storageAPI.CreateBucket(ctx, req); err != nil {
		return err
	}
	bucket, err := storageAPI.GetBucket(ctx, params.BucketID)
	if err != nil {
		return err
	}
	if utils.OutputFormat.Value == utils.OutputPretty {
		fmt.Fprintln(os.Stderr, "Created Storage bucket:", params.BucketID)
	}
	return outputBucket(bucket)
}

func Update(ctx context.Context, api *byteplus.Client, workspaceID, branchID string, params WriteParams) error {
	if !params.PublicSet && !params.PrivateSet && !params.FileSizeLimitSet && !params.AllowedMimeSet {
		return errors.New("provide at least one of --public, --private, --file-size-limit, or --allowed-mime-type")
	}
	storageAPI, err := client.NewBytePlusStorageAPI(ctx, api, resources.ResourceContext{WorkspaceID: workspaceID, BranchID: branchID})
	if err != nil {
		return err
	}
	req := storage.UpdateBucketRequest{Id: params.BucketID}
	if params.PublicSet {
		req.Public = cast.Ptr(params.Public)
	}
	if params.PrivateSet {
		req.Public = cast.Ptr(!params.Private)
	}
	if params.FileSizeLimitSet {
		req.FileSizeLimit = params.FileSizeLimit
	}
	if params.AllowedMimeSet {
		req.AllowedMimeTypes = params.AllowedMimeTypes
	}
	if _, err := storageAPI.UpdateBucket(ctx, req); err != nil {
		return err
	}
	bucket, err := storageAPI.GetBucket(ctx, params.BucketID)
	if err != nil {
		return err
	}
	if utils.OutputFormat.Value == utils.OutputPretty {
		fmt.Fprintln(os.Stderr, "Updated Storage bucket:", params.BucketID)
	}
	return outputBucket(bucket)
}

func Delete(ctx context.Context, api *byteplus.Client, workspaceID, branchID, bucketID string) error {
	storageAPI, err := client.NewBytePlusStorageAPI(ctx, api, resources.ResourceContext{WorkspaceID: workspaceID, BranchID: branchID})
	if err != nil {
		return err
	}
	if _, err := storageAPI.GetBucket(ctx, bucketID); err != nil {
		return err
	}
	title := fmt.Sprintf("Do you want to delete Storage bucket %s? This action is irreversible.", utils.Aqua(bucketID))
	if shouldRun, err := utils.NewConsole().PromptYesNo(ctx, title, false); err != nil {
		return err
	} else if !shouldRun {
		return errors.New(context.Canceled)
	}
	result, err := storageAPI.DeleteBucket(ctx, bucketID)
	if err != nil {
		return err
	}
	if utils.OutputFormat.Value == utils.OutputPretty {
		fmt.Fprintln(os.Stderr, "Deleted Storage bucket:", bucketID)
		return nil
	}
	return utils.EncodeOutput(utils.OutputFormat.Value, os.Stdout, result)
}

func outputBuckets(buckets []storage.BucketResponse, limit, offset int) error {
	total := len(buckets)
	buckets = pagination.Slice(buckets, offset, limit)
	count := len(buckets)
	if utils.OutputFormat.Value != utils.OutputPretty {
		return utils.EncodeOutput(utils.OutputFormat.Value, os.Stdout,
			pagination.NewListOutput(buckets, offset, count, total, limit))
	}
	if err := outputBucketTable(buckets); err != nil {
		return err
	}
	pagination.FprintFooter(os.Stderr, "buckets", "", offset, count, total, limit)
	return nil
}

func outputBucket(bucket storage.BucketResponse) error {
	if utils.OutputFormat.Value != utils.OutputPretty {
		return utils.EncodeOutput(utils.OutputFormat.Value, os.Stdout, bucket)
	}
	return outputBucketTable([]storage.BucketResponse{bucket})
}

func outputBucketTable(buckets []storage.BucketResponse) error {
	var table strings.Builder
	table.WriteString("|ID|NAME|PUBLIC|FILE SIZE LIMIT|ALLOWED MIME TYPES|CREATED AT|UPDATED AT|\n|-|-|-|-|-|-|-|\n")
	for _, bucket := range buckets {
		limit := ""
		if bucket.FileSizeLimit != nil {
			limit = fmt.Sprint(*bucket.FileSizeLimit)
		}
		fmt.Fprintf(&table, "|`%s`|`%s`|`%t`|`%s`|`%s`|`%s`|`%s`|\n",
			utils.FormatTableValue(bucket.Id),
			utils.FormatTableValue(bucket.Name),
			bucket.Public,
			utils.FormatTableValue(limit),
			utils.FormatTableValue(strings.Join(bucket.AllowedMimeTypes, ",")),
			utils.FormatTableValue(bucket.CreatedAt),
			utils.FormatTableValue(bucket.UpdatedAt),
		)
	}
	return utils.RenderTable(table.String())
}
