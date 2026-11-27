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

package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/byteplus-sdk/byteplus-supabase-cli/pkg/config"
	"github.com/byteplus-sdk/byteplus-supabase-cli/pkg/fetcher"
	"github.com/byteplus-sdk/byteplus-supabase-cli/pkg/storage"
)

func main() {
	if err := seed(context.Background()); err != nil {
		log.Fatalln(err)
	}
}

func seed(ctx context.Context) error {
	project := os.Getenv("SUPABASE_PROJECT_ID")
	serviceRoleKey := os.Getenv("SUPABASE_SERVICE_ROLE_KEY")
	storageClient := newStorageClient(project, serviceRoleKey)
	public := false
	sc := config.BucketConfig{"my-bucket": {
		Public: &public,
	}}
	return storageClient.UpsertBuckets(ctx, sc)
}

func newStorageClient(project, serviceRoleKey string) storage.StorageAPI {
	return storage.StorageAPI{Fetcher: fetcher.NewFetcher(
		fmt.Sprintf("https://db.%s.supabase.co", project),
		fetcher.WithBearerToken(serviceRoleKey),
		fetcher.WithHTTPClient(&http.Client{
			Timeout: time.Second * 10,
		}),
		fetcher.WithExpectedStatus(http.StatusOK),
	)}
}
